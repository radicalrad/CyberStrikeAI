package webhookauth

import (
	"crypto/rand"
	"strings"
	"sync"
	"testing"
	"time"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestHashToken(t *testing.T) {
	if got := HashToken("test-token"); got != "4c5dc9b7708905f77f5e5d16316b5dfb425e68cb326dcd55a860e90a7707031e" {
		t.Fatalf("HashToken = %q", got)
	}
}

func TestSignAndVerifyMAC(t *testing.T) {
	body := []byte(`{"a":1}`)
	signature := Sign("test-secret", "1700000000", body)
	if signature != "8cb2c3355fca388e9ac2caec004f4d5d7045d74937ab5faad61dc11682247a9f" {
		t.Fatalf("Sign = %q", signature)
	}
	if !VerifyMAC("test-secret", signature, "1700000000", body) {
		t.Fatal("valid signature rejected")
	}
	if !VerifyMAC("test-secret", "sha256="+strings.ToUpper(signature), "1700000000", body) {
		t.Fatal("prefixed signature rejected")
	}
	if VerifyMAC("other-secret", signature, "1700000000", body) {
		t.Fatal("wrong secret accepted")
	}
	if VerifyMAC("test-secret", signature, "1700000001", body) {
		t.Fatal("wrong timestamp accepted")
	}
	if VerifyMAC("test-secret", signature, "1700000000", []byte(`{"a":2}`)) {
		t.Fatal("tampered body accepted")
	}
}

func TestValidateTimestampWindow(t *testing.T) {
	now := time.Unix(1700000000, 0)
	for _, tc := range []struct {
		name      string
		timestamp string
		wantErr   bool
	}{
		{"exact", "1700000000", false},
		{"within future skew", "1700000299", false},
		{"within past skew", "1699999701", false},
		{"too old", "1699999699", true},
		{"too new", "1700000301", true},
		{"not a number", "yesterday", true},
		{"empty", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTimestamp(tc.timestamp, now)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateTimestamp(%q) error = %v, wantErr %v", tc.timestamp, err, tc.wantErr)
			}
		})
	}
}

func TestEncryptDecryptSecret(t *testing.T) {
	key := testKey(t)
	encoded, err := EncryptSecret(key, "owner\x00source-1", "top-secret")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(encoded, "top-secret") {
		t.Fatal("ciphertext leaks plaintext")
	}
	plain, err := DecryptSecret(key, "owner\x00source-1", encoded)
	if err != nil || plain != "top-secret" {
		t.Fatalf("DecryptSecret = %q, %v", plain, err)
	}
	if _, err = DecryptSecret(key, "owner\x00source-2", encoded); err == nil {
		t.Fatal("ciphertext opened under a different AAD")
	}
	other := testKey(t)
	if _, err = DecryptSecret(other, "owner\x00source-1", encoded); err == nil {
		t.Fatal("ciphertext opened with a different key")
	}
	if _, err = DecryptSecret(key, "owner\x00source-1", "not-base64"); err == nil {
		t.Fatal("invalid encoding accepted")
	}
}

func TestRateLimiterPerKeyAndWindow(t *testing.T) {
	var limiter RateLimiter
	now := time.Unix(1700000000, 0)
	if !limiter.AllowAt("a", 0, now) {
		t.Fatal("non-positive limit must allow")
	}
	if !limiter.AllowAt("a", 2, now) || !limiter.AllowAt("a", 2, now) {
		t.Fatal("first two calls must pass")
	}
	if limiter.AllowAt("a", 2, now) {
		t.Fatal("third call in the window must be limited")
	}
	if !limiter.AllowAt("b", 2, now) {
		t.Fatal("limits must be per key")
	}
	if limiter.AllowAt("a", 2, now.Add(time.Minute)) {
		t.Fatal("exactly one minute has not elapsed")
	}
	if !limiter.AllowAt("a", 2, now.Add(time.Minute+time.Second)) {
		t.Fatal("window must reset after one minute")
	}
}

func TestRateLimiterConcurrent(t *testing.T) {
	var limiter RateLimiter
	now := time.Unix(1700000000, 0)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if limiter.AllowAt("shared", 5, now) {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 5 {
		t.Fatalf("allowed = %d, want 5", allowed)
	}
}
