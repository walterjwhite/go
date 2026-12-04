package zstd

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
)

// DefaultMaxDecompressedSize defines the maximum allowed decompressed output size
// to prevent decompression bomb attacks (DoS via memory exhaustion)
const DefaultMaxDecompressedSize = 1024 * 1024 * 1024 // 1 GB

// ErrDecompressionLimitExceeded is returned when decompressed data exceeds the limit
var ErrDecompressionLimitExceeded = errors.New("decompression limit exceeded: potential decompression bomb")

// decoderOptions holds the global decoder configuration with safety limits
var decoderOptions = []zstd.DOption{
	zstd.WithDecoderConcurrency(0), // Use GOMAXPROCS
	zstd.WithDecoderMaxMemory(DefaultMaxDecompressedSize),
}

// getDecoder creates a new decoder with proper error handling
func getDecoder(in io.Reader) (*zstd.Decoder, error) {
	return zstd.NewReader(in, decoderOptions...)
}

// DecompressStream decompresses data from an io.Reader to an io.Writer
func DecompressStream(in io.Reader, out io.Writer) error {
	return DecompressStreamWithContext(context.Background(), in, out)
}

// DecompressStreamWithContext decompresses data with context support for cancellation
func DecompressStreamWithContext(ctx context.Context, in io.Reader, out io.Writer) (err error) {
	// Handle closing the input reader if it implements io.Closer
	if closer, ok := in.(io.Closer); ok {
		defer func() {
			if cerr := closer.Close(); err == nil {
				err = cerr
			}
		}()
	}

	d, err := getDecoder(in)
	if err != nil {
		return fmt.Errorf("failed to create decoder: %w", err)
	}

	// Wrap output with a limiting writer to prevent decompression bombs
	limitedOut := &limitingWriter{w: out, limit: DefaultMaxDecompressedSize}

	// Use context-aware copy
	done := make(chan error, 1)
	go func() {
		_, copyErr := io.Copy(limitedOut, d)
		done <- copyErr
	}()

	select {
	case <-ctx.Done():
		// Close decoder in main goroutine to prevent WaitGroup reuse
		d.Close()
		return ctx.Err()
	case copyErr := <-done:
		// Close decoder normally after copy completes
		d.Close()
		if copyErr != nil {
			if errors.Is(copyErr, errWriteLimitExceeded) {
				return ErrDecompressionLimitExceeded
			}
			return copyErr
		}
	}

	return nil
}

// limitingWriter wraps an io.Writer and enforces a byte limit
type limitingWriter struct {
	w     io.Writer
	limit int64
	wrote int64
}

var errWriteLimitExceeded = errors.New("write limit exceeded")

func (lw *limitingWriter) Write(p []byte) (int, error) {
	if lw.wrote+int64(len(p)) > lw.limit {
		return 0, errWriteLimitExceeded
	}
	n, err := lw.w.Write(p)
	lw.wrote += int64(n)
	return n, err
}

// DecompressBuffer decompresses a byte slice with size limit protection
func DecompressBuffer(src []byte) ([]byte, error) {
	d, err := zstd.NewReader(nil, decoderOptions...)
	if err != nil {
		return nil, fmt.Errorf("failed to create decoder: %w", err)
	}
	defer d.Close()

	result, err := d.DecodeAll(src, nil)
	if err != nil {
		return nil, err
	}

	// Verify decompressed size is within limits
	if int64(len(result)) > DefaultMaxDecompressedSize {
		return nil, ErrDecompressionLimitExceeded
	}

	return result, nil
}
