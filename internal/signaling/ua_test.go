package signaling_test

import (
	"strings"
	"testing"

	"github.com/lixuanqun/go-mrcp/internal/sdp"
	"github.com/lixuanqun/go-mrcp/server"
)

// Ensure SDP answer used by signaling stays compatible with fixture offer.
func TestOfferFixtureStillValid(t *testing.T) {
	raw := `v=0
o=FreeSWITCH 8000 8000 IN IP4 10.0.0.10
s=-
c=IN IP4 10.0.0.10
t=0 0
m=application 9 TCP/MRCPv2 1
a=setup:active
a=connection:new
a=resource:speechrecog
a=cmid:1
m=audio 4000 RTP/AVP 0 8
a=rtpmap:0 PCMU/8000
a=rtpmap:8 PCMA/8000
a=sendonly
a=mid:1
`
	offer, err := sdp.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.New(server.Config{
		SIPHost:  "127.0.0.1",
		MRCPAddr: "127.0.0.1:1544",
		RTPHost:  "127.0.0.1",
		RTPMin:   42000,
		RTPMax:   42010,
	})
	ans, sess, err := srv.BuildSDPAnswer(offer, "cid")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ans, "TCP/MRCPv2") || !strings.Contains(ans, sess.ChannelID) {
		t.Fatal(ans)
	}
	srv.CloseSession("cid")
}
