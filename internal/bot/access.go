package bot

import (
	"fmt"
	"strconv"
	"strings"
)

// RestrictTo limits the bot to the given chat IDs; other chats are ignored silently
// so strangers get no signal the bot exists. Passing no IDs leaves the bot open.
func (b *Bot) RestrictTo(chatIDs []int64) {
	b.allowed = make(map[int64]struct{}, len(chatIDs))
	for _, id := range chatIDs {
		b.allowed[id] = struct{}{}
	}
}

func (b *Bot) permits(chatID int64) bool {
	if b.allowed == nil {
		return true
	}
	_, ok := b.allowed[chatID]
	return ok
}

// ParseChatIDs parses a comma-separated list such as "123, 456".
// Example: ids, err := ParseChatIDs(os.Getenv("ALLOWED_CHAT_IDS"))
func ParseChatIDs(raw string) ([]int64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("chat ID list is empty, want comma-separated integers like \"123,456\"")
	}
	var ids []int64
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid chat ID %q in %q, want an integer: %w", strings.TrimSpace(part), raw, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
