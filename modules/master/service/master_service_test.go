package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"user-service/logs"
	"user-service/modules/entities/events"
	"user-service/modules/entities/models"
)

// --- ส่วนของ Mock Objects ---

type MockMasterRepo struct{ mock.Mock }

func (m *MockMasterRepo) SyncCompany(c []models.Companies) ([]models.Companies, error) {
	args := m.Called(c)
	return args.Get(0).([]models.Companies), args.Error(1)
}
func (m *MockMasterRepo) GetCompanies(lastID uint, limit int) ([]models.Companies, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.Companies), args.Error(1)
}
func (m *MockMasterRepo) SyncDepartment(d []models.Departments) ([]models.Departments, error) {
	args := m.Called(d)
	return args.Get(0).([]models.Departments), args.Error(1)
}

func (m *MockMasterRepo) GetDepartments(lastID uint, limit int) ([]models.Departments, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.Departments), args.Error(1)
}

func (m *MockMasterRepo) SyncSection(s []models.Sections) ([]models.Sections, error) {
	args := m.Called(s)
	return args.Get(0).([]models.Sections), args.Error(1)
}

func (m *MockMasterRepo) GetSections(lastID uint, limit int) ([]models.Sections, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.Sections), args.Error(1)
}

func (m *MockMasterRepo) SyncPosition(p []models.Positions) ([]models.Positions, error) {
	args := m.Called(p)
	return args.Get(0).([]models.Positions), args.Error(1)
}

func (m *MockMasterRepo) GetPositions(lastID uint, limit int) ([]models.Positions, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.Positions), args.Error(1)
}

type MockSourceRepo struct{ mock.Mock }

func (m *MockSourceRepo) GetCompanies(lastID uint, limit int) ([]models.CentralCompany, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.CentralCompany), args.Error(1)
}
func (m *MockSourceRepo) GetDepartments(lastID uint, limit int) ([]models.CentralDepartment, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.CentralDepartment), args.Error(1)
}

func (m *MockSourceRepo) GetSections(lastID uint, limit int) ([]models.CentralSection, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.CentralSection), args.Error(1)
}

func (m *MockSourceRepo) GetPositions(lastID uint, limit int) ([]models.CentralPosition, error) {
	args := m.Called(lastID, limit)
	return args.Get(0).([]models.CentralPosition), args.Error(1)
}

type MockProducerSrv struct{ mock.Mock }

func (m *MockProducerSrv) CompanyChange(e *events.MessageCompaniesEvent) error {
	args := m.Called(e)
	return args.Error(0)
}

func (m *MockProducerSrv) DepartmentChange(e *events.MessageDepartmentEvent) error {
	args := m.Called(e)
	return args.Error(0)
}

func (m *MockProducerSrv) SectionChange(e *events.MessageSectionEvent) error {
	args := m.Called(e)
	return args.Error(0)
}

func (m *MockProducerSrv) PositionChange(e *events.MessagePositionEvent) error {
	args := m.Called(e)
	return args.Error(0)
}

func (m *MockProducerSrv) UserChange(e *events.MessageUserEvent) error {
	args := m.Called(e)
	return args.Error(0)
}

// --- ส่วนของ Unit Test ---

func TestSaveCompaniesBatch_ShouldSendEventWhenDataChanged(t *testing.T) {
	cleanup := logs.Init(false)
	defer cleanup()
	// 1. Arrange: เตรียม Mock และ Service
	mockRepo := new(MockMasterRepo)
	mockSource := new(MockSourceRepo)
	mockProducer := new(MockProducerSrv)
	srv := NewMasterService(mockRepo, mockSource, mockProducer)

	// จำลองข้อมูลที่ส่งเข้ามา
	inputData := []models.CentralCompany{{CompanyID: 1, Name: "Company A"}}
	// จำลองว่า Repo คืนค่าว่ามี 1 แถวที่เปลี่ยนแปลงจริง
	changedRows := []models.Companies{{ID: 1, Name: "Company A"}}

	// ตั้งค่าความคาดหวัง (Expectations)
	mockRepo.On("SyncCompany", mock.Anything).Return(changedRows, nil)
	mockProducer.On("CompanyChange", mock.Anything).Return(nil)

	// 2. Act: รันฟังก์ชันที่ต้องการเทส
	err := srv.(*masterService).saveCompaniesBatch(inputData)

	// 3. Assert: ตรวจสอบผลลัพธ์
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)     // ตรวจสอบว่าเรียก Repo จริงไหม
	mockProducer.AssertExpectations(t) // ยืนยันว่าเรียก Producer จริงเพราะข้อมูลเปลี่ยน
}

func TestSaveCompaniesBatch_ShouldNotSendEventWhenNoChanges(t *testing.T) {
	mockRepo := new(MockMasterRepo)
	mockProducer := new(MockProducerSrv)
	srv := NewMasterService(mockRepo, nil, mockProducer)

	inputData := []models.CentralCompany{{CompanyID: 1, Name: "No Change"}}

	// จำลองว่า Repo คืนค่าว่าง (ไม่มีอะไรเปลี่ยน)
	mockRepo.On("SyncCompany", mock.Anything).Return([]models.Companies{}, nil)

	err := srv.(*masterService).saveCompaniesBatch(inputData)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
	// ยืนยันว่า Producer "ห้ามถูกเรียก" (AssertNotCalled) เพราะไม่มีข้อมูลเปลี่ยน
	mockProducer.AssertNotCalled(t, "CompanyChange", mock.Anything)
}
