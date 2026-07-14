package transport

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"

	"github.com/lixuanqun/go-mrcp/mrcp"
)

// Handler processes an inbound MRCP message and may return replies to send.
type Handler func(conn net.Conn, msg *mrcp.Message) []*mrcp.Message

// Server is a TCP/MRCPv2 listener. Multiple channels may share a connection.
type Server struct {
	Addr    string
	Handler Handler
	Log     *slog.Logger

	ln net.Listener
	mu sync.Mutex
}

// ListenAndServe starts accepting connections until ctx cancelled.
func (s *Server) ListenAndServe(ctx context.Context) error {
	if s.Log == nil {
		s.Log = slog.Default()
	}
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.ln = ln
	s.mu.Unlock()

	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		c, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return err
			}
		}
		go s.serveConn(ctx, c)
	}
}

// AddrString returns the bound address.
func (s *Server) AddrString() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		return s.Addr
	}
	return s.ln.Addr().String()
}

func (s *Server) serveConn(ctx context.Context, c net.Conn) {
	defer c.Close()
	br := bufio.NewReader(c)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		msg, err := mrcp.Read(br)
		if err != nil {
			if err != io.EOF {
				s.Log.Debug("mrcp read closed", "err", err)
			}
			return
		}
		s.Log.Debug("mrcp recv", "kind", msg.Kind, "method", msg.Method, "status", msg.Status, "rid", msg.RequestID)
		if s.Handler == nil {
			continue
		}
		replies := s.Handler(c, msg)
		for _, r := range replies {
			if err := WriteMessage(c, r); err != nil {
				s.Log.Warn("mrcp write failed", "err", err)
				return
			}
		}
	}
}

// WriteMessage encodes and writes msg to w.
func WriteMessage(w io.Writer, msg *mrcp.Message) error {
	b, err := msg.Encode()
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// Dial opens a client TCP connection (useful for tests).
func Dial(addr string) (net.Conn, error) {
	return net.Dial("tcp", addr)
}

// LocalPort extracts TCP port from host:port.
func LocalPort(addr string) (int, error) {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return 0, err
	}
	var p int
	_, err = fmt.Sscanf(port, "%d", &p)
	return p, err
}
