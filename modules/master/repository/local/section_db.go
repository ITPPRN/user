package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncSection(sec []models.Sections) error {
	if len(sec) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "central_id"}},

		DoUpdates: clause.Assignments(map[string]interface{}{
			"section_name": gorm.Expr("EXCLUDED.section_name"),
			"updated_at":   gorm.Expr("NOW()"),
		}),

		Where: clause.Where{
			Exprs: []clause.Expression{
				gorm.Expr(`
					section_entities.section_name IS DISTINCT FROM EXCLUDED.section_name
				`),
			},
		},
	}).CreateInBatches(&sec, 100).Error
}
