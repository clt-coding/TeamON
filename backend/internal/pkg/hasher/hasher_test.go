package hasher

import (
	"bytes"
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"testing"
)

// fastParams keep the tests quick; the format and logic are the same.
var fastParams = Argon2idParams{Memory: 64, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}

// Same rule as the users_password_hash_format constraint in the database.
var dbHashFormat = regexp.MustCompile(`^\$(argon2id\$v=\d+\$m=\d+,t=\d+,p=\d+\$|2[aby]\$\d{2}\$)`)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("no randomness") }

func TestPasswordHashAndVerify(t *testing.T) {
	h := NewPasswordHasher(fastParams)

	hash, err := h.Hash("correct horse battery")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("hash %q has an unexpected prefix", hash)
	}
	if !dbHashFormat.MatchString(hash) {
		t.Errorf("hash %q would be rejected by the database constraint", hash)
	}

	if ok, err := h.Verify("correct horse battery", hash); err != nil || !ok {
		t.Errorf("Verify(right password) = %v, %v; want true", ok, err)
	}
	if ok, err := h.Verify("wrong password", hash); err != nil || ok {
		t.Errorf("Verify(wrong password) = %v, %v; want false", ok, err)
	}

	other, _ := h.Hash("correct horse battery")
	if other == hash {
		t.Error("two hashes of the same password are equal: salt is not random")
	}
}

func TestDefaultParamsHash(t *testing.T) {
	h := NewPasswordHasher(DefaultParams)
	hash, err := h.Hash("pw")
	if err != nil || !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("Hash() = %q, %v", hash, err)
	}
}

func TestPasswordHashRandomError(t *testing.T) {
	h := NewPasswordHasher(fastParams)
	h.rand = failingReader{}
	if _, err := h.Hash("pw"); err == nil {
		t.Error("Hash() with a failing random source: want error")
	}
}

func TestVerifyInvalidHashes(t *testing.T) {
	h := NewPasswordHasher(fastParams)
	valid, _ := h.Hash("pw")
	parts := strings.Split(valid, "$")

	tests := map[string]string{
		"empty":           "",
		"bcrypt":          "$2b$12$R9h/cIPz0gi.URNNX3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jWMUW",
		"wrong version":   strings.Replace(valid, "v=19", "v=16", 1),
		"bad version":     strings.Replace(valid, "v=19", "v=x", 1),
		"bad params":      strings.Replace(valid, "m=64,t=1,p=1", "m=x", 1),
		"bad salt":        strings.Join([]string{"", parts[1], parts[2], parts[3], "!!!", parts[5]}, "$"),
		"bad key":         strings.Join([]string{"", parts[1], parts[2], parts[3], parts[4], "!!!"}, "$"),
		"empty key":       strings.Join([]string{"", parts[1], parts[2], parts[3], parts[4], ""}, "$"),
		"too many fields": valid + "$extra",
		"argon2i, not id": strings.Replace(valid, "argon2id", "argon2i", 1),
	}
	for name, encoded := range tests {
		t.Run(name, func(t *testing.T) {
			ok, err := h.Verify("pw", encoded)
			if !errors.Is(err, ErrInvalidHash) || ok {
				t.Errorf("Verify() = %v, %v; want false, ErrInvalidHash", ok, err)
			}
		})
	}
}

func TestNewToken(t *testing.T) {
	a, err := NewToken(rand.Reader, 32)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewToken(rand.Reader, 32)
	if a == b {
		t.Error("two tokens are equal")
	}
	if len(a) != 43 || strings.ContainsAny(a, "+/=") {
		t.Errorf("token %q is not 32 bytes of URL-safe base64", a)
	}
	if _, err := NewToken(failingReader{}, 32); err == nil {
		t.Error("NewToken() with a failing random source: want error")
	}
}

func TestHashToken(t *testing.T) {
	h := HashToken("abc")
	if h != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("HashToken(abc) = %s, want its SHA-256", h)
	}
}

func TestNewNumericCode(t *testing.T) {
	code, err := NewNumericCode(rand.Reader, 6)
	if err != nil || !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
		t.Errorf("NewNumericCode() = %q, %v", code, err)
	}

	// All-zero randomness must still give 6 digits (leading zeros kept).
	zero, err := NewNumericCode(bytes.NewReader(make([]byte, 64)), 6)
	if err != nil || zero != "000000" {
		t.Errorf("NewNumericCode(zeros) = %q, %v; want 000000", zero, err)
	}

	if _, err := NewNumericCode(failingReader{}, 6); err == nil {
		t.Error("NewNumericCode() with a failing random source: want error")
	}
}

func TestCodeHasher(t *testing.T) {
	c := NewCodeHasher("secret-1")
	h := c.Hash("nyxie@example.com", "AUTH", "123456")

	if !c.Equal(h, "nyxie@example.com", "AUTH", "123456") {
		t.Error("Equal() = false for the same input")
	}
	if c.Equal(h, "nyxie@example.com", "AUTH", "123457") {
		t.Error("Equal() = true for another code")
	}
	if c.Equal(h, "vexon@example.com", "AUTH", "123456") {
		t.Error("Equal() = true for another email: the code must be bound to the email")
	}
	if NewCodeHasher("secret-2").Equal(h, "nyxie@example.com", "AUTH", "123456") {
		t.Error("Equal() = true with another secret")
	}
	// Parts are separated, so "ab"+"c" differs from "a"+"bc".
	if c.Hash("ab", "c") == c.Hash("a", "bc") {
		t.Error("Hash() is ambiguous across part boundaries")
	}
}
