package handler

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
)

func (h *Handler) handleChatID(ctx context.Context, bot *telego.Bot, msg *telego.Message) {
	text := fmt.Sprintf("💬 Chat ID: %d", msg.Chat.ID)
	if msg.MessageThreadID != 0 {
		text += fmt.Sprintf("\n🧵 Topic ID: %d", msg.MessageThreadID)
	}
	h.send(ctx, bot, msg, text)
}
