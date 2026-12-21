// Package webhookauth holds the credential primitives shared by inbound
// defensive webhook integrations: token hashing, encrypted signing-secret
// storage, HMAC request verification with a replay window, and bounded
// in-memory per-source rate limiting.
package webhookauth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"crypto/hmac"
	"crypto/subtle"
)

// SignatureWindow bounds clock skew for timestamped HMAC headers.
const SignatureWindow = 5 * time.Minute

// ErrInvalidSignature covers malformed timestamps and mismatched HMACs.
var ErrInvalidSignature = errors.New("invalid webhook signature")

// HashToken returns the stable SHA-256 digest stored for a bearer token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ValidateTimestamp rejects a missing, malformed, or stale unix-seconds
// timestamp before any secret material is decrypted.
func ValidateTimestamp(timestamp string, now time.Time) error {
	unix, err := strconv.ParseInt(strings.TrimSpace(timestamp), 10, 64)
	if err != nil {
		return ErrInvalidSignature
	}
	if delta := now.Sub(time.Unix(unix, 0)); delta > SignatureWindow || delta < -SignatureWindow {
		return ErrInvalidSignature
	}
	return nil
}

// Sign returns the lowercase hex HMAC-SHA256 over timestamp + "." + body.
func Sign(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyMAC compares an optional "sha256=" prefixed signature with the
// expected HMAC in constant time.
func VerifyMAC(secret, signature, timestamp string, body []byte) bool {
	expected := Sign(secret, timestamp, body)
	provided := strings.ToLower(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(signature)), "sha256="))
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}
