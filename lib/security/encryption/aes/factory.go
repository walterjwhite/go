package aes

import (
	"github.com/walterjwhite/go/lib/security/encryption"
)

// NewAESFromFile creates a new AES encryptor from a file
// This is a factory function that returns the interface type
func NewAESFromFile(path string) (encryption.Encryptor, error) {
	return FromFile(path)
}

// NewAES creates a new AES encryptor from a key
// This is a factory function that returns the interface type
func NewAES(key []byte) (encryption.Encryptor, error) {
	return New(key)
}

// NewAESFromEnv creates a new AES encryptor from an environment variable
// This is a factory function that returns the interface type
// The environment variable should contain a hex-encoded 16, 24, or 32 byte key
func NewAESFromEnv(envVarName string) (encryption.Encryptor, error) {
	return FromEnv(envVarName)
}
