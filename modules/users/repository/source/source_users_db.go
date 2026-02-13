package repository

import (
	"gorm.io/gorm"

	"user-service/modules/entities/models"
)

type sourceUsersRepositoryDB struct {
	db *gorm.DB
}

func NewSourceUsersRepositoryDB(db *gorm.DB) models.SourceUserRepository {
	return &sourceUsersRepositoryDB{db: db}
}

func (r *sourceUsersRepositoryDB) GetUsers(lastID uint, limit int) ([]models.CentralUser, error) {

	var users []models.CentralUser

	err := r.db.Where("user_id > ?", lastID).
		Order("user_id ASC").
		Limit(limit).
		Find(&users).Error

	return users, err
}

func (r *sourceUsersRepositoryDB) FindByUsername(username string) (*models.CentralUser, error) {
	var user models.CentralUser
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}
