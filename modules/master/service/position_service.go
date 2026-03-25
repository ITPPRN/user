package service

import (
	"user-service/logs"
	"user-service/modules/entities/events"
	"user-service/modules/entities/models"
	"user-service/pkg/errs"
	"user-service/pkg/utils"
)

func (s masterService) SyncAllPositionData() error {

	logs.Info("⏳ Start Syncing Master Positions Data....")

	err := utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.CentralPosition, error) {
			return s.sourceMasterRepo.GetPositions(lastID, limit)
		},
		s.savePositionsBatch,
		func(item models.CentralPosition) uint {
			return item.PositionID
		},
	)
	if err != nil {
		logs.Warn(err)
		return errs.NewDataSyncError("failed to synchronize position data")
	}
	return nil
}

func (s masterService) savePositionsBatch(data []models.CentralPosition) error {
	var positions []models.Positions

	deletedCount := 0
    emptyNameCount := 0

	for _, position := range data {

		if position.Deleted {
            deletedCount++
        }
        
        // เช็คชื่อว่าเป็นค่าว่างหรือไม่ (รวมถึงกรณีที่มีแค่ space ถ้าต้องการ)
        if position.Name == "" {
            emptyNameCount++
        }

		pos := position
		positions = append(positions, *utils.SourcePositionsToPositinos(&pos))
	}

	
        logs.Infof("📊 Batch Summary: [Deleted: %d] | [Empty Name: %d] | [Total in Batch: %d]", 
            deletedCount, emptyNameCount, len(data))
    

	changedRows, err := s.masterRepo.SyncPosition(positions)
	if err != nil {
		logs.Warn(err)
		return err
	}

	if len(changedRows) > 0 {
		logs.Infof("Detected %d changed positions, sending to RabbitMQ...", len(changedRows))

		var positionEvent []events.PositionEvent
		for _, row := range changedRows {
			positionEvent = append(positionEvent, *utils.PositionToPositionChangeEvent(&row))
		}

		syncEvent := &events.MessagePositionEvent{
			Positions: positionEvent,
		}

		if err := s.producerSrv.PositionChange(syncEvent); err != nil {
			logs.Warnf("⚠️ Producer Error: %v", err)
		}
	} else {
		logs.Info("Batch synced - No changes detected.")

	}

	return nil
}

func (s *masterService) BroadcastAllLocalPositions() error {

	return utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.Positions, error) {
			return s.masterRepo.GetPositions(lastID, limit)
		},
		func(data []models.Positions) error {
			var positionsEvent []events.PositionEvent
			for _, row := range data {
				data := row
				positionsEvent = append(positionsEvent, *utils.PositionToPositionChangeEvent(&data))
			}
			syncEvent := &events.MessagePositionEvent{
				Positions: positionsEvent,
			}

			return s.producerSrv.PositionChange(syncEvent)
		},
		func(item models.Positions) uint {
			return item.ID
		},
	)
}
