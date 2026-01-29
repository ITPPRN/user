package postgres

import (
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"user-service/logs"
)

// func NewPostgresConnection(cfg *configs.Config) (*gorm.DB, error) {
// 	dsn, err := utils.UrlBuilder("postgres", cfg)
// 	if err != nil {
// 		return nil, err
// 	}

// 	db, err := gorm.Open(postgres.New(postgres.Config{
// 		DSN:                  dsn,
// 		PreferSimpleProtocol: true,
// 	}), &gorm.Config{
// 		Logger: logger.Default.LogMode(logger.Error),
// 		// Logger: logger.Default.LogMode(logger.Info), // เปิด Info เพื่อดู SQL ที่เกิดขึ้นจริง
// 		DisableForeignKeyConstraintWhenMigrating: true,
// 	})

// 	if err != nil {
// 		logs.Error("Failed to connect to database: ", zap.Error(err))
// 		return nil, err
// 	}

// 	// 1. สร้าง Extension
// 	db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";")

// 	// 2. สั่ง AutoMigrate ทั้งหมด (ตอนนี้จะผ่านฉลุยเพราะมันจะสร้างแค่ตาราง ไม่เช็ค FK)
// 	err = db.AutoMigrate(
// 		&models.Companies{},
// 		&models.Departments{},
// 		&models.Sections{},
// 		&models.Positions{},
// 		&models.Users{},
// 	)

// 	if err != nil {
// 		logs.Error("Critical: AutoMigrate failed: ", zap.Error(err))
// 		return nil, err
// 	}

// 	logs.Info("Database connected and migrated successfully with Base Practice 🐘")
// 	return db, nil
// }

func NewPostgresConnection(dsn string, migrateDst []interface{}) (*gorm.DB, error) {

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
		// Logger: logger.Default.LogMode(logger.Info), // เปิด Info เพื่อดู SQL ที่เกิดขึ้นจริง
		DisableForeignKeyConstraintWhenMigrating: true,
	})

	if err != nil {
		logs.Fatal("Failed to connect to database: ", zap.Error(err))
		return nil, err
	}
	if len(migrateDst) > 0 {
		logs.Info("⚙️ Auto Migrating Tables...")

		db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";")

		err = db.AutoMigrate(migrateDst...)
		if err != nil {
			logs.Fatal("Critical: AutoMigrate failed: ", zap.Error(err))
			return nil, err
		}
	} else {
		logs.Info("🔒 Connection is Read-Only (No Migration)")
	}
	logs.Info("Database connected successfully 🐘")
	return db, nil
}
