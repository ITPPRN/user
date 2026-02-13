package main

import (
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"user-service/configs"
	"user-service/logs"
	"user-service/modules/entities/models"
	"user-service/modules/servers"
	databases "user-service/pkg/databases/postgres"
	redis "user-service/pkg/databases/redis"
	"user-service/pkg/middlewares"

	// keycloak "user-service/pkg/keycloak"
	// "user-service/pkg/middlewares"
	rabbitmq "user-service/pkg/rabbitmq"
	"user-service/pkg/utils"
)

func init() {
	initTimeZone()
	// logs.Loginit()

}

// @title P2P Back-End API
// @version 1.0
// @description This is the API documentation for the P2P application back-end.
// @host localhost:8080
// @BasePath /v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {

	tempCleanup := logs.Init(false)

	_ = godotenv.Load("../.env")

	cfg := new(configs.Config)

	configs.LoadConfigs(cfg)

	var cleanup func()

	if cfg.App.Mode == "release" {

		tempCleanup()
		cleanup = logs.Init(true)
	} else {
		cleanup = tempCleanup
	}

	defer cleanup()

	// Test logs
	logs.Info("Application is starting...", zap.String("mode", cfg.App.Mode))

	if cfg.App.InternalSecret == "" {
		logs.Fatal("Critical Error: Internal Secret is missing")
	}
	middlewares.InitInternalSecret(cfg.App.InternalSecret)

	localDSN, err := utils.UrlBuilder("postgres", cfg)
	if err != nil {
		logs.Fatal(err)
	}

	db, err := databases.NewPostgresConnection(localDSN, models.GetModelsToMigrate())
	if err != nil {
		logs.Fatal(err)
	}

	centralDSN, err := utils.UrlBuilder("central_postgres", cfg)
	if err != nil {
		logs.Fatal(err)
	}

	db2, err := databases.NewPostgresConnection(centralDSN, nil)
	if err != nil {
		logs.Fatal(err)
	}

	redis := redis.NewRedisClient(cfg)

	// keycloak := keycloak.NewKeyCloakClient(cfg)

	rabbitConn, err := rabbitmq.NewRabbitMQConnection(cfg)
	if err != nil {
		logs.Fatal(err)
	}
	defer func() {
		if err := rabbitConn.Close(); err != nil {
			logs.Error("Failed to close RabbitMQ connection", zap.Error(err))
		}
	}()

	rabbitCh, err := rabbitmq.NewRabbitMQChannel(rabbitConn)
	if err != nil {
		logs.Fatal(err)
	}
	defer func() {
		if err := rabbitCh.Close(); err != nil {
			logs.Error("Failed to close RabbitMQ channel", zap.Error(err))
		}
	}()

	server := servers.NewServer(cfg, db, db2, redis, rabbitConn, rabbitCh)

	server.Start()
}

func initTimeZone() {
	ict, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		panic(err)
	}
	time.Local = ict
}
