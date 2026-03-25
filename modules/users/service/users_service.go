package service

import (
	"fmt"

	"user-service/logs"
	"user-service/modules/entities/events"
	"user-service/modules/entities/models"
	"user-service/pkg/errs"
	"user-service/pkg/utils"
)

type usersService struct {
	userRepo       models.UserRepository
	sourceUserRepo models.SourceUserRepository
	producerSrv    models.ProducerService
}

func NewUsersService(
	userRepo models.UserRepository,
	sourceUserRepo models.SourceUserRepository,
	producerSrv models.ProducerService,
) models.UsersService {
	return &usersService{
		userRepo,
		sourceUserRepo,
		producerSrv,
	}
}

func (s *usersService) SyncAllUsersData() error {
	logs.Info("⏳ Start Syncing Master Users Data....")

	err := utils.BatchSync[models.CentralUser, uint](
		0,
		1000,
		func(lastID uint, limit int) ([]models.CentralUser, error) {
			return s.sourceUserRepo.GetUsers(lastID, limit)
		},
		s.saveUsers,
		func(item models.CentralUser) uint {
			return item.CompanyID
		},
	)
	if err != nil {
		logs.Warn(err)
		return errs.NewDataSyncError("Failed to synchronize users data")
	}
	return nil
}

func (s *usersService) saveUsers(data []models.CentralUser) error {
	var users []models.Users

	deletedCount := 0

	for _, user := range data {

		if user.Deleted {
            deletedCount++
        }

		use := user
		users = append(users, *utils.SourceUserToUser(&use))
	}

	logs.Infof("📊 Batch Summary: [Deleted: %d] | [Total in Batch: %d]", 
            deletedCount, len(data))

	changedRows, err := s.userRepo.SyncUsers(users)
	if err != nil {
		logs.Warn(err)
		return err
	}

	if len(changedRows) > 0 {
		logs.Infof("Detected %d changed users, sending to RabbitMQ...", len(changedRows))

		var usersEvent []events.UserEvent
		for _, row := range changedRows {
			usersEvent = append(usersEvent, *utils.UserToUserChangeEvent(&row))
		}

		syncEvent := &events.MessageUserEvent{
			Users: usersEvent,
		}

		if err := s.producerSrv.UserChange(syncEvent); err != nil {
			logs.Warnf("Producer Error: %v", err)
		}
	} else {
		logs.Info("Batch synced - No changes detected.")

	}

	return nil

}

func (s *usersService) SyncUserByUserName(username string) (*models.UserResponse, error) {

	user, err := s.userRepo.FindByUsername(username)
	if err == nil {
		return utils.UsersToUsersResponse(user), nil
	}

	sourceUser, err := s.sourceUserRepo.FindByUsername(username)
	if err != nil {
		logs.Warn(err)
		return nil, errs.NewDataSyncError("user not found in source")
	}

	converted := utils.SourceUserToUser(sourceUser)
	syncUsers, err := s.userRepo.SyncUsers([]models.Users{*converted})
	if err != nil || len(syncUsers) == 0 {
		return nil, errs.NewDataSyncError("failed to sync user to local db")
	}

	finalUser := &syncUsers[0]

	go s.sendUserChangeEvent(*finalUser)

	return utils.UsersToUsersResponse(finalUser), nil
}

func (s *usersService) sendUserChangeEvent(u models.Users) {
	defer func() {
		if r := recover(); r != nil {
			logs.Error(fmt.Sprintf("Producer Panic: %v", r))
		}
	}()

	reqSync := utils.UserToUserChangeEvent(&u)
	event := &events.MessageUserEvent{
		Users: []events.UserEvent{*reqSync},
	}

	if err := s.producerSrv.UserChange(event); err != nil {
		logs.Warn(fmt.Sprintf("Async Producer Error: %v", err))
	}
}

//แบบนี้เป็น best และรีดประสิทธิภาพดีกว่า
func (s *usersService) BroadcastAllLocalUsers() error {
	return utils.BatchSync(
		0,
		1000,
		func(lastID uint, limit int) ([]models.Users, error) {
			return s.userRepo.GetUsers(lastID, limit)
		},
		func(data []models.Users) error {
			if len(data) == 0 {
				return nil
			}
			userEvents := make([]events.UserEvent, len(data))
			for i := range data {
				event := utils.UserToUserChangeEvent(&data[i])
				if event != nil {
					userEvents[i] = *event
				}
			}
			syncEvent := &events.MessageUserEvent{
				Users: userEvents,
			}
			return s.producerSrv.UserChange(syncEvent)
		},
		func(item models.Users) uint {
			return item.ID
		},
	)
}
