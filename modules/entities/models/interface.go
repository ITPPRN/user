package models

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

type MasterService interface {
	SyncAllData() 
	SyncAllCompaniesData() error
	SyncAllDepartmentData() error
	SyncAllSectionData() error
	SyncAllPositionData() error
}

// TokenHandler is a function signature for handling JWT tokens
type TokenHandler func(c *fiber.Ctx, user *UserInfo) error

type SourceMasterRepository interface {
	GetCompanies(uint, int) ([]CentralCompany, error)
	GetDepartments(uint, int) ([]CentralDepartment, error)
	GetSections(uint, int) ([]CentralSection, error)
	GetPositions(uint, int) ([]CentralPosition, error)
}

type MasterRepository interface {
	SyncCompany([]Companies) error
	SyncDepartment([]Departments) error
	SyncSection([]Sections) error
	SyncPosition([]Positions) error
}

type UserRepository interface {
	GetAll(optional map[string]interface{}, ctx context.Context, offset, size int) ([]Users, int, error)
	IsUserExistByID(string) (bool, error)
	SaveUser(*Users) error
	FindByUsername(string) (*Users, error)
}
