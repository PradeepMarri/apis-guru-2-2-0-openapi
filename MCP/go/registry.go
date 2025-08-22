package main

import (
	"github.com/apis-guru/mcp-server/config"
	"github.com/apis-guru/mcp-server/models"
	tools_apis "github.com/apis-guru/mcp-server/tools/apis"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_apis.CreateGetapiTool(cfg),
		tools_apis.CreateGetserviceapiTool(cfg),
		tools_apis.CreateGetproviderTool(cfg),
		tools_apis.CreateGetservicesTool(cfg),
		tools_apis.CreateListapisTool(cfg),
		tools_apis.CreateGetmetricsTool(cfg),
		tools_apis.CreateGetprovidersTool(cfg),
	}
}
