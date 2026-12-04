package logging

import (
	"fmt"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"runtime/debug"
)

func Error(err error, contextuals ...any) {
	if err == nil {
		return
	}

	if contextuals != nil || len(contextuals) > 0 {
		for i := range contextuals {
			log.Warn().Interface(fmt.Sprintf("contextual: %d", i), contextuals[i]).Msg("Contextual")
		}
	}

	log.Error().Msgf("error - %s", err.Error())
	StackTrace(log.Error())

	log.Panic().Err(err).Msg("Error")
}

func Warn(err error, message string) {
	if err == nil {
		return
	}

	//log.Error().Stack().Err(err).Msg(message)
	log.Warn().Msgf("%s - %s", message, err.Error())
	StackTrace(log.Warn())
}

func StackTrace(e *zerolog.Event) {
	stackTrace := debug.Stack()
	e.Msgf("Stack trace:\n%s", stackTrace)
}
