package configs

type CfgKey string

const (
	InternalSecret    CfgKey = "INTERNAL_SECRET"
	FiberPort         CfgKey = "APP_PORT"
	FiberMode         CfgKey = "APP_MODE"
	RedisHost         CfgKey = "REDIS_HOST"
	RedisPort         CfgKey = "REDIS_PORT"
	RedisPassword     CfgKey = "REDIS_PASSWORD"
	PostgresHost      CfgKey = "DB_HOST"
	PostgresPort      CfgKey = "DB_PORT"
	PostgresUsername  CfgKey = "DB_USER"
	PostgresPassword  CfgKey = "DB_PASSWORD"
	PostgresDatabase  CfgKey = "DB_NAME"
	PostgresSchema    CfgKey = "DB_SCHEMA"
	PostgresSslMode   CfgKey = "DB_SSLMODE"
	PostgresHost2     CfgKey = "DB_HOST_2"
	PostgresPort2     CfgKey = "DB_PORT_2"
	PostgresUsername2 CfgKey = "DB_USER_2"
	PostgresPassword2 CfgKey = "DB_PASSWORD_2"
	PostgresDatabase2 CfgKey = "DB_NAME_2"
	PostgresSchema2   CfgKey = "DB_SCHEMA_2"
	PostgresSslMode2  CfgKey = "DB_SSLMODE_2"
	// KeyCloakHost      CfgKey = "KC_HOST"
	// KeyCloakPort      CfgKey = "KC_PORT"
	// ClientID          CfgKey = "KC_CLIENT_ID"
	// ClientSecret      CfgKey = "KC_CLIENT_SECRET"
	// RealmName         CfgKey = "KC_REALM_NAME"
	// AdminUsername     CfgKey = "KC_ADMIN_USER"
	// AdminPassword     CfgKey = "KC_ADMIN_PASS"
	// PublicKey        CfgKey = "KC_PUBLIC_KEY"
	RabbitMqHost     CfgKey = "RQ_HOST"
	RabbitMqPort     CfgKey = "RQ_PORT"
	RabbitMqUsername CfgKey = "RQ_USER"
	RabbitMqPassword CfgKey = "RQ_PASS"
	RabbitMqVHost    CfgKey = "RQ_VHOST"
)

type Config struct {
	App       Fiber
	Postgres  PostgresSql
	Postgres2 PostgresSql
	Redis     Redis
	// KeyCloak  KeyCloak
	RabbitMQ RabbitMQ
}

type RabbitMQ struct {
	Username string
	Password string `json:"-"`
	Host     string
	Port     string
	VHost    string
}

type Fiber struct {
	Port           string
	Mode           string
	InternalSecret string
}

type PostgresSql struct {
	Host         string
	Port         string
	Username     string
	Password     string `json:"-"`
	DatabaseName string
	SslMode      string
	Schema       string
}

type Redis struct {
	Host     string
	Port     string
	Password string `json:"-"`
}

// type KeyCloak struct {
// 	Host          string
// 	Port          string
// 	ClientID      string
// 	ClientSecret  string
// 	RealmName     string
// 	AdminUsername string
// 	AdminPassword string
// 	// PublicKey     string
// }
