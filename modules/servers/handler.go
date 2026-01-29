package servers

import (
	"github.com/gofiber/fiber/v2"
	// fiberSwagger "github.com/swaggo/fiber-swagger"

	"user-service/logs"
	_masterLocalRepository "user-service/modules/master/repository/local"
	repository "user-service/modules/master/repository/source"
	_masterLocalSer "user-service/modules/master/service"
	"user-service/pkg/middlewares"
)

func (s *server) Handlers() error {

	v1 := s.App.Group("/v1")
	// Register swagger handler
	// v1.Get("/swagger/*", fiberSwagger.WrapHandler)
	v1.Use(middlewares.NewCorsOriginMiddleWare())

	v1.Use(logs.LogHttp)

	masterLocalRepo := _masterLocalRepository.NewMasterRepositoryDB(s.Db)
	masterSourceRepo := repository.NewSourceMasterRepositoryDB(s.Db2)
	masterLocalService := _masterLocalSer.NewMasterService(masterLocalRepo,masterSourceRepo)

	
	_= masterLocalService

	// if s.Cfg.App.Mode == "release" {
	// 	s.App.Use(fiberzap.New(fiberzap.Config{Logger: logs.Logger}))
	// } else {
	// 	s.App.Use(middlewares.NewLoggerMiddleWare())
	// }

	s.App.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.ErrInternalServerError.Code).JSON(fiber.Map{
			"status":      fiber.ErrInternalServerError.Message,
			"status_code": fiber.ErrInternalServerError.Code,
			"message":     "error, end point not found",
			"result":      nil,
		})
	})

	return nil
}
