package client

import (
	"github.com/gin-gonic/gin"
	"github.com/byethan/komari/database/auditlog"
	"github.com/byethan/komari/database/clients"
	"github.com/byethan/komari/internal/config"
	"github.com/byethan/komari/utils"
	"github.com/byethan/komari/web/api"
)

func RegisterClient(c *gin.Context) {
	auth := c.GetHeader("Authorization")
	AutoDiscoveryKey, err := config.GetAs[string](config.AutoDiscoveryKeyKey, "")
	if err != nil {
		api.RespondError(c, 500, "Failed to get AutoDiscovery Key: "+err.Error())
		return
	}
	if len(AutoDiscoveryKey) < 12 || "Bearer "+AutoDiscoveryKey != auth {
		api.RespondError(c, 403, "Invalid AutoDiscovery Key")
		return
	}
	name := c.Query("name")
	if name == "" {
		name = utils.GenerateRandomString(8)
	}
	name = "Auto-" + name
	uuid, token, err := clients.CreateClientWithName(name)
	if err != nil {
		api.RespondError(c, 500, "Failed to create client: "+err.Error())
		return
	}
	auditlog.Log(c.ClientIP(), "", "Auto-registered client: "+auditlog.FormatClient(name, uuid), "info")
	api.RespondSuccess(c, gin.H{"uuid": uuid, "token": token})
}
