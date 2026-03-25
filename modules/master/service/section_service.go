package service

import (
	"user-service/logs"
	"user-service/modules/entities/events"
	"user-service/modules/entities/models"
	"user-service/pkg/errs"
	"user-service/pkg/utils"
)

func (s *masterService) SyncAllSectionData() error {
	logs.Info("⏳ Start Syncing Master Sections Data....")

	err := utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.CentralSection, error) {
			return s.sourceMasterRepo.GetSections(lastID, limit)
		},
		s.saveSectionsBatch,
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

func (s *masterService) saveSectionsBatch(data []models.CentralSection) error {
	var sections []models.Sections

	deletedCount := 0
    emptyNameCount := 0

	for _, section := range data {

		if section.Deleted {
            deletedCount++
        }
        
        // เช็คชื่อว่าเป็นค่าว่างหรือไม่ (รวมถึงกรณีที่มีแค่ space ถ้าต้องการ)
        if section.Name == "" {
            emptyNameCount++
        }

		sec := section
		sections = append(sections, *utils.SourceSectionsToSections(&sec))
	}

	logs.Infof("📊 Batch Summary: [Deleted: %d] | [Empty Name: %d] | [Total in Batch: %d]", 
            deletedCount, emptyNameCount, len(data))

	changedRows, err := s.masterRepo.SyncSection(sections)
	if err != nil {
		logs.Warn(err)
		return err
	}

	if len(changedRows) > 0 {
		logs.Infof("Detected %d changed sections, sending to RabbitMQ...", len(changedRows))

		var sectionsEvent []events.SectionEvent
		for _, row := range changedRows {
			sectionsEvent = append(sectionsEvent, *utils.SectionToSectionsChangeEvent(&row))
		}

		syncEvent := &events.MessageSectionEvent{
			Sections: sectionsEvent,
		}
		if err := s.producerSrv.SectionChange(syncEvent); err != nil {
			logs.Warnf("⚠️ Producer Error: %v", err)
		}
	} else {
		logs.Info("Batch synced - No changes detected.")

	}

	return nil
}

func (s *masterService) BroadcastAllLocalSections() error {

	return utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.Sections, error) {
			return s.masterRepo.GetSections(lastID, limit)
		},
		func(data []models.Sections) error {
			var positionsEvent []events.SectionEvent
			for _, row := range data {
				data := row
				positionsEvent = append(positionsEvent, *utils.SectionToSectionsChangeEvent(&data))
			}
			syncEvent := &events.MessageSectionEvent{
				Sections: positionsEvent,
			}

			return s.producerSrv.SectionChange(syncEvent)
		},
		func(item models.Sections) uint {
			return item.ID
		},
	)
}
