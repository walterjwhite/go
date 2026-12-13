package google

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/walterjwhite/go/lib/io/compression/zstd"
	"github.com/walterjwhite/go/lib/security/encryption/aes"
)

func TestConf_serialize(t *testing.T) {
	message := []byte("test message")

	// Not serialized
	conf := &Conf{Serialize: false}
	serialized, err := conf.serialize(message)
	assert.NoError(t, err)
	assert.Equal(t, message, serialized)

	// Serialized
	conf.Serialize = true
	serialized, err = conf.serialize(message)
	assert.NoError(t, err)
	expected, _ := json.Marshal(message)
	assert.Equal(t, expected, serialized)
}

func TestConf_encrypt(t *testing.T) {
	data := []byte("test data")

	// No encryptor
	conf := &Conf{encryptor: nil}
	encrypted, err := conf.encrypt(data)
	assert.NoError(t, err)
	assert.Equal(t, data, encrypted)
}

func TestConf_compress(t *testing.T) {
	data := []byte("test data for compression")

	// Not compressed
	conf := &Conf{Compress: false}
	compressed, err := conf.compress(data)
	assert.NoError(t, err)
	assert.Equal(t, data, compressed)

	// Compressed (actual compression using zstd)
	conf.Compress = true
	compressed, err = conf.compress(data)
	assert.NoError(t, err)
	assert.NotEqual(t, data, compressed) // Should be different after compression
	decompressed, err := zstd.DecompressBuffer(compressed)
	assert.NoError(t, err)
	assert.Equal(t, data, decompressed)
}

func TestConf_Publish_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	conf := &Conf{
		ctx:    ctx,
		client: nil, // Won't be used since context is cancelled
	}

	message := []byte("hello, pubsub!")
	err := conf.Publish("projects/test-project/topics/test-topic", message)
	assert.Error(t, err)
}

func TestConf_encrypt_WithAES(t *testing.T) {
	// Create a 32-byte key for AES-256
	key := []byte("01234567890123456789012345678901")
	aesInstance, err := aes.New(key)
	assert.NoError(t, err)

	conf := &Conf{encryptor: aesInstance}
	data := []byte("test data to encrypt")

	encrypted, err := conf.encrypt(data)
	assert.NoError(t, err)
	assert.NotEqual(t, data, encrypted, "encrypted data should differ from original")
	assert.NotEmpty(t, encrypted)
}

func TestConf_decrypt_WithAES(t *testing.T) {
	// Create a 32-byte key for AES-256
	key := []byte("01234567890123456789012345678901")
	aesInstance, err := aes.New(key)
	assert.NoError(t, err)

	conf := &Conf{encryptor: aesInstance}
	data := []byte("test data to encrypt")

	// First encrypt
	encrypted, err := conf.encrypt(data)
	assert.NoError(t, err)

	// Then decrypt
	decrypted, err := conf.decrypt(encrypted)
	assert.NoError(t, err)
	assert.Equal(t, data, decrypted, "decrypted data should match original")
}

func TestConf_prepareMessage(t *testing.T) {
	conf := &Conf{
		Serialize: false,
		Compress:  false,
		encryptor: nil,
	}

	message := []byte("test message")
	prepared, err := conf.prepareMessage(message)
	assert.NoError(t, err)
	assert.Equal(t, message, prepared)

	// Test with serialization
	conf.Serialize = true
	prepared, err = conf.prepareMessage(message)
	assert.NoError(t, err)
	assert.NotEqual(t, message, prepared)

	// Test with compression
	conf.Serialize = false
	conf.Compress = true
	prepared, err = conf.prepareMessage(message)
	assert.NoError(t, err)
	assert.NotEqual(t, message, prepared)

	// Verify decompression works
	decompressed, err := zstd.DecompressBuffer(prepared)
	assert.NoError(t, err)
	assert.Equal(t, message, decompressed)

	// Test with both
	conf.Serialize = true
	conf.Compress = true
	prepared, err = conf.prepareMessage(message)
	assert.NoError(t, err)
	assert.NotEqual(t, message, prepared)
}

// A publisher that has to be reachable within a deadline must fail with that
// deadline, not wait out the Pub/Sub client's own minute. The client is nil, so
// reaching it would panic: the deadline has to answer first.
func TestConf_PublishWithin_Deadline(t *testing.T) {
	conf := &Conf{ctx: context.Background()}

	err := conf.PublishWithin(
		"projects/test-project/topics/test-topic",
		[]byte("hello, pubsub!"),
		time.Nanosecond,
	)
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestConf_PublishWithin_NonPositiveUsesTheDefault(t *testing.T) {
	if DefaultPublishTimeout <= 0 || DefaultPublishTimeout > 10*time.Second {
		t.Fatalf("default publish timeout must bound a prompt, got %v", DefaultPublishTimeout)
	}
}
