package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetSections(lastID uint, limit int) ([]models.CentralSection, error) {
    var sections []models.CentralSection

    // 1. ระบุเฉพาะ Column ที่จำเป็น (section_id, section_name)
    // 2. กรองเอาเฉพาะข้อมูลที่ยังไม่ถูกลบ (deleted = false)
    err := r.db.Select("section_id", "section_name","deleted").
        Where("section_id > ? AND deleted = ?", lastID, false).
        Order("section_id ASC").
        Limit(limit).
        Find(&sections).Error

    return sections, err
}