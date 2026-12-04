package application

import (
	"context"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"io"
	"os"
	"testing"
	"time"
)

func TestConfigure(t *testing.T) {
	// a simple test to ensure Configure runs without panicking
	Configure()
}

func TestOnPanic(t *testing.T) {
	// We expect OnPanic to recover, log, and then call Cancel.
	// The test will pass if Cancel is called.
	localCtx, localCancel := context.WithCancel(context.Background())
	Context = localCtx
	Cancel = localCancel

	go func() {
		defer OnPanic()
		panic("test panic")
	}()

	<-Context.Done()
	// reset context for other tests
	Context, Cancel = context.WithCancel(context.Background())
}

func TestWait(t *testing.T) {
	go func() {
		time.Sleep(100 * time.Millisecond)
		Cancel()
	}()

	Wait()
}

func TestMain(m *testing.M) {
	// suppress logging for tests
	originalWriter := log.Logger
	log.Logger = zerolog.New(io.Discard)
	defer func() { log.Logger = originalWriter }()

	os.Exit(m.Run())
}
