package zstd

import (
	"context"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
)

// DefaultMaxEncodedSize defines the maximum allowed encoded output size
// to prevent compression-based DoS attacks
const DefaultMaxEncodedSize = 1024 * 1024 * 1024 // 1 GB

// encoderOptions holds the global encoder configuration
var encoderOptions = []zstd.EOption{
	zstd.WithEncoderConcurrency(0), // Use GOMAXPROCS
	zstd.WithEncoderCRC(true),      // Enable CRC for integrity checking
}

// getEncoder creates a new encoder with proper error handling
func getEncoder(out io.Writer) (*zstd.Encoder, error) {
	return zstd.NewWriter(out, encoderOptions...)
}

// CompressStream compresses data from an io.Reader to an io.Writer
func CompressStream(in io.Reader, out io.Writer) (err error) {
	return CompressStreamWithContext(context.Background(), in, out)
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (cr *contextReader) Read(p []byte) (int, error) {
	select {
	case <-cr.ctx.Done():
		return 0, cr.ctx.Err()
	default:
	}
	return cr.r.Read(p)
}

// CompressStreamWithContext compresses data with context support for cancellation
func CompressStreamWithContext(ctx context.Context, in io.Reader, out io.Writer) (err error) {
	// Handle closing the output writer if it implements io.Closer
	if closer, ok := out.(io.Closer); ok {
		defer func() {
			if cerr := closer.Close(); err == nil {
				err = cerr
			}
		}()
	}

	enc, err := getEncoder(out)
	if err != nil {
		return fmt.Errorf("failed to create encoder: %w", err)
	}

	done := make(chan error, 1)
	go func() {
		_, copyErr := io.Copy(enc, &contextReader{ctx: ctx, r: in})
		done <- copyErr
	}()

	select {
	case <-ctx.Done():
		<-done
		if cerr := enc.Close(); cerr != nil && err == nil {
			err = cerr
		}
		return ctx.Err()
	case copyErr := <-done:
		if cerr := enc.Close(); cerr != nil && err == nil {
			err = cerr
		}
		if copyErr != nil {
			return copyErr
		}
	}

	return nil
}

// CompressBuffer compresses a byte slice using a properly initialized encoder
func CompressBuffer(src []byte) ([]byte, error) {
	enc, err := zstd.NewWriter(nil, encoderOptions...)
	if err != nil {
		return nil, fmt.Errorf("failed to create encoder: %w", err)
	}
	defer func() { _ = enc.Close() }()

	result := enc.EncodeAll(src, make([]byte, 0, len(src)))
	return result, nil
}
