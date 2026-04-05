package handler

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"
)

func (h *Handler) handleMyID(ctx context.Context, bot *telego.Bot, msg *telego.Message) {
	h.send(ctx, bot, msg, fmt.Sprintf("👤 Your Telegram ID: %d", msg.From.ID))
}
