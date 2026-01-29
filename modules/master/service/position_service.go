package service

import (
	"user-service/logs"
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
		func(data []models.CentralPosition) error {
			var positions []models.Positions

			for _, position := range data {
				pos := position
				positions = append(positions, *utils.SourcePositionsToPositinos(&pos))
			}
			return s.masterRepo.SyncPosition(positions)
		},
		func(item models.CentralPosition) uint {
			return item.PositionID
		},
	)
	if err != nil {
		logs.Warn(err)
		return errs.NewDataSyncError("Failed to synchronize Sections data")
	}
	return nil
}
