package property

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/walterjwhite/go/lib/application/logging"
)

// TODO: allow other sources (REDIS, etcd, etc.)
// TODO: allow writing properties
// type ConfigurationReader interface {
// 	Load(config interface{})
// }

type PreLoad interface {
	PreLoad()
}

type PostLoad interface {
	PostLoad(ctx context.Context) error
}

func Load(applicationName string, config any) {
	log.Debug().Msgf("loading configuration for: %T", config)

	// TODO: The current implementation does not enforce precedence.
	// For example, env variables do not override file properties if the struct fields are already set.
	// A proper implementation would load each source into a separate struct and then merge them.
	logging.Warn(LoadFile(applicationName, config), "LoadFile")

	LoadEnv(config)
	LoadCli(config)
	LoadSecrets(config)

	validateRequiredFields(config)

	log.Debug().Msgf("configuration loaded for: %T", config)
}
