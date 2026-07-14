package transport_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/lixuanqun/go-mrcp/internal/transport"
	"github.com/lixuanqun/go-mrcp/mrcp"
)

func TestTCPRoundTrip(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan *mrcp.Message, 1)
	srv := &transport.Server{
		Addr: "127.0.0.1:0",
		Handler: func(conn net.Conn, msg *mrcp.Message) []*mrcp.Message {
			done <- msg
			return []*mrcp.Message{
				mrcp.NewResponse(200, "IN-PROGRESS", msg.RequestID, msg.ChannelIdentifier()),
			}
		},
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe(ctx) }()
	time.Sleep(50 * time.Millisecond)

	addr := srv.AddrString()
	c, err := transport.Dial(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	req := mrcp.NewRequest(mrcp.MethodRecognize, 42, "ch1@speechrecog")
	if err := transport.WriteMessage(c, req); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-done:
		if got.RequestID != 42 {
			t.Fatalf("%d", got.RequestID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting handler")
	}

	resp, err := mrcp.Read(c)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != 200 || resp.RequestState != "IN-PROGRESS" {
		t.Fatalf("%+v", resp)
	}
	cancel()
}
