package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestValidSignature(t *testing.T) {
	body := []byte(`{"ref":"refs/heads/main"}`)
	mac := hmac.New(sha256.New, []byte("a-long-enough-secret"))
	mac.Write(body)
	good := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !validSignature("a-long-enough-secret", body, good) {
		t.Error("good signature refused")
	}
	for _, bad := range []string{"", "sha256=", "sha1=abcd", good[:len(good)-2] + "00"} {
		if validSignature("a-long-enough-secret", body, bad) {
			t.Errorf("bad signature %q accepted", bad)
		}
	}
}
