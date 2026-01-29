package repository

// import (
// 	"context"
// 	"fmt"
// 	"strings"
// 	"time"
//
//
//
//

// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"

// 	"user-service/modules/entities/models"
// 	"user-service/pkg/utils"
// )

// type userRepositoryDB struct {
// 	db *gorm.DB
// }

// func NewUserRepositoryDB(db *gorm.DB) models.UserRepository {
// 	return &userRepositoryDB{db: db}
// }

// func (r userRepositoryDB) IsUserExistByID(id string) (bool, error) {

// 	var count int64
// 	if err := r.db.Table("user_entities").Where("id = ?", id).Count(&count).Error; err != nil {
// 		return false, err
// 	}
// 	return count > 0, nil
// }

// func applyJoins(condition *gorm.DB, optional map[string]interface{}, fieldTableMapping map[string]string) *gorm.DB {
// 	joinedTables := make(map[string]bool) // Track joined tables

// 	if utils.NeedsJoin(optional, fieldTableMapping, "department_entities") && !joinedTables["department_entities"] {
// 		condition = condition.Joins("LEFT JOIN department_entities ON department_entities.campaign_id = department_id")
// 		joinedTables["department_entities"] = true
// 	}
// 	return condition
// }

// func (r userRepositoryDB) GetAll(optional map[string]interface{}, ctx context.Context, offset, size int) ([]models.UserEntity, int, error) {

// 	var users []models.Users
// 	var totalRecords64 int64

// 	fieldTableMapping := map[string]string{

// 		"username":        "user_entities.username",
// 		"email":           "user_entities.email",
// 		"roles":           "user_entities.roles",
// 		"department_name": "department_entities.name",
// 		"manager_id":      "department_entities.manager_id",
// 	}

// 	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
// 	defer cancel()

// 	condition := r.db.WithContext(ctx)
// 	condition = applyJoins(condition, optional, fieldTableMapping)

// 	hasDepartmentFilters := false
// 	DepartmentFilterConditions := ""
// 	var DepartmentFilterValues []interface{}

// 	for field, value := range optional {
// 		if column, ok := fieldTableMapping[field]; ok && value != nil {
// 			switch {
// 			case strings.HasPrefix(column, "department_entities"):
// 				// กรอง car_budgets
// 				hasDepartmentFilters = true

// 				// กรองกรณีอื่น ๆ ของ car_budgets
// 				if DepartmentFilterConditions != "" {
// 					DepartmentFilterConditions += " AND "
// 				}
// 				DepartmentFilterConditions += fmt.Sprintf("%s = ?", column)
// 				DepartmentFilterValues = append(DepartmentFilterValues, value)

// 			default:
// 				// ใช้ AddCondition สำหรับเงื่อนไขอื่น ๆ
// 				condition = utils.AddCondition(condition, value, column)
// 			}
// 		}
// 	}

// 	if err := condition.Model(&models.DepartmentEntity{}).Group("user_entities.id").Count(&totalRecords64).Error; err != nil {
// 		return nil, 0, fmt.Errorf("error counting user entities: %w", err)
// 	}

// 	query := condition.Distinct().Offset(offset).Limit(size)
// 	if hasDepartmentFilters {
// 		query = query.Preload("Car", func(db *gorm.DB) *gorm.DB {
// 			return db.Where(DepartmentFilterConditions, DepartmentFilterValues...)
// 		})
// 	} else {
// 		query = query.Preload("Car")
// 	}

// 	// คิวรีข้อมูล
// 	if err := query.Order("id ASC").Find(&users).Error; err != nil {
// 		return nil, 0, fmt.Errorf("error getting campaign: %w", err)
// 	}

// 	return users, int(totalRecords64), nil
// }

// func (r *userRepositoryDB) FindByUsername(username string) (*models.UserEntity, error) {
// 	var user models.UserEntity
// 	err := r.db.Where("username = ?", username).First(&user).Error
// 	return &user, err
// }

// func (r *userRepositoryDB) SaveUser(user *models.UserEntity) error {
// 	return r.db.Clauses(clause.OnConflict{
// 		Columns: []clause.Column{{Name: "id"}}, // เช็คที่ Keycloak ID

// 		// รายการคอลัมน์ที่จะให้ Update (ต้องตรงกับชื่อใน DB)
// 		DoUpdates: clause.Assignments(map[string]interface{}{
// 			"central_id":    gorm.Expr("EXCLUDED.central_id"),
// 			"username":      gorm.Expr("EXCLUDED.username"),
// 			"email":         gorm.Expr("EXCLUDED.email"),
// 			"name_th":       gorm.Expr("EXCLUDED.name_th"),
// 			"name_en":       gorm.Expr("EXCLUDED.name_en"),
// 			"company_id":    gorm.Expr("EXCLUDED.company_id"),
// 			"department_id": gorm.Expr("EXCLUDED.department_id"),
// 			"section_id":    gorm.Expr("EXCLUDED.section_id"),
// 			"position_id":   gorm.Expr("EXCLUDED.position_id"),
// 			"is_active":     gorm.Expr("EXCLUDED.is_active"),
// 			// "roles":         gorm.Expr("EXCLUDED.roles"), // (เปิดใช้ถ้า Sync Role ด้วย)
// 			"updated_at": gorm.Expr("NOW()"),
// 		}),

// 		// 🔥 Optimization: UPDATE เฉพาะเมื่อข้อมูล "ต่างกันจริงๆ" เท่านั้น
// 		// (ใช้ IS DISTINCT FROM เพื่อรองรับค่า NULL ได้ถูกต้อง)
// 		Where: clause.Where{
// 			Exprs: []clause.Expression{
// 				gorm.Expr(`
// 					user_entities.central_id    IS DISTINCT FROM EXCLUDED.central_id OR
// 					user_entities.username      IS DISTINCT FROM EXCLUDED.username OR
// 					user_entities.email         IS DISTINCT FROM EXCLUDED.email OR
// 					user_entities.name_th       IS DISTINCT FROM EXCLUDED.name_th OR
// 					user_entities.name_en       IS DISTINCT FROM EXCLUDED.name_en OR
// 					user_entities.company_id    IS DISTINCT FROM EXCLUDED.company_id OR
// 					user_entities.department_id IS DISTINCT FROM EXCLUDED.department_id OR
// 					user_entities.section_id    IS DISTINCT FROM EXCLUDED.section_id OR
// 					user_entities.position_id   IS DISTINCT FROM EXCLUDED.position_id OR
// 					user_entities.is_active     IS DISTINCT FROM EXCLUDED.is_active
// 				`),
// 			},
// 		},
// 	}).Create(user).Error
// }
