package fuzzing

import (
	"crypto/sha3"
	"encoding/json"
	"testing"
)

func TestStateTestHashes(t *testing.T) {
	maker := BasicStateTest("Zond")
	AddTransaction(&sender, maker)
	if err := maker.Fill(nil); err != nil {
		t.Fatal(err)
	}
	// A plain transfer emits no logs. Its RLP log list is the single byte 0xc0.
	if got, want := maker.logs, sha3.Sum512([]byte{0xc0}); got != want {
		t.Fatalf("logs hash = %x, want %x", got[:], want)
	}
	if _, err := maker.ToStateTest(); err != nil {
		t.Fatalf("go-qrl rejected the filled state test: %v", err)
	}
	raw, err := json.Marshal(maker.ToSubTest())
	if err != nil {
		t.Fatal(err)
	}
	var decoded stJSON
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	post := decoded.Post["Zond"][0]
	if post.Logs != maker.logs || post.Root != maker.root || decoded.Env.PreviousHash != sha3.Sum512([]byte("0")) {
		t.Fatal("state test hashes did not survive JSON round-trip")
	}
}
