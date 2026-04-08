package repository

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"user-service/modules/entities/models"
)

// ===== Helper =====

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	dbMock, mock, err := sqlmock.New()
	assert.NoError(t, err)
	dialector := postgres.New(postgres.Config{Conn: dbMock})
	db, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)
	return db, mock
}

// ===== SyncCompany =====

func TestSyncCompany_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	companies := []models.Companies{
		{ID: 1, Name: "Company A", Taxid: "1234567890123"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "companies"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "taxid"}).
			AddRow(1, "Company A", "1234567890123"))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "companies"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "taxid"}).
			AddRow(1, "Company A", "1234567890123"))

	result, err := repo.SyncCompany(companies)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Company A", result[0].Name)
}

func TestSyncCompany_EmptyData(t *testing.T) {
	db, _ := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	result, err := repo.SyncCompany([]models.Companies{})

	assert.Error(t, err)
	assert.Equal(t, "no data companies", err.Error())
	assert.Nil(t, result)
}

func TestSyncCompany_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	companies := []models.Companies{
		{ID: 1, Name: "Company A", Taxid: "1234567890123"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "companies"`)).
		WillReturnError(fmt.Errorf("db connection error"))
	mock.ExpectRollback()

	result, err := repo.SyncCompany(companies)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== SyncDepartment =====

func TestSyncDepartment_Success(t *testing.T) {
	db, mock := setupTestDB(t)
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

func TestSyncDepartment_EmptyData(t *testing.T) {
	db, _ := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	result, err := repo.SyncDepartment([]models.Departments{})

	assert.Error(t, err)
	assert.Equal(t, "no data Departments", err.Error())
	assert.Nil(t, result)
}

func TestSyncDepartment_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	departments := []models.Departments{
		{ID: 1, Name: "department a", Code: "123456"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "departments"`)).
		WillReturnError(fmt.Errorf("db connection error"))
	mock.ExpectRollback()

	result, err := repo.SyncDepartment(departments)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== SyncSection =====

func TestSyncSection_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	sections := []models.Sections{
		{ID: 1, Name: "section a"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "sections"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "deleted"}).
			AddRow(1, "section a", false))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "sections"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "deleted"}).
			AddRow(1, "section a", false))

	result, err := repo.SyncSection(sections)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "section a", result[0].Name)
}

func TestSyncSection_EmptyData(t *testing.T) {
	db, _ := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	result, err := repo.SyncSection([]models.Sections{})

	assert.Error(t, err)
	assert.Equal(t, "no data section", err.Error())
	assert.Nil(t, result)
}

func TestSyncSection_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	sections := []models.Sections{
		{ID: 1, Name: "section a"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "sections"`)).
		WillReturnError(fmt.Errorf("db connection error"))
	mock.ExpectRollback()

	result, err := repo.SyncSection(sections)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== SyncPosition =====

func TestSyncPosition_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	positions := []models.Positions{
		{ID: 1, Name: "position a", Code: "POS001"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "positions"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}).
			AddRow(1, "position a", "POS001", false))
	mock.ExpectCommit()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "positions"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}).
			AddRow(1, "position a", "POS001", false))

	result, err := repo.SyncPosition(positions)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "position a", result[0].Name)
}

func TestSyncPosition_EmptyData(t *testing.T) {
	db, _ := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	result, err := repo.SyncPosition([]models.Positions{})

	assert.Error(t, err)
	assert.Equal(t, "no data positions", err.Error())
	assert.Nil(t, result)
}

func TestSyncPosition_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	positions := []models.Positions{
		{ID: 1, Name: "position a", Code: "POS001"},
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "positions"`)).
		WillReturnError(fmt.Errorf("db connection error"))
	mock.ExpectRollback()

	result, err := repo.SyncPosition(positions)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== GetCompanies =====

func TestGetCompanies_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "companies" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "taxid"}).
			AddRow(1, "Company A", "1111111111111").
			AddRow(2, "Company B", "2222222222222"))

	result, err := repo.GetCompanies(0, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Company A", result[0].Name)
	assert.Equal(t, "Company B", result[1].Name)
}

func TestGetCompanies_EmptyResult(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "companies" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(999, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "taxid"}))

	result, err := repo.GetCompanies(999, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 0)
}

func TestGetCompanies_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "companies" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnError(fmt.Errorf("db connection error"))

	result, err := repo.GetCompanies(0, 10)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== GetDepartments =====

func TestGetDepartments_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}).
			AddRow(1, "dept a", "D001", false).
			AddRow(2, "dept b", "D002", false))

	result, err := repo.GetDepartments(0, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "dept a", result[0].Name)
	assert.Equal(t, "dept b", result[1].Name)
}

func TestGetDepartments_EmptyResult(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(999, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}))

	result, err := repo.GetDepartments(999, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 0)
}

func TestGetDepartments_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnError(fmt.Errorf("db connection error"))

	result, err := repo.GetDepartments(0, 10)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== GetSections =====

func TestGetSections_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "sections" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "deleted"}).
			AddRow(1, "section a", false).
			AddRow(2, "section b", false))

	result, err := repo.GetSections(0, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "section a", result[0].Name)
	assert.Equal(t, "section b", result[1].Name)
}

func TestGetSections_EmptyResult(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "sections" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(999, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "deleted"}))

	result, err := repo.GetSections(999, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 0)
}

func TestGetSections_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "sections" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnError(fmt.Errorf("db connection error"))

	result, err := repo.GetSections(0, 10)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}

// ===== GetPositions =====

func TestGetPositions_Success(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "positions" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}).
			AddRow(1, "position a", "P001", false).
			AddRow(2, "position b", "P002", false))

	result, err := repo.GetPositions(0, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "position a", result[0].Name)
	assert.Equal(t, "position b", result[1].Name)
}

func TestGetPositions_EmptyResult(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "positions" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(999, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "code", "deleted"}))

	result, err := repo.GetPositions(999, 10)

	assert.NoError(t, err)
	assert.Len(t, result, 0)
}

func TestGetPositions_DBError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := &masterRepositoryDB{db: db}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "positions" WHERE id > $1 ORDER BY id asc LIMIT $2`)).
		WithArgs(0, 10).
		WillReturnError(fmt.Errorf("db connection error"))

	result, err := repo.GetPositions(0, 10)

	assert.Error(t, err)
	assert.Equal(t, "db connection error", err.Error())
	assert.Nil(t, result)
}
