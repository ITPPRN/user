package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetDepartments(lastID uint, limit int) ([]models.CentralDepartment, error) {
    var departments []models.CentralDepartment

    err := r.db.Select("department_id", "department_code", "department_name","deleted"). // ระบุเฉพาะที่ใช้
        Where("department_id > ? AND deleted = ?", lastID, false).
        Order("department_id ASC").
        Limit(limit).
        Find(&departments).Error

    return departments, err
}