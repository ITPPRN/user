package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncDepartment(dept []models.Departments) error {
	if len(dept) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "central_id"}},

		DoUpdates: clause.Assignments(map[string]interface{}{
			"department_name": gorm.Expr("EXCLUDED.department_name"),
			"department_code": gorm.Expr("EXCLUDED.department_code"),
			"updated_at":      gorm.Expr("NOW()"),
		}),

		Where: clause.Where{
			Exprs: []clause.Expression{
				gorm.Expr(`
					department_entities.department_name IS DISTINCT FROM EXCLUDED.department_name OR
					department_entities.department_code IS DISTINCT FROM EXCLUDED.department_code
				`),
			},
		},
	}).CreateInBatches(&dept, 100).Error
}
