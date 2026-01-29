package utils

import "user-service/modules/entities/models"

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
	}
}

func SourceSectionsToSections(req *models.CentralSection) *models.Sections {
	return &models.Sections{
		ID:   req.SectionID,
		Name: req.Name,
	}
}

func SourcePositionsToPositinos(req *models.CentralPosition) *models.Positions {
	return &models.Positions{
		ID:   req.PositionID,
		Name: req.Name,
		Code: req.PositionCode,
	}
}
