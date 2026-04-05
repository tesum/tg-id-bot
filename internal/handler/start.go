package handler

import (
	"context"

	"github.com/mymmrac/telego"
)

func (h *Handler) handleStart(ctx context.Context, bot *telego.Bot, msg *telego.Message) {
	h.send(ctx, bot, msg,
		"👋 Welcome! I can tell you Telegram IDs.\n\n"+
			"Available commands:\n"+
			"🔍 /id — show all IDs (user, chat, and group if applicable)\n"+
			"👤 /myid — show your Telegram user ID\n"+
			"💬 /chatid — show the current chat or group ID",
	)
}
