package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"user-service/modules/entities/models"
)

func (r *masterRepositoryDB) SyncDepartment(dept []models.Departments) ([]models.Departments, error) {
	if len(dept) == 0 {
		return nil, errors.New("no data Departments")
	}

	var allChangedRows []models.Departments
	batchSize := 100

	for i := 0; i < len(dept); i += batchSize {
		end := i + batchSize
		if end > len(dept) {
			end = len(dept)
		}

		currentBatch := dept[i:end]
		var changedInBatch []models.Departments

		err := r.db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"name": gorm.Expr("EXCLUDED.name"),
				"code": gorm.Expr("EXCLUDED.code"),
				"deleted": gorm.Expr("EXCLUDED.deleted"),
			}),
			Where: clause.Where{
				Exprs: []clause.Expression{
					gorm.Expr(`
					departments.name IS DISTINCT FROM EXCLUDED.name OR
					departments.code IS DISTINCT FROM EXCLUDED.code OR
					departments.deleted IS DISTINCT FROM EXCLUDED.deleted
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
	// 		"department_name": gorm.Expr("EXCLUDED.department_name"),
	// 		"department_code": gorm.Expr("EXCLUDED.department_code"),
	// 		"updated_at":      gorm.Expr("NOW()"),
	// 	}),

	// 	Where: clause.Where{
	// 		Exprs: []clause.Expression{
	// 			gorm.Expr(`
	// 				department_entities.department_name IS DISTINCT FROM EXCLUDED.department_name OR
	// 				department_entities.department_code IS DISTINCT FROM EXCLUDED.department_code
	// 			`),
	// 		},
	// 	},
	// }).CreateInBatches(&dept, 100).Error
}

func (r *masterRepositoryDB) GetDepartments(lastID uint,limit int)([]models.Departments,error){
	
	var departments []models.Departments

	err := r.db.
		Where("id > ?", lastID).
		Order("id asc").
		Limit(limit).
		Find(&departments).Error

	if err != nil {
		return nil, err
	}
	return departments, nil
}