package commands

import (
	"log/slog"

	"github.com/yimincai/dpbot/internal/bot"
	"github.com/yimincai/dpbot/internal/errs"
	"github.com/yimincai/dpbot/internal/service"
)

type CommandHealth struct {
	Svc service.Service
}

func (c *CommandHealth) Invokes() []string {
	return []string{"Health", "health"}
}

func (c *CommandHealth) Description() string {
	return "Checking server is healthy"
}

func (c *CommandHealth) Exec(ctx *bot.Context) (err error) {
	_, err = ctx.Session.ChannelMessageSend(
		ctx.Message.ChannelID,
		"Everything is working fine.",
	)
	if err != nil {
		return errs.ErrSendingMessage
	}

	slog.Info(
		"Command Executed",
		"command", c.Invokes(),
		"user_id", ctx.Message.Author.ID,
	)
	return
}
