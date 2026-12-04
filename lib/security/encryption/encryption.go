package encryption

// Encryptor defines the interface for encryption operations
type Encryptor interface {
	// Encrypt encrypts the given data and returns the ciphertext
	// The ciphertext includes the nonce and should be stored/transmitted as-is
	Encrypt(data []byte) ([]byte, error)

	// Decrypt decrypts the given ciphertext and returns the plaintext
	// The input should include the nonce prepended to the ciphertext
	Decrypt(ciphertext []byte) ([]byte, error)
}
