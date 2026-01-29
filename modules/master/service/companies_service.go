package service

import (
	"user-service/logs"
	"user-service/modules/entities/models"
	"user-service/pkg/errs"
	"user-service/pkg/utils"
)

func (s masterService) SyncAllCompaniesData() error {
	logs.Info("⏳ Start Syncing Master Companies Data....")

	err := utils.BatchSync[models.CentralCompany, uint](
		0,
		1000,
		func(lastID uint, limit int) ([]models.CentralCompany, error) {
			return s.sourceMasterRepo.GetCompanies(lastID, limit)
		},
		func(data []models.CentralCompany) error {
			var companies []models.Companies
			for _, company := range data {
				com := company
				companies = append(companies, *utils.SourceCompaniesToCompanies(&com))
			}
			return s.masterRepo.SyncCompany(companies)
		},
		func(item models.CentralCompany) uint {
			return item.CompanyID
		},
	)
	if err != nil {
		logs.Warn(err)
		return errs.NewDataSyncError("Failed to synchronize companies data")
	}
	return nil
}
