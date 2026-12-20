package verification

import (
	"strings"
	"testing"
)

func TestVerificationConfig(t *testing.T) {
	if config, err := New("", ""); err != nil || config != nil {
		t.Fatal("verification should be off by default")
	}
	for _, pair := range [][2]string{{"https://example.com", ""}, {"http://example.com", strings.Repeat("00", 32)}, {"https://example.com", "bad"}} {
		if _, err := New(pair[0], pair[1]); err == nil {
			t.Fatal("invalid config accepted", pair)
		}
	}
}

// Shared interoperability fixture with tego-verify/test/protocol.test.ts.
func TestMiniAppTickets(t *testing.T) {
	config, err := New("https://example.com", strings.Repeat("00", 32))
	if err != nil {
		t.Fatal(err)
	}
	const nonce = "AQEBAQEBAQEBAQEBAQEBAQ"
	const challenge = "v1.c.12345.2000000120.AQEBAQEBAQEBAQEBAQEBAQ.6Vvr5VGTS4vE9yMME1j0WJ1cZEIsOHlH1Q7ogjZFARg"
	const proof = "v1.p.12345.2000000120.AQEBAQEBAQEBAQEBAQEBAQ.eOP_LXIYJVv0Xmg1rTAXFORUWtgEVSnKZeyDwGakgog"
	if got := config.Ticket("c", 12345, 2000000120, nonce); got != challenge {
		t.Fatal(got)
	}
	if got, ok := config.ParseProof(proof, 12345, 2000000119); !ok || got != nonce {
		t.Fatal("Mini App proof rejected")
	}
	if _, ok := config.ParseProof(proof, 12345, 2000000120); ok {
		t.Fatal("expired proof accepted")
	}
}
