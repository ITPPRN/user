package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

type usersRepositoryDB struct {
	db *gorm.DB
}

func NewUsersRepositoryDB(db *gorm.DB) models.UserRepository {
	return &usersRepositoryDB{db: db}
}

func (r *usersRepositoryDB) SyncUsers(users []models.Users) ([]models.Users, error) {
	if len(users) == 0 {
		return nil, errors.New("no data users")
	}

	var allChangedRows []models.Users
	batchSize := 100

	for i := 0; i < len(users); i += batchSize {
		end := i + batchSize
		if end > len(users) {
			end = len(users)
		}

		currentBatch := users[i:end]
		var changedInBatch []models.Users

		err := r.db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"username":      gorm.Expr("EXCLUDED.username"),
				"name_th":       gorm.Expr("EXCLUDED.name_th"),
				"name_en":       gorm.Expr("EXCLUDED.name_en"),
				"company_id":    gorm.Expr("EXCLUDED.company_id"),
				"department_id": gorm.Expr("CASE WHEN EXCLUDED.department_id IS NULL OR EXCLUDED.department_id = 0 THEN users.department_id ELSE EXCLUDED.department_id END"),
				"section_id":    gorm.Expr("EXCLUDED.section_id"),
				"position_id":   gorm.Expr("EXCLUDED.position_id"),
				"deleted":       gorm.Expr("EXCLUDED.deleted"),
			}),
			Where: clause.Where{
				Exprs: []clause.Expression{
					gorm.Expr(`
					users.username          IS DISTINCT FROM EXCLUDED.username OR
					users.name_th           IS DISTINCT FROM EXCLUDED.name_th OR
					users.name_en           IS DISTINCT FROM EXCLUDED.name_en OR
					users.company_id        IS DISTINCT FROM EXCLUDED.company_id OR
					users.department_id     IS DISTINCT FROM EXCLUDED.department_id OR
					users.section_id        IS DISTINCT FROM EXCLUDED.section_id OR
					users.position_id       IS DISTINCT FROM EXCLUDED.position_id OR
					users.deleted           IS DISTINCT FROM EXCLUDED.deleted
					`),
				},
			},
		}).
			Clauses(clause.Returning{}).
			Create(&currentBatch).
			Scan(&changedInBatch).
			Error
		if err != nil {
			return nil, err
		}

		allChangedRows = append(allChangedRows, changedInBatch...)
	}
	return allChangedRows, nil
}

func (r *usersRepositoryDB) FindByUsername(username string) (*models.Users, error) {
	var user models.Users
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *usersRepositoryDB) GetUsers(lastID uint, limit int) ([]models.Users, error) {
	var users []models.Users

	err := r.db.
		Where("id > ?", lastID).
		Order("id ASC").
		Limit(limit).
		Find(&users).Error

	if err != nil {
		return nil, err
	}
	return users, nil
}
