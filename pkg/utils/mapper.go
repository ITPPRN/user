package utils

import (
	"user-service/modules/entities/events"
	"user-service/modules/entities/models"
)

func UsersToUsersResponse(req *models.Users) *models.UserResponse {
	return &models.UserResponse{
		ID:           req.ID,
		Username:     req.Username,
		NameTh:       req.NameTh,
		NameEn:       req.NameEn,
		CompanyID:    req.CompanyID,
		DepartmentID: req.DepartmentID,
		SectionID:    req.SectionID,
		PositionID:   req.PositionID,
	}
}

func SourceUserToUser(req *models.CentralUser) *models.Users {
	return &models.Users{
		ID:           req.UserID,
		Username:     req.Username,
		NameTh:       req.NameTh,
		NameEn:       req.NameEn,
		CompanyID:    req.CompanyID,
		DepartmentID: req.DepartmentID,
		SectionID:    req.SectionID,
		PositionID:   req.PositionID,
		Deleted:      req.Deleted,
	}
}

func SourceCompaniesToCompanies(req *models.CentralCompany) *models.Companies {
	return &models.Companies{
		ID:           req.CompanyID,
		Name:         req.Name,
		BranchName:   req.BranchName,
		BranchNameEn: req.BranchNameEn,
		BranchNo:     req.BranchNo,
		Address:      req.Address,
		Taxid:        req.Taxid,
		Province:     req.Province,
	}
}

func SourceDepartmentsToDepartments(req *models.CentralDepartment) *models.Departments {
	return &models.Departments{
		ID:   req.DeptID,
		Code: req.DeptCode,
		Name: req.Name,
		Deleted: req.Deleted,
	}
}

func SourceSectionsToSections(req *models.CentralSection) *models.Sections {
	return &models.Sections{
		ID:   req.SectionID,
		Name: req.Name,
		Deleted: req.Deleted,
	}
}

func SourcePositionsToPositinos(req *models.CentralPosition) *models.Positions {
	return &models.Positions{
		ID:   req.PositionID,
		Name: req.Name,
		Code: req.PositionCode,
		Deleted: req.Deleted,
	}
}

//event

func UserToUserChangeEvent(req *models.Users) *events.UserEvent {
	return &events.UserEvent{
		ID:           req.CompanyID,
		Username:     req.Username,
		NameTh:       req.NameTh,
		NameEn:       req.NameEn,
		CompanyID:    req.CompanyID,
		DepartmentID: req.DepartmentID,
		SectionID:    req.SectionID,
		PositionID:   req.PositionID,
		Deleted:      req.Deleted,
	}
}

func CompanyToCompanyChangeEvent(req *models.Companies) *events.CompanyEvent {
	return &events.CompanyEvent{
		ID:           req.ID,
		Name:         req.Name,
		BranchName:   req.BranchName,
		BranchNameEn: req.BranchNameEn,
		BranchNo:     req.BranchNo,
		Address:      req.Address,
		Taxid:        req.Taxid,
		Province:     req.Province,
	}
}

func DepartmentToDepartmentChangeEvent(req *models.Departments) *events.DepartmentEvent {
	return &events.DepartmentEvent{
		ID:   req.ID,
		Code: req.Code,
		Name: req.Name,
		Deleted: req.Deleted,
	}
}

func SectionToSectionsChangeEvent(req *models.Sections) *events.SectionEvent {
	return &events.SectionEvent{
		ID:   req.ID,
		Name: req.Name,
		Deleted: req.Deleted,
	}
}

func PositionToPositionChangeEvent(req *models.Positions) *events.PositionEvent {
	return &events.PositionEvent{
		ID:   req.ID,
		Name: req.Name,
		Code: req.Code,
		Deleted: req.Deleted,
	}
}
