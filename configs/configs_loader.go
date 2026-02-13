package configs

import (
	"context"
	"fmt"
	"os"

	infisical "github.com/infisical/go-sdk"

	"user-service/logs"
)

func LoadConfigs(cfg *Config) {
	infisicalURL := os.Getenv("INFISICAL_URL")
	clientID := os.Getenv("INFISICAL_CLIENT_ID")
	clientSecret := os.Getenv("INFISICAL_CLIENT_SECRET")
	projectID := os.Getenv("INFISICAL_PROJECT_ID")

	infisicalEnv := os.Getenv("INFISICAL_ENV")
	if infisicalEnv == "" {
		infisicalEnv = "dev"
	}

	var apiKeySecrets []infisical.Secret
	var err error

	// 2. พยายามเชื่อมต่อ Infisical (เฉพาะเมื่อมี Credentials ครบ)
	if clientID != "" && clientSecret != "" && projectID != "" {
		client := infisical.NewInfisicalClient(context.Background(), infisical.Config{
			SiteUrl: infisicalURL,
		})

		_, err = client.Auth().UniversalAuthLogin(clientID, clientSecret)
		if err != nil {
			logs.Warn(fmt.Sprintf("Infisical Auth Failed: %v. Falling back to System Env.", err))
		} else {
			apiKeySecrets, err = client.Secrets().List(infisical.ListSecretsOptions{
				ProjectID:   projectID,
				SecretPath:  "/backend",
				Environment: infisicalEnv,
			})
			if err != nil {
				logs.Warn(fmt.Sprintf("Could not list secrets from Infisical: %v", err))
			}
		}
	} else {
		logs.Info("Infisical credentials not found. Using System Environment Variables only.")
	}

	setData := func(key CfgKey) string {
		// ชั้นที่ 1: หาใน Infisical
		for _, secret := range apiKeySecrets {
			if secret.SecretKey == string(key) {
				return secret.SecretValue
			}
		}
		
		// ชั้นที่ 2: ถ้าไม่เจอ หรือ Infisical ใช้ไม่ได้ ให้หาใน Environment Variable (จาก .env หรือ Docker -e)
		val := os.Getenv(string(key))
		if val != "" {
			return val
		}

		logs.Warn(fmt.Sprintf("Key [%s] not found in Infisical or System Env", key))
		return ""
	}

	// client := infisical.NewInfisicalClient(
	// 	context.Background(),
	// 	infisical.Config{
	// 		SiteUrl: infisicalURL,
	// 	})

	// _, err := client.Auth().UniversalAuthLogin(clientID, clientSecret)
	// if err != nil {
	// 	fmt.Printf("การยืนยันตัวตนล้มเหลว: %v", err)
	// 	os.Exit(1)
	// }

	// apiKeySecrets, err := client.Secrets().List(
	// 	infisical.ListSecretsOptions{
	// 		ProjectID:   projectID,
	// 		SecretPath:  "/backend",
	// 		Environment: "dev",
	// 	},
	// )
	// if err != nil {
	// 	logs.Error(err)
	// }

	// setData := func(key CfgKey) string {
	// 	for _, secret := range apiKeySecrets {
	// 		if secret.SecretKey == string(key) {
	// 			return secret.SecretValue
	// 		}
	// 	}
	// 	logs.Error(fmt.Sprintf("ไม่พบคีย์ %s ใน Secrets ของ Infisical", key))
	// 	return ""
	// }

	// setJWTPublicKEY := func() {
	// 	cfg.KeyCloak.PublicKey = setData(PublicKey)
	// 	key := string(PublicKey)
	// 	err := os.Setenv(key, cfg.KeyCloak.PublicKey)
	// 	if err != nil {
	// 		fmt.Println("Error setting environment variable:", err)
	// 		return
	// 	}
	// }
	// setJWTPublicKEY()

	// การตั้งค่าสำหรับแอปพลิเคชัน
	cfg.App.Port = setData(FiberPort)
	cfg.App.Mode = setData(FiberMode)
	cfg.App.InternalSecret = setData(InternalSecret)

	// การตั้งค่าสำหรับ PostgreSQL
	cfg.Postgres.Host = setData(PostgresHost)
	cfg.Postgres.Port = setData(PostgresPort)
	cfg.Postgres.Username = setData(PostgresUsername)
	cfg.Postgres.Password = setData(PostgresPassword)
	cfg.Postgres.DatabaseName = setData(PostgresDatabase)
	cfg.Postgres.Schema = setData(PostgresSchema)
	cfg.Postgres.SslMode = setData(PostgresSslMode)

	cfg.Postgres2.Host = setData(PostgresHost2)
	cfg.Postgres2.Port = setData(PostgresPort2)
	cfg.Postgres2.Username = setData(PostgresUsername2)
	cfg.Postgres2.Password = setData(PostgresPassword2)
	cfg.Postgres2.DatabaseName = setData(PostgresDatabase2)
	cfg.Postgres2.Schema = setData(PostgresSchema2)
	cfg.Postgres2.SslMode = setData(PostgresSslMode2)

	cfg.Redis.Host = setData(RedisHost)
	cfg.Redis.Port = setData(RedisPort)
	cfg.Redis.Password = setData(RedisPassword)

	// cfg.KeyCloak.Host = setData(KeyCloakHost)
	// cfg.KeyCloak.Port = setData(KeyCloakPort)
	// cfg.KeyCloak.AdminUsername = setData(AdminUsername)
	// cfg.KeyCloak.AdminPassword = setData(AdminPassword)
	// cfg.KeyCloak.ClientID = setData(ClientID)
	// cfg.KeyCloak.ClientSecret = setData(ClientSecret)
	// cfg.KeyCloak.RealmName = setData(RealmName)

	cfg.RabbitMQ.Host = setData(RabbitMqHost)
	cfg.RabbitMQ.Port = setData(RabbitMqPort)
	cfg.RabbitMQ.Username = setData(RabbitMqUsername)
	cfg.RabbitMQ.Password = setData(RabbitMqPassword)
	cfg.RabbitMQ.VHost = setData(RabbitMqVHost)

	printLog(cfg)
}

func printLog(cfg *Config) {
	fields := map[CfgKey]interface{}{
		FiberPort:        cfg.App.Port,
		FiberMode:        cfg.App.Mode,
		RedisHost:        cfg.Redis.Host,
		RedisPort:        cfg.Redis.Port,
		RedisPassword:    cfg.Redis.Password,
		PostgresHost:     cfg.Postgres.Host,
		PostgresPort:     cfg.Postgres.Port,
		PostgresUsername: cfg.Postgres.Username,
		PostgresPassword: cfg.Postgres.Password,
		PostgresDatabase: cfg.Postgres.DatabaseName,
		PostgresSslMode:  cfg.Postgres.SslMode,
		PostgresSchema:   cfg.Postgres.Schema,
		// KeyCloakHost:     cfg.KeyCloak.Host,
		// KeyCloakPort:     cfg.KeyCloak.Port,
		// ClientID:         cfg.KeyCloak.ClientID,
		// ClientSecret:     cfg.KeyCloak.ClientSecret,
		// RealmName:        cfg.KeyCloak.RealmName,
		// AdminUsername:    cfg.KeyCloak.AdminUsername,
		// AdminPassword:    cfg.KeyCloak.AdminPassword,
		RabbitMqHost:     cfg.RabbitMQ.Host,
		RabbitMqPort:     cfg.RabbitMQ.Port,
		RabbitMqUsername: cfg.RabbitMQ.Username,
		RabbitMqPassword: cfg.RabbitMQ.Password,
		// PublicKey:        cfg.KeyCloak.PublicKey,
	}

	for key, value := range fields {
		logs.Debugf("%s: %v", key, value)
	}

}
