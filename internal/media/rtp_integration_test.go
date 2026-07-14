package media_test

import (
	"testing"
	"time"

	"github.com/lixuanqun/go-mrcp/internal/media"
)

func TestEndpointSendRecv(t *testing.T) {
	recv, err := media.Listen("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer recv.Close()

	got := make(chan []byte, 1)
	recv.Handler = func(pt byte, payload []byte) {
		select {
		case got <- append([]byte(nil), payload...):
		default:
		}
	}
	go recv.StartRecv()

	send, err := media.Listen("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer send.Close()
	send.SetRemote("127.0.0.1", recv.Port())
	payload := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	if err := send.Send(payload, true); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-got:
		if string(p) != string(payload) {
			t.Fatalf("%v", p)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
}
