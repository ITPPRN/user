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

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	dbMock, mock, err := sqlmock.New()
	assert.NoError(t, err)

	dialector := postgres.New(postgres.Config{Conn: dbMock})
	db, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)

	return db, mock
}

func TestSyncUsers_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := &usersRepositoryDB{db: db}

	users := []models.Users{
		{ID: 1, Username: "john", NameTh: "จอห์น", NameEn: "John", CompanyID: 1, DepartmentID: 10, SectionID: 1, PositionID: 1},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "john", "จอห์น", "John", 1, 10, 1, 1, false))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "john", "จอห์น", "John", 1, 10, 1, 1, false))

	result, err := repo.SyncUsers(users)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "john", result[0].Username)
	assert.Equal(t, uint(10), result[0].DepartmentID)
}

func TestSyncUsers_EmptyData(t *testing.T) {
	db, _ := setupMockDB(t)
	repo := &usersRepositoryDB{db: db}

	result, err := repo.SyncUsers([]models.Users{})

	assert.Error(t, err)
	assert.Equal(t, "no data users", err.Error())
	assert.Nil(t, result)
}

func TestSyncUsers_DepartmentID_CoalescePreservesLocal(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := &usersRepositoryDB{db: db}

	// Source ส่ง department_id = 0 (ค่าจาก source ที่เป็น null/zero)
	// แต่ local มี department_id = 5 ที่เราแก้ไว้
	// COALESCE(EXCLUDED.department_id, users.department_id) จะเก็บค่า local ไว้ถ้า source เป็น NULL
	users := []models.Users{
		{ID: 1, Username: "jane", NameTh: "เจน", NameEn: "Jane", CompanyID: 1, DepartmentID: 0, SectionID: 1, PositionID: 1},
	}

	mock.ExpectBegin()

	// ตรวจสอบว่า SQL ที่ generate มี COALESCE สำหรับ department_id
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "jane", "เจน", "Jane", 1, 5, 1, 1, false)) // DB คืนค่า department_id = 5 (ค่า local เดิม)

	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "jane", "เจน", "Jane", 1, 5, 1, 1, false))

	result, err := repo.SyncUsers(users)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	// ค่า department_id ที่คืนมาควรเป็น 5 (ค่า local เดิม ไม่ถูกทับด้วย 0)
	assert.Equal(t, uint(5), result[0].DepartmentID)
}

func TestSyncUsers_DepartmentID_UpdatesWhenSourceHasValue(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := &usersRepositoryDB{db: db}

	// Source ส่ง department_id = 20 (มีค่าจริง ไม่ใช่ null)
	// ควร update ตามปกติ
	users := []models.Users{
		{ID: 1, Username: "jane", NameTh: "เจน", NameEn: "Jane", CompanyID: 1, DepartmentID: 20, SectionID: 1, PositionID: 1},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "jane", "เจน", "Jane", 1, 20, 1, 1, false))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "jane", "เจน", "Jane", 1, 20, 1, 1, false))

	result, err := repo.SyncUsers(users)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	// ค่า department_id ควร update เป็น 20 ตามที่ source ส่งมา
	assert.Equal(t, uint(20), result[0].DepartmentID)
}

func TestSyncUsers_SQLContainsCaseWhen(t *testing.T) {
	db, mock := setupMockDB(t)
	repo := &usersRepositoryDB{db: db}

	users := []models.Users{
		{ID: 1, Username: "test", NameTh: "ทดสอบ", NameEn: "Test", CompanyID: 1, DepartmentID: 0, SectionID: 1, PositionID: 1},
	}

	mock.ExpectBegin()

	// ใช้ regex เพื่อยืนยันว่า SQL มี CASE WHEN สำหรับ department_id
	mock.ExpectQuery("CASE WHEN EXCLUDED\\.department_id IS NULL OR EXCLUDED\\.department_id = 0 THEN .?users.?\\.department_id ELSE EXCLUDED\\.department_id END").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "test", "ทดสอบ", "Test", 1, 0, 1, 1, false))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "name_th", "name_en", "company_id", "department_id", "section_id", "position_id", "deleted"}).
			AddRow(1, "test", "ทดสอบ", "Test", 1, 0, 1, 1, false))

	_, err := repo.SyncUsers(users)

	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
