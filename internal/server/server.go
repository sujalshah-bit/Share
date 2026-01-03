package server

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	util "github.com/sujalshah-bit/share/pkg"
)

type Server struct {
	Address string
	ln      net.Listener
	QuitCh  chan struct{}
	wg      *sync.WaitGroup
}

func NewServer() (*Server, error) {
	addr, err := util.GetLANIP()
	if err != nil {
		return nil, err
	}
	tcpServer := &Server{
		Address: addr,
		QuitCh:  make(chan struct{}),
		wg:      &sync.WaitGroup{},
	}
	return tcpServer, nil
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.Address+":0")

	if err != nil {
		return err
	}
	s.ln = ln

	address := ln.Addr().(*net.TCPAddr)
	fmt.Printf("Server started on: %s:%d\n", address.IP, address.Port)

	s.wg.Add(1)
	go s.acceptLoop()

	<-s.QuitCh

	// stop accepting connections
	s.ln.Close()
	done := make(chan struct{})

	go func() {
		s.wg.Wait()
		close(done)
	}()

	// wait for all go routines to stop gracefully
	select {
	case <-done:
		fmt.Println("All connections closed gracefully")
	case <-time.After(10 * time.Second):
		fmt.Println("Shutdown timeout, forcing exit")
	}
	return nil
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()

		if err != nil {
			select {
			case <-s.QuitCh:
				fmt.Println("Closing Accept loop")
				return
			default:
				fmt.Printf("Error accepting connection: %v\n", err)
				continue
			}
		}

		s.wg.Add(1)
		go s.readLoop(conn)
	}
}

func (s *Server) readLoop(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()
	buf := make([]byte, 2048)

	for {
		// Set read deadline to allow checking for shutdown
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

		n, err := conn.Read(buf)
		if err != nil {
			select {
			case <-s.QuitCh:
				fmt.Printf("Connection %s closed due to shutdown\n", conn.RemoteAddr())
				return
			default:
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					// Timeout, continue to check for shutdown
					continue
				}
				fmt.Printf("Error reading from %s: %v\n", conn.RemoteAddr(), err)
				return
			}
		}

		// do the job
		fmt.Printf("Data from %s: %q\n", conn.RemoteAddr(), buf[:n])
	}
}

func (s *Server) Shutdown() {
	close(s.QuitCh)
}

func InitServer() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	tcpServer, err := NewServer()

	if err != nil {
		log.Fatal(err)
	}

	errCh := make(chan error)
	go func() {
		errCh <- tcpServer.Start()
	}()

	select {
	case <-sigCh:
		fmt.Print("Closing the server... \n")
		tcpServer.Shutdown()
		if err := <-errCh; err != nil {
			log.Fatal(err)
		}
	case err := <-errCh:
		if err != nil {
			log.Fatal(err)
		}
	}
	fmt.Print("Server Stopped!")
}
