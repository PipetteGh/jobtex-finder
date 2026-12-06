package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

const (
	argonTime    = 2
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
)

// Vault manages AES-256-GCM encryption at rest and HS256 JWT signing keys.
type Vault struct {
	aead   cipher.AEAD
	jwtKey []byte
}

// NewVault loads or creates secret.key and jwt.key under keyDir (never overwriting existing files).
func NewVault(keyDir string, envSecretHex string) (*Vault, error) {
	if err := os.MkdirAll(keyDir, 0o700); err != nil {
		return nil, fmt.Errorf("create key dir: %w", err)
	}

	var encKey []byte
	var err error
	if envSecretHex != "" {
		encKey, err = hex.DecodeString(strings.TrimSpace(envSecretHex))
		if err != nil || len(encKey) != 32 {
			return nil, errors.New("JOBTEX_SECRET_KEY must be 64 hex characters (32 bytes)")
		}
	} else {
		encKey, err = loadOrCreateKey(filepath.Join(keyDir, "secret.key"), 32)
		if err != nil {
			return nil, fmt.Errorf("load secret.key: %w", err)
		}
	}

	jwtKey, err := loadOrCreateKey(filepath.Join(keyDir, "jwt.key"), 32)
	if err != nil {
		return nil, fmt.Errorf("load jwt.key: %w", err)
	}

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil, fmt.Errorf("aes cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("aes-gcm: %w", err)
	}
	return &Vault{aead: aead, jwtKey: jwtKey}, nil
}

func loadOrCreateKey(path string, n int) ([]byte, error) {
	if raw, err := os.ReadFile(path); err == nil {
		trimmed := strings.TrimSpace(string(raw))
		decoded, decErr := hex.DecodeString(trimmed)
		if decErr == nil && len(decoded) == n {
			return decoded, nil
		}
		if len(raw) == n {
			return raw, nil
		}
		return nil, fmt.Errorf("invalid key length in %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	buf := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return nil, err
	}
	encoded := hex.EncodeToString(buf)
	if err := os.WriteFile(path, []byte(encoded), 0o600); err != nil {
		return nil, err
	}
	return buf, nil
}

// Seal encrypts plaintext using AES-256-GCM bound to aad (e.g. "llm_providers.api_key_enc").
func (v *Vault) Seal(plaintext string, aad string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	nonce := make([]byte, v.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ct := v.aead.Seal(nonce, nonce, []byte(plaintext), []byte(aad))
	return "v1:" + base64.StdEncoding.EncodeToString(ct), nil
}

// Open decrypts a ciphertext sealed with Seal and the matching aad.
func (v *Vault) Open(sealed string, aad string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	if !strings.HasPrefix(sealed, "v1:") {
		return "", errors.New("unsupported ciphertext format")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(sealed, "v1:"))
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	ns := v.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("ciphertext too short")
	}
	pt, err := v.aead.Open(nil, raw[:ns], raw[ns:], []byte(aad))
	if err != nil {
		return "", fmt.Errorf("decrypt secret (%s): %w", aad, err)
	}
	return string(pt), nil
}

// ValidatePasswordStrength enforces >=8 characters containing letters, numbers, and special characters.
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters and include a mixture of letters, numbers, and special characters")
	}
	var hasLetter, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	if !hasLetter || !hasDigit || !hasSpecial {
		return errors.New("password must be at least 8 characters and include a mixture of letters, numbers, and special characters (e.g. !@#$%)")
	}
	return nil
}

// HashPassword computes a salted Argon2id password hash after enforcing password strength.
func HashPassword(password string) (string, error) {
	if err := ValidatePasswordStrength(password); err != nil {
		return "", err
	}
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyPassword checks password against an Argon2id encoded hash in constant time.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "argon2id" {
		return false
	}
	var mem, tm uint32
	var th uint8
	if _, err := fmt.Sscanf(parts[2], "m=%d,t=%d,p=%d", &mem, &tm, &th); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, tm, mem, th, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// Claims represents authenticated JWT session claims.
type Claims struct {
	UserID string `json:"uid"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	SID    string `json:"sid"`
	jwt.RegisteredClaims
}

// IssueToken creates a signed HS256 JWT token valid for ttl.
func (v *Vault) IssueToken(userID, email, role, sessionID string, ttl time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		SID:    sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			Issuer:    "jobtex-finder",
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(v.jwtKey)
}

// ParseToken validates and decodes an HS256 JWT token.
func (v *Vault) ParseToken(tokenStr string) (*Claims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return v.jwtKey, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*Claims)
	if !ok || !tok.Valid {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

// RandomToken returns a URL-safe cryptographically random hex token of n bytes.
func RandomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
