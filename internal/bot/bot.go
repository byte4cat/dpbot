package bot

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/byte4cat/nbx/v2/pkg/tlog"
	"github.com/go-co-op/gocron/v2"
	"github.com/yimincai/dpbot/internal/config"
	"github.com/yimincai/dpbot/internal/database"
	"github.com/yimincai/dpbot/internal/service"

	"github.com/yimincai/dpbot/repository"
)

type Bot struct {
	Session   *discordgo.Session
	Cfg       *config.Config
	Repo      repository.Repository
	Svc       service.Service
	Scheduler gocron.Scheduler
}

func New() *Bot {
	loggerInstance := tlog.New(&tlog.Config{
		StderrLevel: slog.LevelDebug,
		FileLevel:   slog.LevelError,
		LogFilePath: "./logs/app.log",
		TimeFormat:  time.RFC3339,
		ForceText:   true,
	})
	log.SetOutput(slog.NewLogLogger(loggerInstance.Handler(), slog.LevelInfo).Writer())
	slog.SetDefault(loggerInstance)

	// create folder if not exists
	if _, err := os.Stat("./bot_files"); os.IsNotExist(err) {
		err := os.Mkdir("./bot_files", os.ModePerm)
		if err != nil {
			slog.Error("Create bot_files folder", "err", err)
			os.Exit(1)
		}
	}

	cfg := config.New()
	db, err := database.New(cfg)
	if err != nil {
		slog.Error("Create database", "err", err)
		os.Exit(1)
	}
	repo := repository.New(db)

	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		slog.Error("Create Discord session", "err", err)
		os.Exit(1)
	}

	scheduler, err := gocron.NewScheduler()
	if err != nil {
		slog.Error("Create scheduler", "err", err)
		os.Exit(1)
	}

	s := service.NewService(cfg, repo, session, scheduler)

	return &Bot{
		Session:   session,
		Svc:       s,
		Cfg:       cfg,
		Repo:      repo,
		Scheduler: scheduler,
	}
}

func (b *Bot) Run() {
	b.Session.Identify.Intents = discordgo.MakeIntent(discordgo.IntentsGuildMembers |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsDirectMessages)

	err := b.Session.Open()
	if err != nil {
		panic("Error opening connection to Discord: " + err.Error())
	}

	slog.Info(fmt.Sprintf("Bot Login as %s, UserID: %s", b.Session.State.User.String(), b.Session.State.User.ID))
	slog.Info("Bot is now running. Press CTRL-C to exit.")

	if b.Cfg.SayHelloToMasterOnBoot {
		b.SayHelloToMaster()
	}
}

func (b *Bot) SayHelloToMaster() {
	channel, err := b.Session.UserChannelCreate(b.Cfg.OwnerDiscordUserID)
	if err != nil {
		slog.Error("Create DM channels", "err", err)
	}

	_, err = b.Session.ChannelMessageSend(channel.ID, "Hello Master! I'm here for help.")
	if err != nil {
		slog.Error("Send on boot message", "user", b.Cfg.OwnerDiscordUserID, "err", err)
	}

	slog.Info("Said hello to Master")
}

func (b *Bot) Close() {
	b.Session.Close()
}
