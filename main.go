package main

// GGCode gRPC Plugin Demo (Go)
//
// This plugin provides two tools:
//   - timestamp: Returns the current time in various formats
//   - uuid: Generates a UUID v4
//
// Prerequisites:
//   go install github.com/topcheer/ggcode/sdk/plugin@latest
//
// Build:
//   go build -o ggcode-plugin-demo .
//
// Install:
//   ggcode plugin install time-uuid-tools ./ggcode-plugin-demo

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	ggcodeplugin "github.com/topcheer/ggcode/sdk/plugin"
)

type demoPlugin struct{}

func (p *demoPlugin) ListTools() []ggcodeplugin.ToolSpec {
	return []ggcodeplugin.ToolSpec{
		{
			Name:        "timestamp",
			Description: "Get the current timestamp in multiple formats (ISO8601, Unix, RFC1123)",
			Parameters: json.RawMessage(`{
				"type": "object",
				"properties": {
					"timezone": {
						"type": "string",
						"description": "IANA timezone (e.g. America/New_York). Defaults to UTC."
					}
				}
			}`),
			Categories: []string{"time", "utility"},
		},
		{
			Name:        "uuid",
			Description: "Generate a random UUID v4",
			Parameters: json.RawMessage(`{
				"type": "object",
				"properties": {
					"uppercase": {
						"type": "boolean",
						"description": "Return the UUID in uppercase",
						"default": false
					}
				}
			}`),
			Categories: []string{"utility", "id"},
		},
	}
}

func (p *demoPlugin) Execute(toolName string, input json.RawMessage, ctx ggcodeplugin.Context) (*ggcodeplugin.Result, error) {
	switch toolName {
	case "timestamp":
		return p.executeTimestamp(input)
	case "uuid":
		return p.executeUUID(input)
	default:
		return &ggcodeplugin.Result{
			Content: fmt.Sprintf("unknown tool: %s", toolName),
			IsError: true,
		}, nil
	}
}

func (p *demoPlugin) executeTimestamp(input json.RawMessage) (*ggcodeplugin.Result, error) {
	var args struct {
		Timezone string `json:"timezone"`
	}
	_ = json.Unmarshal(input, &args)

	loc, err := time.LoadLocation(args.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)

	result := fmt.Sprintf("ISO8601:  %s\nUnix:     %d\nRFC1123:  %s\nDate:     %s\nTime:     %s\nTZ:       %s",
		now.Format(time.RFC3339),
		now.Unix(),
		now.Format(time.RFC1123),
		now.Format("2006-01-02"),
		now.Format("15:04:05"),
		now.Location().String(),
	)

	return &ggcodeplugin.Result{Content: result}, nil
}

func (p *demoPlugin) executeUUID(input json.RawMessage) (*ggcodeplugin.Result, error) {
	var args struct {
		Uppercase bool `json:"uppercase"`
	}
	_ = json.Unmarshal(input, &args)

	id := uuid.New().String()
	if args.Uppercase {
		id = strings.ToUpper(id)
	}

	return &ggcodeplugin.Result{Content: id}, nil
}

func (p *demoPlugin) Shutdown() {}

func main() {
	ggcodeplugin.Serve(&demoPlugin{})
}
