package bot

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/cobalt"
)

func TestHandleMessageIgnoresUnlistedChat(t *testing.T) {
	r := &fakeResolver{items: []cobalt.Media{{URL: "http://x/v", Kind: cobalt.KindVideo}}}
	m := &fakeMessenger{}
	b := newBot(r, fakeDownloader{}, m)
	b.RestrictTo([]int64{99})
	b.HandleMessage(context.Background(), message("https://x.com/v"))
	if r.asked != "" || len(m.texts) != 0 || len(m.files) != 0 {
		t.Fatalf("asked=%q texts=%v files=%v, want the message ignored entirely", r.asked, m.texts, m.files)
	}
}

func TestHandleMessageServesListedChat(t *testing.T) {
	r := &fakeResolver{items: []cobalt.Media{{URL: "http://x/v", Kind: cobalt.KindVideo}}}
	m := &fakeMessenger{}
	b := newBot(r, fakeDownloader{}, m)
	b.RestrictTo([]int64{1})
	b.HandleMessage(context.Background(), message("https://x.com/v"))
	if len(m.files) != 1 {
		t.Fatalf("files=%v, want the listed chat served", m.files)
	}
}

func TestParseChatIDsAcceptsCommaSeparatedList(t *testing.T) {
	got, err := ParseChatIDs("1, 22 ,333")
	if err != nil || !reflect.DeepEqual(got, []int64{1, 22, 333}) {
		t.Fatalf("got %v, %v; want [1 22 333]", got, err)
	}
}

func TestParseChatIDsRejectsEmptyAndGarbage(t *testing.T) {
	if _, err := ParseChatIDs(""); err == nil {
		t.Fatal("got nil error for empty input, want failure")
	}
	if _, err := ParseChatIDs("12,abc"); err == nil || !strings.Contains(err.Error(), "abc") {
		t.Fatalf("got %v, want error naming the bad value abc", err)
	}
}
