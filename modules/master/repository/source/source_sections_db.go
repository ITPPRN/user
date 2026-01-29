package repository

import "user-service/modules/entities/models"

func (r sourceMasterRepositoryDB) GetSections(lasID uint, limit int) ([]models.CentralSection, error) {
	var sections []models.CentralSection

	err := r.db.Where("id > ?", lasID).
		Order("id ASC").
		Limit(limit).
		Find(&sections).Error

	return sections, err
}
