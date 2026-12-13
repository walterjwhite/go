package google

import (
	"cloud.google.com/go/pubsub/v2"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/rs/zerolog/log"
	"github.com/walterjwhite/go/lib/io/compression/zstd"
	"time"
)

// MaxMessageSize defines the maximum allowed message size (10MB - Google Cloud Pub/Sub limit)
const MaxMessageSize = 10 * 1024 * 1024

// DefaultPublishTimeout bounds a publish that names no timeout of its own. A
// notification is worth seconds, not minutes: the Pub/Sub publisher retries a
// flush for up to a minute, and a caller on a shell prompt or an agent's Stop
// hook pays that wait in the foreground.
const DefaultPublishTimeout = 5 * time.Second

func (c *Conf) Publish(topicName string, message []byte) error {
	return c.publishWith(c.ctx, topicName, message)
}

// PublishWithin publishes with a deadline of its own, so a slow or unreachable
// Pub/Sub costs that much and no more. A non-positive timeout means
// DefaultPublishTimeout.
func (c *Conf) PublishWithin(
	topicName string,
	message []byte,
	timeout time.Duration,
) error {
	if timeout <= 0 {
		timeout = DefaultPublishTimeout
	}
	ctx, cancel := context.WithTimeout(c.ctx, timeout)
	defer cancel()
	return c.publishWith(ctx, topicName, message)
}

func (c *Conf) publishWith(
	ctx context.Context,
	topicName string,
	message []byte,
) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	log.Info().Msgf("publishing to: %v", topicName)

	encrypted, err := c.prepareMessage(message)
	if err != nil {
		return err
	}

	publisher := c.client.Publisher(topicName)
	defer publisher.Stop()

	publishResult := publisher.Publish(ctx, &pubsub.Message{Data: encrypted})
	id, err := publishResult.Get(ctx)
	if err != nil {
		return err
	}

	log.Info().Msgf("published message with ID %s", id)
	return nil
}

// prepareMessage processes a message for publishing (serialization, compression, encryption)
func (c *Conf) prepareMessage(message []byte) ([]byte, error) {
	// Validate message size before processing to prevent DoS attacks
	if len(message) > MaxMessageSize {
		return nil, fmt.Errorf("message size %d exceeds maximum allowed size %d", len(message), MaxMessageSize)
	}

	data, err := c.serialize(message)
	if err != nil {
		return nil, err
	}

	// Validate size after serialization
	if len(data) > MaxMessageSize {
		return nil, errors.New("serialized message size exceeds maximum allowed size")
	}

	compressed, err := c.compress(data)
	if err != nil {
		return nil, err
	}

	// Validate size after compression
	if len(compressed) > MaxMessageSize {
		return nil, errors.New("compressed message size exceeds maximum allowed size")
	}

	encrypted, err := c.encrypt(compressed)
	if err != nil {
		return nil, err
	}

	// Validate final size after encryption
	if len(encrypted) > MaxMessageSize {
		return nil, errors.New("encrypted message size exceeds maximum allowed size")
	}

	return encrypted, nil
}

func (c *Conf) serialize(message []byte) ([]byte, error) {
	if !c.Serialize {
		return message, nil
	}

	return json.Marshal(message)
}

func (c *Conf) encrypt(data []byte) ([]byte, error) {
	if c.encryptor == nil {
		return data, nil
	}

	return c.encryptor.Encrypt(data)
}

func (c *Conf) compress(data []byte) ([]byte, error) {
	if !c.Compress {
		return data, nil
	}

	compressed, err := zstd.CompressBuffer(data)
	return compressed, err
}
