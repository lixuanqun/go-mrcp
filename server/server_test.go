package server_test

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lixuanqun/go-mrcp/engine"
	"github.com/lixuanqun/go-mrcp/internal/sdp"
	"github.com/lixuanqun/go-mrcp/internal/transport"
	"github.com/lixuanqun/go-mrcp/mrcp"
	"github.com/lixuanqun/go-mrcp/server"
)

func TestBuildSDPAnswerAndRecognize(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := server.New(server.Config{
		SIPHost:  "127.0.0.1",
		MRCPAddr: "127.0.0.1:0",
		RTPHost:  "127.0.0.1",
		RTPMin:   41000,
		RTPMax:   41020,
		Factory:  &engine.MockFactory{ASRText: "hello", ASRDelay: 150 * time.Millisecond},
	})
	go func() { _ = srv.StartMRCP(ctx) }()
	time.Sleep(80 * time.Millisecond)

	offerData, err := os.ReadFile(filepath.Join("..", "testdata", "sdp", "mod_unimrcp_offer_recog.sdp"))
	if err != nil {
		t.Fatal(err)
	}
	offer, err := sdp.Parse(string(offerData))
	if err != nil {
		t.Fatal(err)
	}
	answer, sess, err := srv.BuildSDPAnswer(offer, "call-test-1")
	if err != nil {
		t.Fatal(err)
	}
	if sess.ChannelID == "" {
		t.Fatal("empty channel")
	}
	ansSess, err := sdp.Parse(answer)
	if err != nil {
		t.Fatal(err)
	}
	if ansSess.ControlMedia().Attr("channel") != sess.ChannelID {
		t.Fatal(ansSess.ControlMedia().Attr("channel"))
	}

	c, err := transport.Dial(srv.MRCPListenAddr())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	req := mrcp.NewRequest(mrcp.MethodRecognize, 1, sess.ChannelID)
	req.SetHeader("Content-Type", "text/plain")
	req.Body = []byte("grammar")
	if err := transport.WriteMessage(c, req); err != nil {
		t.Fatal(err)
	}
	resp, err := mrcp.Read(c)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != 200 || resp.RequestState != "IN-PROGRESS" {
		t.Fatalf("%+v", resp)
	}

	deadline := time.After(3 * time.Second)
	for {
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		ev, err := mrcp.Read(c)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				select {
				case <-deadline:
					t.Fatal("timeout waiting RECOGNITION-COMPLETE")
				default:
					continue
				}
			}
			t.Fatal(err)
		}
		if ev.Kind == mrcp.KindEvent && ev.Method == mrcp.EventRecognitionComplete {
			break
		}
		select {
		case <-deadline:
			t.Fatal("timeout")
		default:
		}
	}
	srv.CloseSession("call-test-1")
}
