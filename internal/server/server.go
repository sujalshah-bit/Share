package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net"

	"github.com/sujalshah-bit/share/internal/config"
	"github.com/sujalshah-bit/share/internal/filesystem"
	"github.com/sujalshah-bit/share/internal/protocol"
	resourcemanager "github.com/sujalshah-bit/share/internal/resource_manager"
	"github.com/sujalshah-bit/share/internal/transfer"

	util "github.com/sujalshah-bit/share/pkg"
)

type Server struct {
	addr string
	ln   net.Listener
	cfg  *config.Config
}

func NewServer(cfg *config.Config) (*Server, error) {
	addr, err := util.GetLANIP()
	if err != nil {
		return nil, err
	}
	return &Server{addr: addr, cfg: cfg}, nil
}

func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr+":0")
	if err != nil {
		return err
	}
	s.ln = ln
	defer ln.Close()

	log.Println("Server started at", ln.Addr())

	go func() {
		<-ctx.Done()
		log.Println("Server shutting down")
		ln.Close() // unblocks Accept()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil // graceful shutdown
			}
			return err
		}

		go s.handleConn(ctx, conn)
	}
}
func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	fmt.Println("[server] connection accepted from:", conn.RemoteAddr())
	defer func() {
		fmt.Println("[server] closing connection:", conn.RemoteAddr())
		conn.Close()
	}()

	reader := bufio.NewScanner(conn)
	fmt.Println("[server] reader initialized")

	writer := bufio.NewWriter(conn)
	fmt.Println("[server] writer initialized")

	cfg := s.cfg
	fmt.Println("[server] server config loaded")

	files := createMap(cfg.Sender.Paths.Files)
	fmt.Println("[server] file map created")

	folders := createMap(cfg.Sender.Paths.Folder)
	fmt.Println("[server] folder map created")

	// 1️⃣ WAIT
	fmt.Println("[server] waiting for request envelope")
	env, err := protocol.ReadEnvelope(reader)
	if err != nil {
		log.Println("[error] protocol ReadEnvelope failed:", err)
		return
	}
	fmt.Println("[server] request envelope received, type:", env.Type)

	// 2️⃣ DECODE payload
	resourceReq, err := protocol.DecodePayload[protocol.ResourceClaimRequest](env)
	if err != nil {
		log.Println("[error] protocol DecodePayload failed:", err)
		return
	}
	fmt.Println("[server] request payload decoded:", resourceReq)

	// 3️⃣ BUSINESS LOGIC
	rm := resourcemanager.NewResourceManager(
		filesystem.OSFS{},
		files,
		folders,
	)
	fmt.Println("[server] resource manager initialized")

	metadata, err := rm.GenerateMetadata(resourceReq.IDs)
	if err != nil {
		log.Println("[error] metadata generation failed:", err)
		return
	}
	fmt.Println("[server] metadata generated")

	// 4️⃣ SEND response
	if err := protocol.WriteEnvelope(writer, "metadata", metadata); err != nil {
		log.Println("[error] protocol WriteEnvelope failed:", err)
		return
	}
	fmt.Println("[server] metadata response sent")

	fmt.Println("[server] waiting for resource acceptance")
	env, err = protocol.ReadEnvelope(reader)
	if err != nil {
		log.Println("[error] protocol ReadEnvelope (acceptance) failed:", err)
		return
	}
	fmt.Println("[server] resource acceptance envelope received")

	acceptedIDs, err := protocol.DecodePayload[protocol.ResourceAcceptance](env)
	if err != nil {
		log.Println("[error] protocol DecodePayload (acceptance) failed:", err)
		return
	}
	fmt.Println("[server] resource acceptance decoded")

	// 6️⃣ DATA STREAMING PHASE
	fmt.Println("[server] ========== DATA TRANSFER PHASE ==========")
	fmt.Printf("[server] Files to send: %v\n", acceptedIDs.FileIDs)
	fmt.Printf("[server] Folders to send: %v\n", acceptedIDs.FolderIDs)

	// Create transfer sender with buffered writer
	transferWriter := bufio.NewWriter(conn)
	sender := transfer.NewSender(transfer.OSFileSystem{}, transferWriter)

	// Send accepted files
	if err := s.sendFiles(sender, files, acceptedIDs.FileIDs); err != nil {
		log.Println("[error] sending files failed:", err)
		return
	}

	// Send accepted folders
	if err := s.sendFolders(sender, folders, acceptedIDs.FolderIDs); err != nil {
		log.Println("[error] sending folders failed:", err)
		return
	}

	// Send EOF marker to signal completion
	fmt.Println("[server] sending EOF marker")
	if err := sender.SendEOF(); err != nil {
		log.Println("[error] sending EOF failed:", err)
		return
	}

	fmt.Println("[server] ========== TRANSFER COMPLETED ==========")
	fmt.Println("[server] all resources transferred successfully")
}

// containsID checks if every ID in the ids slice is present in the items slice
func createMap(items []config.Resource) map[int]string {
	idMap := make(map[int]string, len(items))
	for _, item := range items {
		idMap[item.ID] = item.Path
	}

	return idMap
}

// sendFiles sends all accepted files
func (s *Server) sendFiles(sender *transfer.Sender, fileMap map[int]string, fileIDs []int) error {
	if len(fileIDs) == 0 {
		fmt.Println("[server] no files to send")
		return nil
	}

	fmt.Printf("[server] starting to send %d file(s)\n", len(fileIDs))

	for i, id := range fileIDs {
		path, exists := fileMap[id]
		if !exists {
			log.Printf("[warn] file ID %d not found in config, skipping\n", id)
			continue
		}

		fmt.Printf("[server] [%d/%d] sending file: id=%d, path=%s\n",
			i+1, len(fileIDs), id, path)

		if err := sender.SendFile(id, path); err != nil {
			return fmt.Errorf("send file id=%d path=%s: %w", id, path, err)
		}

		fmt.Printf("[server] [%d/%d] ✓ file sent successfully\n", i+1, len(fileIDs))
	}

	fmt.Printf("[server] all %d file(s) sent successfully\n", len(fileIDs))
	return nil
}

// sendFolders sends all accepted folders with their complete hierarchy
func (s *Server) sendFolders(sender *transfer.Sender, folderMap map[int]string, folderIDs []int) error {
	if len(folderIDs) == 0 {
		fmt.Println("[server] no folders to send")
		return nil
	}

	fmt.Printf("[server] starting to send %d folder(s)\n", len(folderIDs))

	for i, id := range folderIDs {
		path, exists := folderMap[id]
		if !exists {
			log.Printf("[warn] folder ID %d not found in config, skipping\n", id)
			continue
		}

		fmt.Printf("[server] [%d/%d] sending folder: id=%d, path=%s\n",
			i+1, len(folderIDs), id, path)

		if err := sender.SendFolder(id, path); err != nil {
			return fmt.Errorf("send folder id=%d path=%s: %w", id, path, err)
		}

		fmt.Printf("[server] [%d/%d] ✓ folder sent successfully\n", i+1, len(folderIDs))
	}

	fmt.Printf("[server] all %d folder(s) sent successfully\n", len(folderIDs))
	return nil
}
