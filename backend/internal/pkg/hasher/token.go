package hasher

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"strings"
)

// NewToken returns a random URL-safe token with n random bytes, e.g. for
// refresh tokens.
func NewToken(r io.Reader, n int) (string, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken returns the SHA-256 of a high-entropy token, hex encoded. Used for
// refresh tokens, which are random enough not to need a secret key.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewNumericCode returns a uniformly random code of the given number of
// digits, with leading zeros, e.g. "042917".
func NewNumericCode(r io.Reader, digits int) (string, error) {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	n, err := rand.Int(r, limit)
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%0*d", digits, n), nil
}

// CodeHasher hashes short one-time codes with HMAC-SHA256 and a server
// secret. A 6-digit code has only a million values, so a plain hash could be
// reversed by trying them all; the secret key prevents that.
type CodeHasher struct {
	key []byte
}

func NewCodeHasher(secret string) *CodeHasher {
	return &CodeHasher{key: []byte(secret)}
}

// Hash returns the hex HMAC of the parts (e.g. email, purpose, code).
func (c *CodeHasher) Hash(parts ...string) string {
	mac := hmac.New(sha256.New, c.key)
	mac.Write([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(mac.Sum(nil))
}

// Equal reports, in constant time, whether hash matches the HMAC of parts.
func (c *CodeHasher) Equal(hash string, parts ...string) bool {
	return hmac.Equal([]byte(c.Hash(parts...)), []byte(hash))
}
