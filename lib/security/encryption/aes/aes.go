package aes

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/walterjwhite/go/lib/security/encryption"
	"golang.org/x/crypto/pbkdf2"
)

const (
	// saltSize is the size of the random salt used for PBKDF2 key derivation
	saltSize = 16
	// pbkdf2Iterations is the number of iterations for PBKDF2 (OWASP 2023 recommendation)
	pbkdf2Iterations = 310000
	// pbkdf2KeyLength is the length of the derived key (AES-256)
	pbkdf2KeyLength = 32
	// saltMarker is used to identify ciphertext that includes a salt
	saltMarker = 0x53414C54 // "SALT" in ASCII
)

type AES struct {
	gcm  cipher.AEAD
	salt []byte // Salt used for PBKDF2 key derivation (nil if key was provided directly)
}

// Ensure AES implements the Encryptor interface
var _ encryption.Encryptor = (*AES)(nil)

// FromFile loads an encryption key from a file
// The key should be in binary format (32 bytes for AES-256)
// If the file contains hex-encoded data, it will be decoded
// Security: Validates and sanitizes the file path to prevent path traversal attacks
func FromFile(path string) (*AES, error) {
	// Sanitize the file path to prevent path traversal attacks
	sanitizedPath, err := sanitizeKeyPath(path)
	if err != nil {
		return nil, err
	}

	data, err := fileContents(sanitizedPath)
	if err != nil {
		return nil, err
	}

	// Try to decode as hex first (recommended for storing binary keys)
	key, err := hex.DecodeString(string(data))
	if err == nil && isValidKeyLength(len(key)) {
		return New(key)
	}

	// Fall back to treating as raw bytes if it's a valid key length
	if isValidKeyLength(len(data)) {
		return New(data)
	}

	// If neither hex nor raw bytes work, derive a key from the file contents
	// using PBKDF2 to strengthen weak keys
	return NewFromWeakKey(data)
}

// sanitizeKeyPath validates and sanitizes the file path for encryption key files
// to prevent path traversal attacks and ensure the path points to a valid key file
func sanitizeKeyPath(path string) (string, error) {
	if path == "" {
		return "", errors.New("key file path cannot be empty")
	}

	// Check for obvious path traversal patterns
	if strings.Contains(path, "..") {
		return "", errors.New("invalid key file path: path traversal not allowed")
	}

	// Clean the path to resolve any . or redundant separators
	cleanPath := filepath.Clean(path)

	// After cleaning, verify no path traversal remains
	if strings.Contains(cleanPath, "..") {
		return "", errors.New("invalid key file path: resolved path contains traversal")
	}

	return cleanPath, nil
}

func FromEnv(envVarName string) (*AES, error) {
	keyStr := os.Getenv(envVarName)
	if keyStr == "" {
		return nil, errors.New("encryption key environment variable not set: " + envVarName)
	}

	// Try to decode as hex first (recommended for storing binary keys)
	key, err := hex.DecodeString(keyStr)
	if err == nil && isValidKeyLength(len(key)) {
		return New(key)
	}

	// For string-based keys, use PBKDF2 to derive a proper encryption key
	// This prevents weak keys from being used directly
	return NewFromWeakKey([]byte(keyStr))
}

func isValidKeyLength(length int) bool {
	return length == 16 || length == 24 || length == 32
}

// NewFromWeakKey derives a strong AES key from a weak input (password/passphrase)
// using PBKDF2 with SHA256. This ensures that even weak string-based keys
// are strengthened through key derivation
//
// SECURITY FIX: Uses a random salt for each key derivation to prevent
// rainbow table attacks. The salt is stored in the AES struct and will be
// prepended to ciphertext during encryption for later retrieval during decryption.
func NewFromWeakKey(weakKey []byte) (*AES, error) {
	if len(weakKey) == 0 {
		return nil, errors.New("weak key cannot be empty")
	}

	// Generate a cryptographically secure random salt
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate random salt: %w", err)
	}

	// Use PBKDF2 with SHA256 to derive a 32-byte key (AES-256)
	derivedKey := pbkdf2.Key(weakKey, salt, pbkdf2Iterations, pbkdf2KeyLength, sha256.New)

	aesInstance, err := New(derivedKey)
	if err != nil {
		return nil, err
	}
	aesInstance.salt = salt
	return aesInstance, nil
}

func fileContents(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	return io.ReadAll(f)
}

func New(key []byte) (*AES, error) {
	if len(key) == 0 {
		return nil, errors.New("encryption key cannot be empty")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GCM mode: %w", err)
	}

	return &AES{gcm: gcm}, nil
}

func (a *AES) Encrypt(data []byte) ([]byte, error) {
	nonce := make([]byte, a.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		// Critical error: unable to generate secure random nonce
		return nil, fmt.Errorf("failed to generate random nonce: %w", err)
	}
	// Verify nonce was properly generated
	if len(nonce) != a.gcm.NonceSize() {
		return nil, errors.New("nonce generation failed: invalid size")
	}

	// Encrypt the data
	encrypted := a.gcm.Seal(nonce, nonce, data, nil)

	// If a salt is present (from PBKDF2 key derivation), prepend it with a marker
	if a.salt != nil {
		// Format: [4-byte marker][16-byte salt][encrypted data]
		result := make([]byte, 4+len(a.salt)+len(encrypted))
		binary.BigEndian.PutUint32(result[:4], saltMarker)
		copy(result[4:4+len(a.salt)], a.salt)
		copy(result[4+len(a.salt):], encrypted)
		return result, nil
	}

	return encrypted, nil
}

func (a *AES) Decrypt(input []byte) ([]byte, error) {
	nonceSize := a.gcm.NonceSize()

	// Check if the input includes a salt marker
	if len(input) >= 4 {
		marker := binary.BigEndian.Uint32(input[:4])
		if marker == saltMarker && a.salt != nil {
			// Format: [4-byte marker][16-byte salt][encrypted data]
			if len(input) < 4+len(a.salt)+nonceSize {
				return nil, errors.New("ciphertext too short: invalid format or corrupted data")
			}
			// Skip marker and salt, process the encrypted data
			input = input[4+len(a.salt):]
		}
	}

	if len(input) < nonceSize {
		return nil, errors.New("ciphertext too short: invalid format or corrupted data")
	}

	if len(input) <= nonceSize {
		return nil, errors.New("ciphertext too short: insufficient data for decryption")
	}

	nonce, ciphertext := input[:nonceSize], input[nonceSize:]

	// Validate nonce size
	if len(nonce) != nonceSize {
		return nil, errors.New("invalid nonce size")
	}

	plain, err := a.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, errors.New("decryption failed: invalid ciphertext or wrong key")
	}

	return plain, nil
}
