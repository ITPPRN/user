package service

import (
	"user-service/logs"
	"user-service/modules/entities/events"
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
		s.saveCompaniesBatch,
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

func (s masterService) saveCompaniesBatch(data []models.CentralCompany) error {
	var companies []models.Companies

	for _, company := range data {
		com := company
		companies = append(companies, *utils.SourceCompaniesToCompanies(&com))
	}

	changedRows, err := s.masterRepo.SyncCompany(companies)
	if err != nil {
		logs.Warn(err)
		return err
	}

	if len(changedRows) > 0 {
		logs.Infof("Detected %d changed companies, sending to RabbitMQ...", len(changedRows))

		var companiesEvent []events.CompanyEvent
		for _, row := range changedRows {
			companiesEvent = append(companiesEvent, *utils.CompanyToCompanyChangeEvent(&row))
		}

		syncEvent := &events.MessageCompaniesEvent{
			Companies: companiesEvent,
		}

		if err := s.producerSrv.CompanyChange(syncEvent); err != nil {
			logs.Warnf("⚠️ Producer Error: %v", err)
		}
	} else {
		logs.Info("Batch synced - No changes detected.")

	}

	return nil
	// return s.masterRepo.SyncCompany(companies)
}

func (s *masterService) BroadcastAllLocalCompanies() error {

	return utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.Companies, error) {
			return s.masterRepo.GetCompanies(lastID, limit)
		},
		func(data []models.Companies) error {
			var companiesEvent []events.CompanyEvent
			for _, row := range data {
				data := row
				companiesEvent = append(companiesEvent, *utils.CompanyToCompanyChangeEvent(&data))
			}
			syncEvent := &events.MessageCompaniesEvent{
				Companies: companiesEvent,
			}

			return s.producerSrv.CompanyChange(syncEvent)
		},
		func(item models.Companies) uint {
			return item.ID
		},
	)
}
