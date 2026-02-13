package servers

import (
	"fmt"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"user-service/logs"
)

func (s *server) StartCronJob() {

	s.Cron = cron.New(cron.WithChain(
		cron.Recover(cron.DefaultLogger),
		cron.DelayIfStillRunning(cron.DefaultLogger),
	))

	// s.Cron.AddFunc("0 */4 * * *", func() {
	// 	logs.Info("⏰ Job 1: Sync Data Started")
	// 	s.Shd.MasterService.SyncAllData()

	// })

	if _, err := s.Cron.AddFunc("0 */4 * * *", func() {
		logs.Info("⏰ Job 1: Sync Data Started")
		s.Shd.MasterService.SyncAllData()
	}); err != nil {
		logs.Fatal(fmt.Sprintf("Failed to register Cron Job 1: %v", err))
	}

	if _, err := s.Cron.AddFunc("0 */4 * * *", func() {
		logs.Info("⏰ Job: User Data Sync Started")
		if err := s.Shd.UserService.SyncAllUsersData(); err != nil {
			logs.Error("User Sync Failed", zap.Error(err))
		}
	}); err != nil {
		logs.Fatal("Failed to register User Data Sync Job", zap.Error(err))
	}

	// s.Cron.AddFunc("0 */4 * * *", func() {
	// 	logs.Info("⏰ Job: User Data Sync Started")
	// 	if err := s.Shd.UserService.SyncAllUsersData(); err != nil {
	// 		logs.Error("User Sync Failed", zap.Error(err))
	// 	}
	// })

	s.Cron.Start()
}
