package bot

import (
	"context"
	"sync"
	"time"

	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/telegram"
)

const (
	pollTimeoutSec = 30
	retryDelay     = 3 * time.Second
)

// UpdateSource yields Telegram updates (satisfied by *telegram.Client).
type UpdateSource interface {
	GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]telegram.Update, error)
}

// MessageFunc handles one incoming message (satisfied by Bot.HandleMessage).
type MessageFunc func(ctx context.Context, msg telegram.Message)

// Run long-polls src until ctx ends, handling each message concurrently.
// In-flight handlers finish before Run returns.
func Run(ctx context.Context, src UpdateSource, handle MessageFunc) {
	var wg sync.WaitGroup
	defer wg.Wait()
	var offset int64
	for ctx.Err() == nil {
		updates, err := src.GetUpdates(ctx, offset, pollTimeoutSec)
		if err != nil {
			sleep(ctx, retryDelay)
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			if u.Message != nil {
				dispatch(ctx, &wg, handle, *u.Message)
			}
		}
	}
}

func dispatch(ctx context.Context, wg *sync.WaitGroup, handle MessageFunc, msg telegram.Message) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		handle(ctx, msg)
	}()
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
