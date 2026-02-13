package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetCompanies(lastID uint, limit int) ([]models.CentralCompany, error) {
	
	var companies []models.CentralCompany

	err := r.db.Where("company_id > ?", lastID).
		Order("company_id ASC").
		Limit(limit).
		Find(&companies).Error

	return companies, err
}
