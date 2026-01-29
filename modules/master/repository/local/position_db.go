package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncPosition(pos []models.Positions) error {
	if len(pos) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "central_id"}},

		DoUpdates: clause.Assignments(map[string]interface{}{
			"position_name": gorm.Expr("EXCLUDED.position_name"),
			"position_code": gorm.Expr("EXCLUDED.position_code"),
			"updated_at":    gorm.Expr("NOW()"),
		}),

		Where: clause.Where{
			Exprs: []clause.Expression{
				gorm.Expr(`
					position_entities.position_name IS DISTINCT FROM EXCLUDED.position_name OR
					position_entities.position_code IS DISTINCT FROM EXCLUDED.position_code
				`),
			},
		},
	}).CreateInBatches(&pos, 100).Error
}
