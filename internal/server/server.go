package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"time"

	util "github.com/sujalshah-bit/share/pkg"
)

type Server struct {
	addr string
	ln   net.Listener
}

func NewServer() (*Server, error) {
	addr, err := util.GetLANIP()
	if err != nil {
		return nil, err
	}
	return &Server{addr: addr}, nil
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
	defer conn.Close()

	buf := make([]byte, 2048)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			conn.SetReadDeadline(time.Now().Add(time.Second))
			n, err := conn.Read(buf)
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					continue
				}
				return
			}
			fmt.Println("Data:", string(buf[:n]))
		}
	}
}
