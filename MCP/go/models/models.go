package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// Metrics represents the Metrics schema from the OpenAPI specification
type Metrics struct {
	Fixedpct int `json:"fixedPct,omitempty"` // Percentage of all APIs where auto fixes have been applied
	Fixes int `json:"fixes,omitempty"` // Total number of fixes applied across all APIs
	Issues int `json:"issues,omitempty"` // Open GitHub issues on our main repo
	Numproviders int `json:"numProviders,omitempty"` // Number of API providers in directory
	Unofficial int `json:"unofficial,omitempty"` // Number of unofficial APIs
	Datasets []interface{} `json:"datasets,omitempty"` // Data used for charting etc
	Invalid int `json:"invalid,omitempty"` // Number of newly invalid APIs
	Stars int `json:"stars,omitempty"` // GitHub stars for our main repo
	Unreachable int `json:"unreachable,omitempty"` // Number of unreachable (4XX,5XX status) APIs
	Numapis int `json:"numAPIs"` // Number of unique APIs
	Numdrivers int `json:"numDrivers,omitempty"` // Number of methods of API retrieval
	Numendpoints int `json:"numEndpoints"` // Total number of endpoints inside all definitions
	Numspecs int `json:"numSpecs"` // Number of API definitions including different versions of the same API
	Thisweek map[string]interface{} `json:"thisWeek,omitempty"` // Summary totals for the last 7 days
}

// API represents the API schema from the OpenAPI specification
type API struct {
	Preferred string `json:"preferred"` // Recommended version
	Versions map[string]interface{} `json:"versions"` // List of supported versions of the API
	Added string `json:"added"` // Timestamp when the API was first added to the directory
}

// APIs represents the APIs schema from the OpenAPI specification
type APIs struct {
}

// ApiVersion represents the ApiVersion schema from the OpenAPI specification
type ApiVersion struct {
	Externaldocs map[string]interface{} `json:"externalDocs,omitempty"` // Copy of `externalDocs` section from OpenAPI definition
	Info map[string]interface{} `json:"info"` // Copy of `info` section from OpenAPI definition
	Link string `json:"link,omitempty"` // Link to the individual API entry for this API
	Openapiver string `json:"openapiVer"` // The value of the `openapi` or `swagger` property of the source definition
	Swaggerurl string `json:"swaggerUrl"` // URL to OpenAPI definition in JSON format
	Swaggeryamlurl string `json:"swaggerYamlUrl"` // URL to OpenAPI definition in YAML format
	Updated string `json:"updated"` // Timestamp when the version was updated
	Added string `json:"added"` // Timestamp when the version was added
}
