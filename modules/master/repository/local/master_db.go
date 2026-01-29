package repository

import (
	"gorm.io/gorm"

	"user-service/modules/entities/models"
)

type masterRepositoryDB struct {
	db *gorm.DB
}

func NewMasterRepositoryDB(db *gorm.DB) models.MasterRepository {
	return &masterRepositoryDB{db: db}
}
