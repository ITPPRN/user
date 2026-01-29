package databases

import (
	"github.com/go-redis/redis/v8"

	"user-service/configs"
	"user-service/logs"
	"user-service/pkg/utils"
)

func NewRedisClient(cfg *configs.Config) *redis.Client {
	url, err := utils.UrlBuilder("redis", cfg)
	if err != nil {
		logs.Fatal(err)
	}
	return redis.NewClient(&redis.Options{
		Addr:     url,
		Password: cfg.Redis.Password,
		//Password: cfg.Redis.Password,
	})
}
