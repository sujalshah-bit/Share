package tcpfetcher

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"

	"github.com/sujalshah-bit/share/internal/config"
	"github.com/sujalshah-bit/share/internal/disk"
	"github.com/sujalshah-bit/share/internal/protocol"
	resourcemanager "github.com/sujalshah-bit/share/internal/resource_manager"
	"github.com/sujalshah-bit/share/internal/storageplanner"
	"github.com/sujalshah-bit/share/internal/transfer"
)

type TCPFetcher struct {
}

func NewTCPFetcher() *TCPFetcher {
	return &TCPFetcher{}
}

func (f *TCPFetcher) Fetch(ctx context.Context, c config.PeerAddr) error {
	fmt.Println("[fetch] starting TCP fetch")
	fmt.Println("[fetch] peer address:", c.Addr)
	fmt.Println("[fetch] save directory:", c.SaveDir)

	conn, err := net.Dial("tcp", c.Addr)
	if err != nil {
		fmt.Println("[error] failed to dial peer:", err)
		return err
	}
	fmt.Println("[fetch] TCP connection established")
	defer func() {
		fmt.Println("[fetch] closing TCP connection")
		conn.Close()
	}()

	reader := bufio.NewScanner(conn)
	fmt.Println("[fetch] reader initialized")

	writer := bufio.NewWriter(conn)
	fmt.Println("[fetch] writer initialized")

	// 1️⃣ build request envelope
	reqPayload := protocol.ResourceClaimRequest{
		IDs: c.RequestedResources,
	}
	fmt.Println("[fetch] request payload built:", reqPayload)

	if err := protocol.WriteEnvelope(writer, "request_resource", reqPayload); err != nil {
		fmt.Println("[error] failed to write request envelope:", err)
		return err
	}
	fmt.Println("[fetch] request envelope sent")

	// 🟢 CLIENT WAITS HERE
	fmt.Println("[fetch] waiting for response envelope")
	respEnv, err := protocol.ReadEnvelope(reader)
	if err != nil {
		fmt.Println("[error] failed to read response envelope:", err)
		return err
	}
	fmt.Println("[fetch] response envelope received")

	// 3️⃣ decode response payload
	metadata, err := protocol.DecodePayload[resourcemanager.AggregateMetadata](respEnv)
	if err != nil {
		fmt.Println("[error] failed to decode response payload:", err)
		return err
	}
	fmt.Println("[fetch] response payload decoded")
	fmt.Println("[fetch] received metadata:", metadata)

	planner := storageplanner.NewStoragePlanner(disk.NewDisk())
	fmt.Println("[fetch] storage planner initialized")

	decesion, err := planner.Decide(c.SaveDir, metadata)
	if err != nil {
		fmt.Println("[error] storage decision failed:", err)
		return err
	}
	fmt.Println("[fetch] storage decision computed:", decesion)

	if err := protocol.WriteEnvelope(writer, "resource_acceptance", decesion); err != nil {
		fmt.Println("[error] failed to send resource acceptance:", err)
		return err
	}
	fmt.Println("[fetch] resource acceptance sent")

	// 4️⃣ DATA TRANSFER PHASE
	fmt.Println("[fetch] starting data transfer phase")

	// Create buffered reader for transfer protocol
	transferReader := bufio.NewReader(conn)

	// Ensure save directory exists
	if err := os.MkdirAll(c.SaveDir, 0755); err != nil {
		fmt.Println("[error] failed to create save directory:", err)
		return fmt.Errorf("create save directory: %w", err)
	}

	receiver := transfer.NewReceiver(transfer.OSFileSystem{}, transferReader, c.SaveDir)

	if err := receiver.Receive(); err != nil {
		fmt.Println("[error] data transfer failed:", err)
		return fmt.Errorf("receive data: %w", err)
	}

	fmt.Println("[fetch] data transfer completed successfully")
	fmt.Println("[fetch] TCP fetch completed successfully")
	return nil
}
