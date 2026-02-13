package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetPositions(lastID uint, limit int) ([]models.CentralPosition, error) {

	var positions []models.CentralPosition

	err := r.db.Where("position_id > ?", lastID).
		Order("position_id ASC").
		Limit(limit).
		Find(&positions).Error

	return positions, err
}
