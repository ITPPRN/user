package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetSections(lasID uint, limit int) ([]models.CentralSection, error) {
	var sections []models.CentralSection

	err := r.db.Where("section_id > ?", lasID).
		Order("section_id ASC").
		Limit(limit).
		Find(&sections).Error

	return sections, err
}
