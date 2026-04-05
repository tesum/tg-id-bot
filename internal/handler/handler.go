package handler

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

type Handler struct {
	adminID int64

	mu       sync.Mutex
	users    map[int64]struct{}
	commands int64
}

func New(adminID int64) *Handler {
	return &Handler{
		adminID: adminID,
		users:   make(map[int64]struct{}),
	}
}

// send replies to msg, preserving the topic thread when applicable.
func (h *Handler) send(ctx context.Context, bot *telego.Bot, msg *telego.Message, text string) {
	params := tu.Message(tu.ID(msg.Chat.ID), text)
	if msg.MessageThreadID != 0 {
		params.MessageThreadID = msg.MessageThreadID
	}
	if _, err := bot.SendMessage(ctx, params); err != nil {
		slog.Error("send message", "error", err)
	}
}

func (h *Handler) track(userID int64) {
	h.mu.Lock()
	h.users[userID] = struct{}{}
	h.commands++
	h.mu.Unlock()
}

// Register consumes updates from the channel and dispatches commands.
func (h *Handler) Register(ctx context.Context, bot *telego.Bot, updates <-chan telego.Update) {
	for update := range updates {
		if update.Message == nil || update.Message.From == nil {
			continue
		}

		text := update.Message.Text
		// Extract command without bot username suffix (e.g. /start@mybot -> /start)
		cmd := strings.SplitN(text, "@", 2)[0]

		switch cmd {
		case "/start":
			h.track(update.Message.From.ID)
			h.handleStart(ctx, bot, update.Message)
		case "/id":
			h.track(update.Message.From.ID)
			h.handleID(ctx, bot, update.Message)
		case "/myid":
			h.track(update.Message.From.ID)
			h.handleMyID(ctx, bot, update.Message)
		case "/chatid":
			h.track(update.Message.From.ID)
			h.handleChatID(ctx, bot, update.Message)
		case "/stats":
			h.track(update.Message.From.ID)
			h.handleStats(ctx, bot, update.Message)
		default:
			if strings.HasPrefix(text, "/") {
				h.send(ctx, bot, update.Message, "🤷 Unknown command. Use /start to see available commands.")
			}
		}
	}
}
