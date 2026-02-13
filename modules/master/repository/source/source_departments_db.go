package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetDepartments(lastID uint, limit int) ([]models.CentralDepartment, error) {
	var departments []models.CentralDepartment

	err := r.db.Where("department_id > ?", lastID).
		Order("department_id ASC").
		Limit(limit).
		Find(&departments).Error

	return departments, err
}
