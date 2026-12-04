package zstd

import (
	"context"

	"github.com/walterjwhite/go/lib/io/compression"
)

// ZstdCompressor implements the Compressor interface using zstd
type ZstdCompressor struct{}

// NewCompressor creates a new zstd compressor
func NewCompressor() compression.Compressor {
	return &ZstdCompressor{}
}

// Compress compresses data using zstd
func (c *ZstdCompressor) Compress(data []byte) ([]byte, error) {
	return CompressBuffer(data)
}

// Decompress decompresses data using zstd
func (c *ZstdCompressor) Decompress(data []byte) ([]byte, error) {
	return DecompressBuffer(data)
}

// ContextCompressor extends Compressor with context-aware operations
type ContextCompressor interface {
	compression.Compressor
	CompressWithContext(ctx context.Context, data []byte) ([]byte, error)
	DecompressWithContext(ctx context.Context, data []byte) ([]byte, error)
}

// ZstdContextCompressor implements ContextCompressor interface
type ZstdContextCompressor struct{}

// NewContextCompressor creates a new zstd compressor with context support
func NewContextCompressor() ContextCompressor {
	return &ZstdContextCompressor{}
}

// Compress compresses data using zstd (context-free wrapper)
func (c *ZstdContextCompressor) Compress(data []byte) ([]byte, error) {
	return c.CompressWithContext(context.Background(), data)
}

// Decompress decompresses data using zstd (context-free wrapper)
func (c *ZstdContextCompressor) Decompress(data []byte) ([]byte, error) {
	return c.DecompressWithContext(context.Background(), data)
}

// CompressWithContext compresses data with context support for cancellation
func (c *ZstdContextCompressor) CompressWithContext(ctx context.Context, data []byte) ([]byte, error) {
	// Check for context cancellation before starting
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return CompressBuffer(data)
}

// DecompressWithContext decompresses data with context support for cancellation
func (c *ZstdContextCompressor) DecompressWithContext(ctx context.Context, data []byte) ([]byte, error) {
	// Check for context cancellation before starting
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return DecompressBuffer(data)
}
