package repository

import "user-service/modules/entities/models"

func (r *sourceMasterRepositoryDB) GetPositions(lastID uint, limit int) ([]models.CentralPosition, error) {
    var positions []models.CentralPosition

    // ใช้ Select เพื่อระบุเฉพาะ Column ที่ต้องการ
    // และ Where เพื่อกรองเฉพาะตัวที่ยังไม่ถูกลบ (Deleted = false)
    err := r.db.Select("position_id", "position_name", "position_code","deleted").
        Where("position_id > ? AND deleted = ?", lastID, false).
        Order("position_id ASC").
        Limit(limit).
        Find(&positions).Error

    return positions, err
}