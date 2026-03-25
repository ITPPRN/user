package service

import (
	"user-service/logs"
	"user-service/modules/entities/events"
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
		s.saveDepartmentBatch,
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

func (s masterService) saveDepartmentBatch(data []models.CentralDepartment) error {

	var departments []models.Departments

	deletedCount := 0
    emptyNameCount := 0


	for _, department := range data {

		if department.Deleted {
            deletedCount++
        }
        
        // เช็คชื่อว่าเป็นค่าว่างหรือไม่ (รวมถึงกรณีที่มีแค่ space ถ้าต้องการ)
        if department.Name == "" {
            emptyNameCount++
        }

		dep := department
		departments = append(departments, *utils.SourceDepartmentsToDepartments(&dep))
	}

	logs.Infof("📊 Batch Summary: [Deleted: %d] | [Empty Name: %d] | [Total in Batch: %d]", 
            deletedCount, emptyNameCount, len(data))
			
	changedRows, err := s.masterRepo.SyncDepartment(departments)
	if err != nil {
		logs.Warn(err)
		return err
	}

	if len(changedRows) > 0 {
		logs.Infof("Detected %d changed departments, sending to RabbitMQ...", len(changedRows))

		var departmentsEvent []events.DepartmentEvent
		for _, row := range changedRows {
			departmentsEvent = append(departmentsEvent, *utils.DepartmentToDepartmentChangeEvent(&row))
		}

		syncEvent := &events.MessageDepartmentEvent{
			Departments: departmentsEvent,
		}

		if err := s.producerSrv.DepartmentChange(syncEvent); err != nil {
			logs.Warnf("⚠️ Producer Error: %v", err)
		}
	} else {
		logs.Info("Batch synced - No changes detected.")

	}

	return nil
}

func (s *masterService) BroadcastAllLocalDepartments() error {

	return utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.Departments, error) {
			return s.masterRepo.GetDepartments(lastID, limit)
		},
		func(data []models.Departments) error {
			var departmentsEvent []events.DepartmentEvent
			for _, row := range data {
				data := row
				departmentsEvent = append(departmentsEvent, *utils.DepartmentToDepartmentChangeEvent(&data))
			}
			syncEvent := &events.MessageDepartmentEvent{
				Departments: departmentsEvent,
			}

			return s.producerSrv.DepartmentChange(syncEvent)
		},
		func(item models.Departments) uint {
			return item.ID
		},
	)
}
