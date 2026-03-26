package models

import "time"

// centrall
type CentralUser struct {
	UserID       uint   `gorm:"primaryKey;column:user_id"`
	Username     string `gorm:"column:username"`
	NameTh       string `gorm:"column:name_th"`
	NameEn       string `gorm:"column:name_en"`
	CompanyID    uint   `gorm:"column:company_id"`
	DepartmentID uint   `gorm:"column:department_id"`
	SectionID    uint   `gorm:"column:section_id"`
	PositionID   uint   `gorm:"column:position_id"`
	Deleted      bool   `gorm:"column:deleted"`
}

func (CentralUser) TableName() string { return "users" }

type CentralCompany struct {
	CompanyID    uint    `gorm:"column:company_id;primaryKey"`
	Name         string  `gorm:"column:company_name"`
	BranchName   string  `gorm:"column:company_branch_name"`
	BranchNameEn *string `gorm:"column:company_branch_name_en"`
	BranchNo     string  `gorm:"column:company_branch_no"`
	Address      string  `gorm:"column:company_address"`
	Taxid        string  `gorm:"column:company_taxid"`
	Province     *string `gorm:"column:province"`
}

func (CentralCompany) TableName() string { return "company" }

type CentralDepartment struct {
	DeptID   uint   `gorm:"column:department_id;primaryKey"`
	DeptCode string `gorm:"column:department_code"`
	Name     string `gorm:"column:department_name"`
	Deleted  bool   `gorm:"column:deleted"`
}

func (CentralDepartment) TableName() string { return "department" }

type CentralSection struct {
	SectionID uint   `gorm:"column:section_id;primaryKey"`
	Name      string `gorm:"column:section_name"`
	Deleted   bool   `gorm:"column:deleted"`
}

func (CentralSection) TableName() string { return "section" }

type CentralPosition struct {
	PositionID   uint   `gorm:"column:position_id"`
	Name         string `gorm:"column:position_name"`
	PositionCode string `gorm:"column:position_code"`
	Deleted      bool   `gorm:"column:deleted"`
}

func (CentralPosition) TableName() string { return "position" }

// local
type Users struct {
	ID       uint   `gorm:"primaryKey;column:id" json:"id"`
	Username string `gorm:"column:username" json:"username"`
	NameTh   string `gorm:"column:name_th" json:"name_th"`
	NameEn   string `gorm:"column:name_en" json:"name_en"`

	CompanyID    uint `gorm:"column:company_id" json:"company_id"`
	DepartmentID uint `gorm:"column:department_id" json:"department_id"`
	SectionID    uint `gorm:"column:section_id" json:"section_id"`
	PositionID   uint `gorm:"column:position_id" json:"position_id"`

	Deleted bool `gorm:"column:deleted" json:"deleted"`

	// IsActive  bool      `gorm:"column:is_active;default:true" json:"is_active"`
	// UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Users) TableName() string { return "users" }

type Companies struct {
	ID           uint    `gorm:"column:id;primaryKey" json:"id"` // แก้ CompanyID -> ID
	Name         string  `gorm:"column:name" json:"name"`
	BranchName   string  `gorm:"column:branch_name" json:"branch_name"`
	BranchNameEn *string `gorm:"column:branch_name_en" json:"branch_name_en"`
	BranchNo     string  `gorm:"column:branch_no" json:"branch_no"`
	Address      string  `gorm:"column:address" json:"address"`
	Taxid        string  `gorm:"column:taxid" json:"taxid"`
	Province     *string `gorm:"column:province" json:"province"`

	UpdatedAt time.Time `gorm:"column:updated_at" json:"-"` // json:"-" คือไม่ต้องส่ง field นี้ออก API ก็ได้
}

func (Companies) TableName() string { return "companies" } // แนะนำให้ใช้พหูพจน์ (Companies) แต่ใช้ company ก็ไม่ผิดครับ

type Departments struct {
	ID   uint   `gorm:"column:id;primaryKey" json:"id"`
	Code string `gorm:"column:code" json:"code"`
	Name string `gorm:"column:name" json:"name"`

	Deleted bool `gorm:"column:deleted" json:"deleted"`
}

func (Departments) TableName() string { return "departments" }

type Sections struct {
	ID   uint   `gorm:"column:id;primaryKey" json:"id"`
	Name string `gorm:"column:name" json:"name"`

	Deleted bool `gorm:"column:deleted" json:"deleted"`
}

func (Sections) TableName() string { return "sections" }

type Positions struct {
	ID   uint   `gorm:"column:id;primaryKey" json:"id"`
	Name string `gorm:"column:name" json:"name"`
	Code string `gorm:"column:code" json:"code"`

	Deleted bool `gorm:"column:deleted" json:"deleted"`
}

func (Positions) TableName() string { return "positions" }
