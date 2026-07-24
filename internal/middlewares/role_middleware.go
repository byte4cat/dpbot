package middlewares

import (
	"github.com/yimincai/dpbot/internal/bot"
	"github.com/yimincai/dpbot/repository"
)

type RequiredAdminPermission struct {
	Repo repository.Repository
}

// NOTE: Currently not using it, it's copy from prev porject
func (a *RequiredAdminPermission) Exec(ctx *bot.Context, cmd bot.Command) (next bool, err error) {
	return true, nil
}

func NewRequiredAdminPermission(repo repository.Repository) *RequiredAdminPermission {
	return &RequiredAdminPermission{
		Repo: repo,
	}
}
