package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncSection(sec []models.Sections) ([]models.Sections, error) {
	if len(sec) == 0 {
		return nil, errors.New("no data section")
	}

	var allChangedRows []models.Sections
	batchSize := 100

	for i := 0; i < len(sec); i += batchSize {
		end := i + batchSize
		if end > len(sec) {
			end = len(sec)
		}

		currentBatch := sec[i:end]
		var changedInBatch []models.Sections

		err := r.db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"name":    gorm.Expr("EXCLUDED.name"),
				"deleted": gorm.Expr("EXCLUDED.deleted"),
			}),
			Where: clause.Where{
				Exprs: []clause.Expression{
					gorm.Expr(`
					sections.name IS DISTINCT FROM EXCLUDED.name OR
					sections.deleted IS DISTINCT FROM EXCLUDED.deleted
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
	// 		"section_name": gorm.Expr("EXCLUDED.section_name"),
	// 		"updated_at":   gorm.Expr("NOW()"),
	// 	}),

	// 	Where: clause.Where{
	// 		Exprs: []clause.Expression{
	// 			gorm.Expr(`
	// 				section_entities.section_name IS DISTINCT FROM EXCLUDED.section_name
	// 			`),
	// 		},
	// 	},
	// }).CreateInBatches(&sec, 100).Error
}

func (r *masterRepositoryDB) GetSections(lastID uint, limit int) ([]models.Sections, error) {

	var sections []models.Sections

	err := r.db.
		Where("id > ?", lastID).
		Order("id asc").
		Limit(limit).
		Find(&sections).Error

	if err != nil {
		return nil, err
	}
	return sections, nil
}
