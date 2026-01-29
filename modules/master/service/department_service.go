package service

import (
	"user-service/logs"
	"user-service/modules/entities/models"
	"user-service/pkg/errs"
	"user-service/pkg/utils"
)

func (s masterService) SyncAllDepartmentData() error {
	logs.Info("⏳ Start Syncing Master Departments Data....")

	err := utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.CentralDepartment, error) {
			return s.sourceMasterRepo.GetDepartments(lastID, limit)
		},
		func(data []models.CentralDepartment) error {

			var departments []models.Departments

			for _, department := range data {
				dep := department
				departments = append(departments, *utils.SourceDepartmentsToDepartments(&dep))
			}
			return s.masterRepo.SyncDepartment(departments)
		},
		func(item models.CentralDepartment) uint {
			return item.DeptID
		},
	)
	if err != nil {
		logs.Warn(err)
		return errs.NewDataSyncError("Failed to synchronize Departments data")
	}
	return nil
}
