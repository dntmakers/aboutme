package protocol_test

import (
	"bytes"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func FuzzDecode(f *testing.F) {
	all := examples(f)
	for _, name := range []string{
		"Request", "DeliveryState", "Journal", "AdminCommand/config_finish", "ChallengeReply/pending", "Reply/result", "Authorization/ssh",
	} {
		f.Add([]byte(all[name]))
	}
	f.Add([]byte(indentedExamples(f)["DeliveryState"]))
	for _, raw := range []string{"", "null", "{}", "[]", `{"verb":"status"}`, `{"verb":"\ud800"}`, `{"kind":"ssh","run_id":-0}`} {
		f.Add([]byte(raw))
	}
	table := decoders()
	f.Fuzz(func(t *testing.T, raw []byte) {
		for name, decode := range table {
			value, err := decode(raw)
			if err != nil {
				continue
			}
			encoded, err := protocol.Encode(value)
			if err != nil || !bytes.Equal(encoded, raw) {
				t.Errorf("%s: accepted %q but encodes %q, %v", name, raw, encoded, err)
			}
		}
		state, err := protocol.DecodeEmbedded[protocol.DeliveryState](raw)
		if err != nil {
			return
		}
		encoded, err := protocol.Encode(state)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := protocol.Decode[protocol.DeliveryState](encoded); err != nil {
			t.Errorf("embedded value does not decode again: %v", err)
		}
	})
}
