package sdp_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lixuanqun/go-mrcp/internal/sdp"
)

func TestParseModUnimrcpOffer(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "sdp", "mod_unimrcp_offer_recog.sdp")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := sdp.Parse(string(data))
	if err != nil {
		t.Fatal(err)
	}
	ctrl := sess.ControlMedia()
	if ctrl == nil || ctrl.Port != 9 || ctrl.Resource() != "speechrecog" {
		t.Fatalf("%+v", ctrl)
	}
	audio := sess.AudioMedia()
	if audio == nil || audio.Port != 4000 {
		t.Fatalf("%+v", audio)
	}
	if audio.Attr("mid") != "1" || ctrl.Attr("cmid") != "1" {
		t.Fatal("cmid/mid mismatch")
	}
}

func TestAnswerRoundTrip(t *testing.T) {
	ans := &sdp.Session{
		Origin:   "go-mrcp 1 1 IN IP4 127.0.0.1",
		ConnAddr: "127.0.0.1",
		Media: []sdp.Media{
			{
				Type: "application", Port: 1544, Proto: "TCP/MRCPv2", Formats: []string{"1"},
				Attrs: []sdp.Attr{
					{Name: "setup", Value: "passive"},
					{Name: "connection", Value: "new"},
					{Name: "channel", Value: "abc@speechrecog"},
					{Name: "cmid", Value: "1"},
				},
			},
			{
				Type: "audio", Port: 5000, Proto: "RTP/AVP", Formats: []string{"0", "8"},
				Attrs: []sdp.Attr{
					{Name: "rtpmap", Value: "0 PCMU/8000"},
					{Name: "rtpmap", Value: "8 PCMA/8000"},
					{Name: "recvonly"},
					{Name: "mid", Value: "1"},
				},
			},
		},
	}
	raw := ans.Encode()
	got, err := sdp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.ControlMedia().Port != 1544 {
		t.Fatal(got.ControlMedia().Port)
	}
}
