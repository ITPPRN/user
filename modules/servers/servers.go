package servers

import (
	"github.com/Nerzal/gocloak/v13"
	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"user-service/configs"
	"user-service/logs"
	"user-service/pkg/utils"
)

type server struct {
	App      *fiber.App
	Db       *gorm.DB
	Db2      *gorm.DB
	Cfg      *configs.Config
	Redis    *redis.Client
	Keycloak *gocloak.GoCloak
	Cron     *cron.Cron
}

func NewServer(
	cfg *configs.Config,
	db *gorm.DB,
	db2 *gorm.DB,
	redis *redis.Client,
	keycloak *gocloak.GoCloak,

) *server {
	return &server{
		App: fiber.New( /*fiber.Config{
			Prefork: cfg.App.Mode == "release", // production Prefork : true
			// Prefork: false,
		}*/),
		Db:       db,
		Db2:      db2,
		Cfg:      cfg,
		Redis:    redis,
		Keycloak: keycloak,
		Cron:     cron.New(),
	}
}

func (s *server) Start() {

	if err := s.Handlers(); err != nil {
		logs.Fatal("Failed to setup handlers", zap.Error(err))
	}

	fiberConnURL, err := utils.UrlBuilder("fiber", s.Cfg)
	if err != nil {
		logs.Fatal("Failed to build fiber URL", zap.Error(err))
	}

	logs.Info("Starting Fiber server",
		zap.String("mode", s.Cfg.App.Mode),
		zap.String("port", s.Cfg.App.Port),
		zap.String("url", fiberConnURL),
	)

	if err := s.App.Listen(fiberConnURL); err != nil {
		// ถ้า Listen ไม่ได้ (เช่น port ชน) ให้ Fatal เลย
		logs.Fatal("Fiber server failed to listen", zap.Error(err))
	}

}
