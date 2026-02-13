package servers

import (
	_consumeContr "user-service/modules/consumer/controller"
	"user-service/modules/entities/models"
	_masLoRepo "user-service/modules/master/repository/local"
	_masterSourceRepo "user-service/modules/master/repository/source"
	_masterSer "user-service/modules/master/service"
	_pubHan "user-service/modules/producer/controller"
	_produser "user-service/modules/producer/service"
	_userReLo "user-service/modules/users/repository/local"
	_userReSou "user-service/modules/users/repository/source"
	_userSer "user-service/modules/users/service"
)

type SharedDeps struct {
	MasterService      models.MasterService
	ConsumerController models.ConsumerController
	UserService        models.UsersService
}

func initSharedDeps(s *server) *SharedDeps {

	plublisherHandler := _pubHan.NewEventProducer(s.RabbitChannel)

	producerService := _produser.NewProducerService(plublisherHandler)
	masterLocalRepo := _masLoRepo.NewMasterRepositoryDB(s.Db)
	masterCentralRepo := _masterSourceRepo.NewSourceMasterRepositoryDB(s.Db2)
	masterService := _masterSer.NewMasterService(masterLocalRepo, masterCentralRepo, producerService)

	userReLocal := _userReLo.NewUsersRepositoryDB(s.Db)
	userReSource := _userReSou.NewSourceUsersRepositoryDB(s.Db2)
	userService := _userSer.NewUsersService(userReLocal, userReSource, producerService)

	consumerController := _consumeContr.NewConsumerController(userService, masterService)

	return &SharedDeps{
		MasterService:      masterService,
		ConsumerController: consumerController,
		UserService:        userService,
	}
}
