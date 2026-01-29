package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncCompany(companies []models.Companies) error {

	if len(companies) == 0 {
		return nil
	}

	return r.db.Clauses(clause.OnConflict{
		// เช็คที่ central_id (ต้องมี Unique Index ใน DB)
		Columns: []clause.Column{{Name: "id"}},

		// รายการฟิลด์ที่จะอัปเดต
		DoUpdates: clause.Assignments(map[string]interface{}{
			"name":           gorm.Expr("EXCLUDED.name"),
			"branch_name":    gorm.Expr("EXCLUDED.branch_name"),
			"branch_name_en": gorm.Expr("EXCLUDED.branch_name_en"),
			"branch_no":      gorm.Expr("EXCLUDED.branch_no"),
			"address":        gorm.Expr("EXCLUDED.address"),
			"taxid":          gorm.Expr("EXCLUDED.taxid"),
			"province":       gorm.Expr("EXCLUDED.province"),
			"updated_at":     gorm.Expr("NOW()"),
		}),

		// เงื่อนไข: อัปเดตเฉพาะเมื่อข้อมูลเปลี่ยนจริง
		Where: clause.Where{
			Exprs: []clause.Expression{
				gorm.Expr(`
					companies.name           IS DISTINCT FROM EXCLUDED.name OR
					companies.branch_name    IS DISTINCT FROM EXCLUDED.branch_name OR
					companies.branch_name_en IS DISTINCT FROM EXCLUDED.branch_name_en OR
					companies.branch_no 	 IS DISTINCT FROM EXCLUDED.branch_no OR
					companies.address 	     IS DISTINCT FROM EXCLUDED.address OR
					companies.taxid          IS DISTINCT FROM EXCLUDED.taxid OR
					companies.province       IS DISTINCT FROM EXCLUDED.province
					
				`),
			},
		},
	}).CreateInBatches(&companies, 100).Error
}
