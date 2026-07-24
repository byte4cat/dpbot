package events

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/yimincai/dpbot/internal/service"
	"github.com/yimincai/dpbot/pkg/utils"
)

type MessageHandler struct {
	Svc service.Service
}

func NewMessageHandler(svc service.Service) *MessageHandler {
	return &MessageHandler{
		Svc: svc,
	}
}

func (h *MessageHandler) Handler(s *discordgo.Session, e *discordgo.MessageCreate) {
	content := e.Content
	if utils.HasFullWidth(content) {
		content = utils.ToHalfWidth(content)
	}

	if strings.HasPrefix(content, h.Svc.Cfg.Prefix) {
		return
	}

	if e.Author.ID == s.State.User.ID || e.Author.Bot || e.GuildID != "" {
		return
	}

	channel, err := s.UserChannelCreate(e.Author.ID)
	if err != nil {
		slog.Error("Create DM channels", "err", err)
	}

	response := fmt.Sprintf("Hello! I'm a bot.\n I'm not able to respond to messages right now.\n If you need help, please using `%shelp` command or contact the server administrator.", h.Svc.Cfg.Prefix)

	_, err = s.ChannelMessageSend(channel.ID, response)
	if err != nil {
		slog.Error("Error sending message", "user", e.Author.ID, "err", err)
	}
}
