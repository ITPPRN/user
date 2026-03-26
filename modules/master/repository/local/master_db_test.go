package repository

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"user-service/modules/entities/models"
)

func TestSyncCompany_Success(t *testing.T) {
	dbMock, mock, _ := sqlmock.New()
	dialector := postgres.New(postgres.Config{Conn: dbMock})
	db, _ := gorm.Open(dialector, &gorm.Config{})

	repo := &masterRepositoryDB{db: db}

	companies := []models.Companies{
		{ID: 1, Name: "Company A", Taxid: "1234567890123"},
	}

	mock.ExpectBegin()

	// 1. ดักจับ INSERT ... RETURNING *
	// ต้องใส่ WillReturnRows ไว้ที่นี่เพื่อให้ Scan() มีข้อมูลไปใส่ใน Slice
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "companies"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "taxid"}).
			AddRow(1, "Company A", "1234567890123"))

	mock.ExpectCommit()

	// 2. ⚠️ สำคัญ: ดักจับ SELECT ที่ GORM ส่งออกมาจากคำสั่ง .Scan()
	// GORM มักจะส่งคำสั่งนี้หลังจาก Commit เสร็จสิ้นในบางกรณี
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "companies"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "taxid"}).
			AddRow(1, "Company A", "1234567890123"))

	result, err := repo.SyncCompany(companies)

	assert.NoError(t, err)
	assert.Len(t, result, 1) // จะไม่ Panic แล้วเพราะเราส่ง Rows กลับไปให้ Scan
	assert.Equal(t, "Company A", result[0].Name)
}

func TestSyncCompany_EmptyData(t *testing.T) {
	dbMock, _, _ := sqlmock.New()
	dialector := postgres.New(postgres.Config{Conn: dbMock})
	db, _ := gorm.Open(dialector, &gorm.Config{})
	repo := &masterRepositoryDB{db: db}

	// ทดสอบกรณีส่งข้อมูลว่าง
	result, err := repo.SyncCompany([]models.Companies{})

	assert.Error(t, err)
	assert.Equal(t, "no data companies", err.Error())
	assert.Nil(t, result)
}

func TestSyncDepartment_Success(t *testing.T) {
	dbMock, mock, _ := sqlmock.New()
	dialector := postgres.New(postgres.Config{Conn: dbMock})
	db, _ := gorm.Open(dialector, &gorm.Config{})

	repo := &masterRepositoryDB{db: db}

	departments := []models.Departments{
		{ID: 1, Name: "department a", Code: "123456"},
	}
	mock.ExpectBegin()

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "departments"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}).
			AddRow(1, "department a", "123456", false))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}).
			AddRow(1, "department a", "123456", false))

	result, err := repo.SyncDepartment(departments)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "department a", result[0].Name)
}

func TestSyncDepartmentEmptyData(t *testing.T) {
	dbMock, _, _ := sqlmock.New()
	dialector := postgres.New(postgres.Config{Conn: dbMock})
	db, _ := gorm.Open(dialector, &gorm.Config{})

	repo := &masterRepositoryDB{db: db}

	result, err := repo.SyncDepartment([]models.Departments{})

	assert.Error(t, err)
	assert.Equal(t, "no data Departments", err.Error())
	assert.Nil(t, result)
}
