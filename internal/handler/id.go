package handler

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
)

func (h *Handler) handleID(ctx context.Context, bot *telego.Bot, msg *telego.Message) {
	chatLabel := "Chat ID"
	if msg.Chat.Type == telego.ChatTypeGroup || msg.Chat.Type == telego.ChatTypeSupergroup {
		chatLabel = "Group ID"
	}

	text := fmt.Sprintf("🆔 IDs\n\n👤 User ID: %d\n💬 %s: %d", msg.From.ID, chatLabel, msg.Chat.ID)
	if msg.MessageThreadID != 0 {
		text += fmt.Sprintf("\n🧵 Topic ID: %d", msg.MessageThreadID)
	}
	h.send(ctx, bot, msg, text)
}
