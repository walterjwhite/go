package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"cloud.google.com/go/pubsub/v2"
	"github.com/rs/zerolog/log"
	"github.com/walterjwhite/go/lib/application/logging"
	"github.com/walterjwhite/go/lib/io/compression/zstd"
)

// processMessage handles the processing of a received message
func (c *Conf) processMessage(ms MessageSubscriber, data []byte) error {
	// Validate message size before processing to prevent DoS attacks
	if len(data) > MaxMessageSize {
		return fmt.Errorf("received message size %d exceeds maximum allowed size %d", len(data), MaxMessageSize)
	}

	decrypted, err := c.decrypt(data)
	if err != nil {
		return err
	}

	// Validate size after decryption
	if len(decrypted) > MaxMessageSize {
		return errors.New("decrypted message size exceeds maximum allowed size")
	}

	decompressed, err := c.decompress(decrypted)
	if err != nil {
		return err
	}

	// Validate size after decompression
	if len(decompressed) > MaxMessageSize {
		return errors.New("decompressed message size exceeds maximum allowed size")
	}

	deserialized, err := c.deserialize(ms, decompressed)
	if err != nil {
		return err
	}

	ms.MessageDeserialized(deserialized)
	return nil
}

// https://medium.com/@pinkudebnath/publish-subscribe-in-google-cloud-platform-using-go-client-libraries-e8ea83b606f2
// https://pkg.go.dev/cloud.google.com/go/pubsub/v2#hdr-Receiving
func (c *Conf) Subscribe(subscriptionName string, ms MessageSubscriber) {
	sub := c.client.Subscriber(subscriptionName)
	log.Info().Msgf("subscribed to: %s", subscriptionName)

	err := sub.Receive(c.ctx, func(ctx context.Context, m *pubsub.Message) {
		log.Debug().Msg("received message from subscription")

		err := c.processMessage(ms, m.Data)
		if err != nil {
			logging.Warn(err, "pubsub.Subscribe.ProcessMessage")
		}

		m.Ack() // Acknowledge that we've consumed the message.
	})
	logging.Warn(err, "google_pubsub.subscribe.Receive")
}

func (c *Conf) decrypt(data []byte) ([]byte, error) {
	if c.encryptor == nil {
		return data, nil
	}

	return c.encryptor.Decrypt(data)
}

func (c *Conf) decompress(data []byte) ([]byte, error) {
	if !c.Compress {
		return data, nil
	}

	decompressed, err := zstd.DecompressBuffer(data)
	if err != nil {
		logging.Warn(err, "google_pubsub.subscribe.decompress")
		return nil, err
	}

	return decompressed, nil
}

func (c *Conf) deserialize(ms MessageSubscriber, decompressed []byte) ([]byte, error) {
	if !c.Serialize {
		log.Debug().Msg("not deserializing")
		return decompressed, nil
	}

	var deserialized []byte
	err := json.Unmarshal(decompressed, &deserialized)
	if err != nil {
		ms.MessageParseError(err)
		logging.Warn(err, "google_pubsub.subscribe.Unmarshal")
		return nil, err
	}

	log.Debug().Msg("message deserialized successfully")
	return deserialized, nil
}

type MessageSubscriber interface {
	MessageDeserialized(deserialized []byte)
	MessageParseError(err error)
}
