package auth

import (
	"strings"
	"testing"
)

func TestPasswordAndTokens(t *testing.T) {
	hash := Hash("a unique fixture passphrase")
	if !Verify("a unique fixture passphrase", hash) || Verify("incorrect", hash) || Verify("anything", "argon2id$bad") {
		t.Fatal("password verification failed")
	}
	if !strings.HasPrefix(hash, "argon2id$") {
		t.Fatal("password hash algorithm")
	}
	if Token() == Token() || len(Token()) != 43 {
		t.Fatal("token entropy or length")
	}
}
