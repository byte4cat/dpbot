package commands

import (
	"log/slog"
	"strings"

	"github.com/yimincai/dpbot/internal/bot"
	"github.com/yimincai/dpbot/internal/config"
	"github.com/yimincai/dpbot/internal/errs"
)

type CommandHelp struct {
	Cfg *config.Config
}

func (c *CommandHelp) Invokes() []string {
	return []string{"Help", "h", "help"}
}

func (c *CommandHelp) Description() string {
	return "Show help message"
}

func (c *CommandHelp) Exec(ctx *bot.Context) (err error) {
	var response strings.Builder
	response.WriteString("```")
	for _, command := range ctx.Commands {
		response.WriteString("Command: ")
		response.WriteString(c.Cfg.Prefix)
		response.WriteString(command.Invokes()[0])
		response.WriteString(": ")
		response.WriteString(command.Description())
		response.WriteString("\n")
	}
	response.WriteString("```")

	_, err = ctx.Session.ChannelMessageSend(ctx.Message.ChannelID, response.String())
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
