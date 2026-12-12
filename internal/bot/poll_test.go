package bot

import (
	"context"
	"sync"
	"testing"

	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/telegram"
)

type fakeUpdates struct {
	batches [][]telegram.Update
	offsets []int64
	cancel  context.CancelFunc
}

func (f *fakeUpdates) GetUpdates(_ context.Context, offset int64, _ int) ([]telegram.Update, error) {
	f.offsets = append(f.offsets, offset)
	if len(f.batches) == 0 {
		f.cancel()
		return nil, nil
	}
	next := f.batches[0]
	f.batches = f.batches[1:]
	return next, nil
}

func TestRunAdvancesOffsetAndHandlesEachMessage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	msg := &telegram.Message{Text: "hi"}
	src := &fakeUpdates{cancel: cancel, batches: [][]telegram.Update{
		{{UpdateID: 5, Message: msg}, {UpdateID: 6}},
	}}
	var mu sync.Mutex
	handled := 0
	Run(ctx, src, func(_ context.Context, _ telegram.Message) {
		mu.Lock()
		handled++
		mu.Unlock()
	})
	if handled != 1 {
		t.Fatalf("handled=%d, want 1 (updates without a message are skipped)", handled)
	}
	if len(src.offsets) < 2 || src.offsets[1] != 7 {
		t.Fatalf("offsets=%v, want the second poll to ask for 7", src.offsets)
	}
}
