package application

import (
	"context"

	"github.com/rs/zerolog/log"

	"github.com/walterjwhite/go/lib/application/logging"
	"github.com/walterjwhite/go/lib/application/property"

	"os"
	"os/signal"
	"syscall"
)

var (
	Context context.Context
	Cancel  context.CancelFunc
)

func init() {
	Context, Cancel = context.WithCancel(context.Background())
	configureLogging()

	go func() {
		sigchan := make(chan os.Signal, 1)
		signal.Notify(sigchan, os.Interrupt, syscall.SIGTERM)
		<-sigchan

		Cancel()
	}()
}

func Configure(configurations ...any) {
	Load(configurations...)

	configureLogging()

	logIdentifier()
	logStart()
}

func Load(configurations ...any) {
	for i := range configurations {
		if i, ok := configurations[i].(property.PreLoad); ok {
			i.PreLoad()
		}

		property.Load(ApplicationName, configurations[i])

		if i, ok := configurations[i].(property.PostLoad); ok {
			logging.Error(i.PostLoad(Context))
		}
	}
}

func logStart() {
	log.Info().Msg("Application started")
}

// Wait blocks until the application's context is done.
// It also ensures that the log writer is closed gracefully.
func Wait() {
	<-Context.Done()

	log.Info().Msg("Application Context Done")
}

func OnPanic() {
	if r := recover(); r != nil {
		log.Warn().Msgf("panic: %v", r)
		logging.StackTrace(log.Error())

		Cancel()

		return
	}
}
