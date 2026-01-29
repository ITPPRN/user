package repository

import (
	"gorm.io/gorm"

	"user-service/modules/entities/models"
)

type sourceMasterRepositoryDB struct {
	db *gorm.DB
}

func NewSourceMasterRepositoryDB(db *gorm.DB) models.SourceMasterRepository {
	return &sourceMasterRepositoryDB{db: db}
}
