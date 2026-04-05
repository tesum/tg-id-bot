package bot

import (
	"context"
	"log/slog"

	"github.com/mymmrac/telego"
	"github.com/tesum/tg-id-bot/internal/config"
	"github.com/tesum/tg-id-bot/internal/handler"
)

type Bot struct {
	api     *telego.Bot
	handler *handler.Handler
}

func New(cfg *config.Config) (*Bot, error) {
	api, err := telego.NewBot(cfg.BotToken)
	if err != nil {
		return nil, err
	}
	return &Bot{
		api:     api,
		handler: handler.New(cfg.AdminID),
	}, nil
}

func (b *Bot) Run(ctx context.Context) {
	updates, err := b.api.UpdatesViaLongPolling(ctx, nil)
	if err != nil {
		slog.Error("start long polling", "error", err)
		return
	}

	slog.Info("bot started, listening for updates")
	b.handler.Register(ctx, b.api, updates)
	slog.Info("bot stopped")
}
