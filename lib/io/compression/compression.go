package compression

// Compressor defines the interface for compression operations
type Compressor interface {
	// Compress compresses the given data and returns the compressed result
	Compress(data []byte) ([]byte, error)
	// Decompress decompresses the given data and returns the original result
	Decompress(data []byte) ([]byte, error)
}
