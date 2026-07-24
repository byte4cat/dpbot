package service

import (
	"math/rand"

	"github.com/bwmarrin/discordgo"
	"github.com/go-co-op/gocron/v2"
	"github.com/yimincai/dpbot/internal/config"
	"github.com/yimincai/dpbot/repository"
)

var R *rand.Rand

type Service struct {
	Session   *discordgo.Session
	Cfg       *config.Config
	Repo      repository.Repository
	Scheduler gocron.Scheduler
}

func NewService(cfg *config.Config, repo repository.Repository, session *discordgo.Session, scheduler gocron.Scheduler) Service {
	return Service{
		Cfg:       cfg,
		Repo:      repo,
		Session:   session,
		Scheduler: scheduler,
	}
}
