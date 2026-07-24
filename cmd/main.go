package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/yimincai/dpbot/internal/bot"
	"github.com/yimincai/dpbot/internal/commands"
	"github.com/yimincai/dpbot/internal/events"
)

var (
	goVersion = runtime.Version()
	oSArch    = fmt.Sprintf("%v/%v", runtime.GOOS, runtime.GOARCH)
)

func main() {
	slog.Info("System Info", "go_version", goVersion, "arch", oSArch)
	server := bot.New()

	// Register events
	registerEvents(server)

	// Register commands
	registerCommands(server)

	server.Run()
	defer func() {
		server.Close()
		slog.Info("Bot closed")
	}()

	// this is none blocking
	server.Scheduler.Start()

	// ============================== Graceful shutdown ==============================
	// Wait for interrupt signal to gracefully shut down the server with a timeout.
	quit := make(chan os.Signal, 1)
	// kill (no param) default sends syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall. SIGKILL but can"t be catching, so don't need to add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// ========================= Server block and serve here =========================
	q := <-quit
	// ============================== Graceful shutdown ==============================

	slog.Info("Got signal", "signal", q.String())
	slog.Info("Shutdown server ...")
}

func registerEvents(s *bot.Bot) {
	s.Session.AddHandler(events.NewMessageHandler(s.Svc).Handler)
}

func registerCommands(b *bot.Bot) {
	// Register commands here
	cmdHandler := bot.NewCommandHandler(b.Cfg.Prefix)
	cmdHandler.OnError = func(ctx *bot.Context, err error) {
		slog.Error("Error executing command", "err", err)
		_, err = ctx.Session.ChannelMessageSend(ctx.Message.ChannelID, "⚠️  An error occurred while executing the command. \n❌ error: "+err.Error())
		if err != nil {
			slog.Error("Error sending message", "channelID", ctx.Message.ChannelID, "err", err)
		}
	}

	cmdHandler.RegisterCommand(&commands.CommandHelp{Cfg: b.Cfg})
	cmdHandler.RegisterCommand(&commands.CommandHealth{Svc: b.Svc})

	b.Session.AddHandler(cmdHandler.HandleMessage)
}
