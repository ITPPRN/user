package servers

import (
	"github.com/robfig/cron/v3"

	"user-service/logs"
	_masLoRepo "user-service/modules/master/repository/local"
	_masterSourceRepo "user-service/modules/master/repository/source"
	_masterSer "user-service/modules/master/service"
)

func (s *server) StartCronJob() {

	masterLocalRepo := _masLoRepo.NewMasterRepositoryDB(s.Db)
	masterCentralRepo := _masterSourceRepo.NewSourceMasterRepositoryDB(s.Db2)
	masterService := _masterSer.NewMasterService(masterLocalRepo, masterCentralRepo)

	s.Cron = cron.New(cron.WithChain(
		cron.Recover(cron.DefaultLogger),
		cron.DelayIfStillRunning(cron.DefaultLogger),
	))

	s.Cron.AddFunc("0 */4 * * *", func() {
		logs.Info("⏰ Job 1: Sync Data Started")
		masterService.SyncAllData()
	})
}
