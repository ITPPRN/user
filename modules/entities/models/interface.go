package models

import (
	"github.com/gofiber/fiber/v2"
	amqp "github.com/rabbitmq/amqp091-go"

	"user-service/modules/entities/events"
)

type UsersService interface {
	SyncAllUsersData() error
	SyncUserByUserName(string) (*UserResponse, error)
	BroadcastAllLocalUsers() error
}
type MasterService interface {
	SyncAllData()
	SyncAllCompaniesData() error
	SyncAllDepartmentData() error
	SyncAllSectionData() error
	SyncAllPositionData() error

	//local
	BroadcastAllLocalCompanies() error
	BroadcastAllLocalDepartments() error
	BroadcastAllLocalSections() error
	BroadcastAllLocalPositions() error
}

// TokenHandler is a function signature for handling JWT tokens
type TokenHandler func(c *fiber.Ctx) error

type SourceMasterRepository interface {
	GetCompanies(uint, int) ([]CentralCompany, error)
	GetDepartments(uint, int) ([]CentralDepartment, error)
	GetSections(uint, int) ([]CentralSection, error)
	GetPositions(uint, int) ([]CentralPosition, error)
}

type MasterRepository interface {
	SyncCompany([]Companies) ([]Companies, error)
	SyncDepartment([]Departments) ([]Departments, error)
	SyncSection([]Sections) ([]Sections, error)
	SyncPosition([]Positions) ([]Positions, error)

	GetCompanies(uint, int) ([]Companies, error)
	GetDepartments(uint, int) ([]Departments, error)
	GetSections(uint, int) ([]Sections, error)
	GetPositions(uint, int) ([]Positions, error)
}

type SourceUserRepository interface {
	GetUsers(uint, int) ([]CentralUser, error)
	FindByUsername(string) (*CentralUser, error)
}

type UserRepository interface {
	SyncUsers([]Users) ([]Users, error)
	FindByUsername(string) (*Users, error)
	GetUsers(uint, int) ([]Users, error)
}

// consumer
type ConsumerController interface {
	HandleMessage(d amqp.Delivery)
}

// producer
type EvenProducer interface {
	Producer(event events.Event) error
}

type ProducerService interface {
	UserChange(*events.MessageUserEvent) error
	CompanyChange(*events.MessageCompaniesEvent) error
	DepartmentChange(*events.MessageDepartmentEvent) error
	SectionChange(*events.MessageSectionEvent) error
	PositionChange(*events.MessagePositionEvent) error
}
