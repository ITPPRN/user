package keycloak

import (
	"github.com/Nerzal/gocloak/v13"

	"user-service/configs"
	"user-service/logs"
	"user-service/pkg/utils"
)

func NewKeyCloakClient(cfg *configs.Config) *gocloak.GoCloak {

	url, err := utils.UrlBuilder("keycloak", cfg)
	if err != nil {
		logs.Fatal(err)
	}
	return gocloak.NewClient(url)
}
