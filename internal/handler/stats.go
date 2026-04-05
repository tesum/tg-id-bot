package handler

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
)

func (h *Handler) handleStats(ctx context.Context, bot *telego.Bot, msg *telego.Message) {
	if h.adminID == 0 || msg.From.ID != h.adminID {
		h.send(ctx, bot, msg, "⛔ This command is only available to the bot administrator.")
		return
	}

	h.mu.Lock()
	users := len(h.users)
	commands := h.commands
	h.mu.Unlock()

	h.send(ctx, bot, msg, fmt.Sprintf(
		"📊 Stats\n\n👥 Unique users: %d\n⚡ Commands processed: %d",
		users, commands,
	))
}
