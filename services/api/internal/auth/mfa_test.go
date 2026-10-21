package auth

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestTOTPRFC6238AndReplay(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	for _, fixture := range []struct {
		at   int64
		code string
	}{{59, "287082"}, {1111111109, "081804"}, {1111111111, "050471"}, {1234567890, "005924"}, {2000000000, "279037"}, {20000000000, "353130"}} {
		step, ok := VerifyTOTP(secret, fixture.code, time.Unix(fixture.at, 0), -1)
		if !ok {
			t.Fatal("RFC vector", fixture)
		}
		if _, ok = VerifyTOTP(secret, fixture.code, time.Unix(fixture.at, 0), step); ok {
			t.Fatal("replayed OTP accepted")
		}
	}
	if _, ok := VerifyTOTP(secret, "00000", time.Now(), -1); ok {
		t.Fatal("invalid code length")
	}
}
func TestMFAAuthenticatedEncryption(t *testing.T) {
	key := []byte(strings.Repeat("k", 32))
	secret := MFASecret()
	a, e := Seal(key, secret)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := Seal(key, secret)
	if a == b {
		t.Fatal("nonce reused")
	}
	raw, e := Open(key, a)
	if e != nil || raw != secret {
		t.Fatal("roundtrip")
	}
	if _, e = Open([]byte(strings.Repeat("z", 32)), a); e == nil {
		t.Fatal("wrong key accepted")
	}
	if _, e = Open(key, a[:len(a)-3]); e == nil {
		t.Fatal("tampered ciphertext accepted")
	}
}
