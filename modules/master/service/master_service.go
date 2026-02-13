package service

import (
	"fmt"
	"sync"

	"user-service/logs"
	"user-service/modules/entities/models"
)

type masterService struct {
	masterRepo       models.MasterRepository
	sourceMasterRepo models.SourceMasterRepository
	producerSrv      models.ProducerService
}

func NewMasterService(
	masterRepo models.MasterRepository,
	sourceMasterRepo models.SourceMasterRepository,
	producerSrv models.ProducerService,
) models.MasterService {
	return &masterService{
		masterRepo,
		sourceMasterRepo,
		producerSrv,
	}
}

func (s *masterService) SyncAllData() {

	maxConcurrent := 4
	sem := make(chan struct{}, maxConcurrent)

	var wg sync.WaitGroup

	errChan := make(chan error, 4)

	jobs := []struct {
		Name string
		Func func() error
	}{
		{"Companies Table", s.SyncAllCompaniesData},
		{"Departments Table", s.SyncAllDepartmentData},
		{"Sections Table", s.SyncAllSectionData},
		{"Positions Table", s.SyncAllPositionData},
	}
	logs.Info("🚀 Starting Sync Data...")

	for _, job := range jobs {

		wg.Add(1)

		go func(jName string, jFunc func() error) {
			defer wg.Done()

			sem <- struct{}{}

			defer func() { <-sem }()

			defer func() {
				if r := recover(); r != nil {
					errChan <- fmt.Errorf("💥 Panic in %s: %v", jName, r)
				}
			}()

			logs.Info(fmt.Sprintf("⏳ Syncing %s...", jName))
			if err := jFunc(); err != nil {
				errChan <- fmt.Errorf("❌ Failed %s: %v", jName, err)
			} else {
				logs.Info(fmt.Sprintf("✅ Success %s", jName))
			}
		}(job.Name, job.Func)

	}

	wg.Wait()

	close(errChan)

	errorCount := 0
	for err := range errChan {
		logs.Error(err)
		errorCount++
	}

	if errorCount > 0 {
		logs.Warn(fmt.Sprintf("⚠️ Sync completed with %d errors", errorCount))
	} else {
		logs.Info("✨ All tables synced successfully!")
	}
}
