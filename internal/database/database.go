package database

import (
	"log"
	"log/slog"
	"os"

	"github.com/yimincai/dpbot/internal/config"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gLog "gorm.io/gorm/logger"
)

func New(env *config.Config) (*gorm.DB, error) {
	l := gLog.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		gLog.Config{
			Colorful:                  true,
			IgnoreRecordNotFoundError: true,
			LogLevel:                  gLog.Info,
		},
	)

	// create folder if not exists
	if _, err := os.Stat("./bot_files"); os.IsNotExist(err) {
		err := os.Mkdir("./bot_files", os.ModePerm)
		if err != nil {
			slog.Error("Create bot_files folder", "err", err)
		}
	}

	db, err := gorm.Open(sqlite.Open("./bot_files/bot.db"), &gorm.Config{
		Logger: l,
	})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate()
	if err != nil {
		return nil, err
	}

	slog.Info("Database connected")

	return db, nil
}
