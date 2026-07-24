package repository

import (
	"gorm.io/gorm"
)

type Repository interface{}

type Repo struct {
	Db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &Repo{Db: db}
}
