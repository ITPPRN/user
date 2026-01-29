package service

import (
	"user-service/logs"
	"user-service/modules/entities/models"
	"user-service/pkg/errs"
	"user-service/pkg/utils"
)

func (s masterService) SyncAllSectionData() error {
	logs.Info("⏳ Start Syncing Master Sections Data....")

	err := utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.CentralSection, error) {
			return s.sourceMasterRepo.GetSections(lastID, limit)
		},
		func(data []models.CentralSection) error {
			var sections []models.Sections

			for _, section := range data {
				sec := section
				sections = append(sections, *utils.SourceSectionsToSections(&sec))
			}
			return s.masterRepo.SyncSection(sections)
		},
		func(item models.CentralSection) uint {
			return item.SectionID
		},
	)
	if err != nil {
		logs.Warn(err)
		return errs.NewDataSyncError("Failed to synchronize Sections data")
	}
	return nil
}
