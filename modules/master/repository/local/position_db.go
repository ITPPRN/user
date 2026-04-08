package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncPosition(pos []models.Positions) ([]models.Positions, error) {
	if len(pos) == 0 {
		return nil, errors.New("no data positions")
	}

	var allChangedRows []models.Positions
	batchSize := 100

	for i := 0; i < len(pos); i += batchSize {
		end := i + batchSize
		if end > len(pos) {
			end = len(pos)
		}

		currentBatch := pos[i:end]
		var changedInBatch []models.Positions

		err := r.db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"name":    gorm.Expr("EXCLUDED.name"),
				"code":    gorm.Expr("EXCLUDED.code"),
				"deleted": gorm.Expr("EXCLUDED.deleted"),
			}),
			Where: clause.Where{
				Exprs: []clause.Expression{
					gorm.Expr(`
					positions.name IS DISTINCT FROM EXCLUDED.name OR
	 				positions.code IS DISTINCT FROM EXCLUDED.code OR
	 				positions.deleted IS DISTINCT FROM EXCLUDED.deleted
	 			`),
				},
			},
		}).
			Clauses(clause.Returning{}).
			Create(&currentBatch).
			Scan(&changedInBatch).
			Error
		if err != nil {
			return nil, err
		}

		allChangedRows = append(allChangedRows, changedInBatch...)
	}
	return allChangedRows, nil
	// return r.db.Clauses(clause.OnConflict{
	// 	Columns: []clause.Column{{Name: "central_id"}},

	// 	DoUpdates: clause.Assignments(map[string]interface{}{
	// 		"position_name": gorm.Expr("EXCLUDED.position_name"),
	// 		"position_code": gorm.Expr("EXCLUDED.position_code"),
	// 		"updated_at":    gorm.Expr("NOW()"),
	// 	}),

	// 	Where: clause.Where{
	// 		Exprs: []clause.Expression{
	// 			gorm.Expr(`
	// 				position_entities.position_name IS DISTINCT FROM EXCLUDED.position_name OR
	// 				position_entities.position_code IS DISTINCT FROM EXCLUDED.position_code
	// 			`),
	// 		},
	// 	},
	// }).CreateInBatches(&pos, 100).Error
}

func (r *masterRepositoryDB) GetPositions(lastID uint, limit int) ([]models.Positions, error) {
	var positions []models.Positions

	err := r.db.
		Where("id > ?", lastID).
		Order("id asc").
		Limit(limit).
		Find(&positions).Error

	if err != nil {
		return nil, err
	}
	return positions, nil
}
