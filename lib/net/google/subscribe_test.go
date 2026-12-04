package google

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/walterjwhite/go/lib/security/encryption/aes"
)

// MockMessageSubscriber for testing
type MockMessageSubscriber struct {
	receivedMessages [][]byte
	parseErrors      []error
	mu               sync.Mutex
}

func (m *MockMessageSubscriber) MessageDeserialized(deserialized []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.receivedMessages = append(m.receivedMessages, deserialized)
}

func (m *MockMessageSubscriber) MessageParseError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.parseErrors = append(m.parseErrors, err)
}

// func setupMockPubSubForSubscribe(ctx context.Context, t *testing.T) (*pubsub.Client, *pstest.Server, func()) {
// 	srv := pstest.NewServer()
// 	client, err := pubsub.NewClient(ctx, "project-id", option.WithoutAuthentication(), option.WithEndpoint(srv.Addr)) // Added options
// 	assert.NoError(t, err)
//
// 	return client, srv, func() {
// 		err := client.Close()
// 		if err != nil {
// 			t.Logf("Failed to close client: %v", err)
// 		}
//
// 		err = srv.Close()
// 		if err != nil {
// 			t.Logf("Failed to close server: %v", err)
// 		}
// 	}
// }

func TestConf_decrypt(t *testing.T) {
	data := []byte("encrypted data")

	// No encryptor
	conf := &Conf{encryptor: nil}
	decrypted, err := conf.decrypt(data)
	assert.NoError(t, err)
	assert.Equal(t, data, decrypted)

	// With encryptor
	key := []byte("01234567890123456789012345678901")
	aesInstance, err := aes.New(key)
	assert.NoError(t, err)

	conf.encryptor = aesInstance
	originalData := []byte("test data to decrypt")
	encrypted, err := conf.encrypt(originalData)
	assert.NoError(t, err)

	decrypted, err = conf.decrypt(encrypted)
	assert.NoError(t, err)
	assert.Equal(t, originalData, decrypted)
}

func TestConf_decompress(t *testing.T) {
	originalData := []byte("some data to decompress")

	// Not compressed
	conf := &Conf{Compress: false}
	decompressed, err := conf.decompress(originalData)
	assert.NoError(t, err)
	assert.Equal(t, originalData, decompressed)

	// Compressed (actual compression using zstd, then decompress)
	conf.Compress = true
	compressedData, err := conf.compress(originalData) // Use the compress method from publish.go (same package)
	assert.NoError(t, err)
	decompressed, err = conf.decompress(compressedData)
	assert.NoError(t, err)
	assert.Equal(t, originalData, decompressed)

	// Test with invalid compressed data
	conf.Compress = true
	invalidCompressedData := []byte{0x01, 0x02, 0x03}
	decompressed, err = conf.decompress(invalidCompressedData)
	assert.Error(t, err) // Should return error for invalid data
	assert.Nil(t, decompressed)
}

func TestConf_deserialize(t *testing.T) {
	mockSubscriber := &MockMessageSubscriber{}
	originalMessage := []byte("test message")

	// Not serialized
	conf := &Conf{Serialize: false}
	deserialized, err := conf.deserialize(mockSubscriber, originalMessage)
	assert.NoError(t, err)
	assert.Equal(t, originalMessage, deserialized)

	// Serialized (JSON marshaled originalMessage)
	conf.Serialize = true
	jsonMarshaledMessage, _ := json.Marshal(originalMessage)
	deserialized, err = conf.deserialize(mockSubscriber, jsonMarshaledMessage)
	assert.NoError(t, err)
	assert.Equal(t, originalMessage, deserialized)
	assert.Len(t, mockSubscriber.receivedMessages, 0) // Should not be called directly by deserialize helper

	// Test with invalid JSON when Serialize is true
	invalidJson := []byte(`{"key": "value"`)
	deserialized, err = conf.deserialize(mockSubscriber, invalidJson)
	assert.Error(t, err)
	assert.Nil(t, deserialized)
	assert.Len(t, mockSubscriber.parseErrors, 1) // Error should be logged by subscriber
}

func TestConf_Subscribe(t *testing.T) {
	// This test verifies the Subscribe function's message processing path
	// Since we can't easily mock full pub/sub with subscriptions in tests,
	// we test the individual components that Subscribe uses

	// Test the decrypt path
	conf := &Conf{encryptor: nil}
	data := []byte("test data")
	decrypted, err := conf.decrypt(data)
	assert.NoError(t, err)
	assert.Equal(t, data, decrypted)

	// Test the decompress path
	conf.Compress = false
	decompressed, err := conf.decompress(data)
	assert.NoError(t, err)
	assert.Equal(t, data, decompressed)

	conf.Compress = true
	originalData := []byte("some data to decompress")
	compressedData, err := conf.compress(originalData)
	assert.NoError(t, err)
	decompressed, err = conf.decompress(compressedData)
	assert.NoError(t, err)
	assert.Equal(t, originalData, decompressed)

	// Test the deserialize path
	mockSubscriber := &MockMessageSubscriber{}
	conf.Serialize = false
	deserialized, err := conf.deserialize(mockSubscriber, data)
	assert.NoError(t, err)
	assert.Equal(t, data, deserialized)

	conf.Serialize = true
	jsonMarshaledMessage, _ := json.Marshal(originalData)
	deserialized, err = conf.deserialize(mockSubscriber, jsonMarshaledMessage)
	assert.NoError(t, err)
	assert.Equal(t, originalData, deserialized)
}

func TestConf_processMessage(t *testing.T) {
	mockSubscriber := &MockMessageSubscriber{}
	conf := &Conf{
		Serialize: false,
		Compress:  false,
		encryptor: nil,
	}

	message := []byte("test message")
	err := conf.processMessage(mockSubscriber, message)
	assert.NoError(t, err)
	assert.Len(t, mockSubscriber.receivedMessages, 1)
	assert.Equal(t, message, mockSubscriber.receivedMessages[0])

	// Test with serialization
	mockSubscriber2 := &MockMessageSubscriber{}
	conf.Serialize = true
	jsonMessage, _ := json.Marshal(message)
	err = conf.processMessage(mockSubscriber2, jsonMessage)
	assert.NoError(t, err)
	assert.Len(t, mockSubscriber2.receivedMessages, 1)
	assert.Equal(t, message, mockSubscriber2.receivedMessages[0])

	// Test with compression
	mockSubscriber3 := &MockMessageSubscriber{}
	conf.Serialize = false
	conf.Compress = true
	compressedMessage, err := conf.compress(message)
	assert.NoError(t, err)
	err = conf.processMessage(mockSubscriber3, compressedMessage)
	assert.NoError(t, err)
	assert.Len(t, mockSubscriber3.receivedMessages, 1)
	assert.Equal(t, message, mockSubscriber3.receivedMessages[0])

	// Test with both serialization and compression
	mockSubscriber4 := &MockMessageSubscriber{}
	conf.Serialize = true
	conf.Compress = true
	jsonMsg, _ := json.Marshal(message)
	compressedJsonMsg, err := conf.compress(jsonMsg)
	assert.NoError(t, err)
	err = conf.processMessage(mockSubscriber4, compressedJsonMsg)
	assert.NoError(t, err)
	assert.Len(t, mockSubscriber4.receivedMessages, 1)
	assert.Equal(t, message, mockSubscriber4.receivedMessages[0])

	// Test deserialization error path
	mockSubscriber5 := &MockMessageSubscriber{}
	conf.Serialize = true
	conf.Compress = false
	invalidJSON := []byte(`{"incomplete": json`)
	err = conf.processMessage(mockSubscriber5, invalidJSON)
	assert.Error(t, err)
	assert.Len(t, mockSubscriber5.parseErrors, 1)
}
