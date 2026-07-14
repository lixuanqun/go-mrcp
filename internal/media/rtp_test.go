package media

import "testing"

func TestRTPRoundTrip(t *testing.T) {
	payload := []byte{1, 2, 3, 4}
	raw := BuildRTP(PayloadPCMU, 10, 100, 0xabcd, true, payload)
	pkt, err := ParseRTP(raw)
	if err != nil {
		t.Fatal(err)
	}
	if pkt.PayloadType != PayloadPCMU || pkt.SequenceNumber != 10 || pkt.Timestamp != 100 || !pkt.Marker {
		t.Fatalf("%+v", pkt)
	}
	if string(pkt.Payload) != string(payload) {
		t.Fatal(pkt.Payload)
	}
}
