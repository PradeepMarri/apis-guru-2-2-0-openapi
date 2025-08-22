package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/apis-guru/mcp-server/config"
	"github.com/apis-guru/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func GetserviceapiHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		providerVal, ok := args["provider"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: provider"), nil
		}
		provider, ok := providerVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: provider"), nil
		}
		serviceVal, ok := args["service"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: service"), nil
		}
		service, ok := serviceVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: service"), nil
		}
		apiVal, ok := args["api"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: api"), nil
		}
		api, ok := apiVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: api"), nil
		}
		url := fmt.Sprintf("%s/specs/%s/%s/%s.json", cfg.BaseURL, provider, service, api)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// No authentication required for this endpoint
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.API
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateGetserviceapiTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_specs_provider_service_api_json",
		mcp.WithDescription("Retrieve one version of a particular API with a serviceName."),
		mcp.WithString("provider", mcp.Required(), mcp.Description("")),
		mcp.WithString("service", mcp.Required(), mcp.Description("")),
		mcp.WithString("api", mcp.Required(), mcp.Description("")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetserviceapiHandler(cfg),
	}
}
