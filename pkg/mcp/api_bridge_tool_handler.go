package mcp

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/invopop/jsonschema"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

const (
	mcpApiBridgeConfirmArgumentName  = "confirm"
	mcpApiBridgeTimezoneArgumentName = "timezone"

	// MCPApiBridgeDefaultMaxBatchItems is the default max count of items in one batch operation
	MCPApiBridgeDefaultMaxBatchItems = 50
)

// MCPApiHandlerFunc represents an existing web api handler which the full access tools reuse
type MCPApiHandlerFunc func(*core.WebContext) (any, *errs.Error)

// MCPApiBridgeToolDefinition defines a full access MCP tool which reuses an existing web api handler,
// so that all the validations and business logic are exactly the same as the web user interface
type MCPApiBridgeToolDefinition struct {
	ToolType          core.MCPToolType
	Name              string
	Description       string
	HttpMethod        string // http.MethodGet (parameters are passed as query string) or http.MethodPost (parameters are passed as json body)
	RequestType       reflect.Type
	DataOperationType MCPToolDataOperationType
	Idempotent        bool
	RequireConfirm    bool     // the tool only executes when argument "confirm" is true, otherwise it returns a preview
	BatchFields       []string // json array fields which are limited by MaxBatchItems
	MaxBatchItems     int
	Handler           MCPApiHandlerFunc
}

type mcpApiBridgeToolHandler struct {
	definition  *MCPApiBridgeToolDefinition
	inputSchema *jsonschema.Schema
}

// NewMCPApiBridgeToolHandler returns a new MCP tool handler which reuses an existing web api handler
func NewMCPApiBridgeToolHandler(definition *MCPApiBridgeToolDefinition) MCPToolHandler[MCPTextContent] {
	handler := &mcpApiBridgeToolHandler{
		definition: definition,
	}

	handler.inputSchema = handler.buildInputSchema()

	return handler
}

// ToolType returns the MCP tool type
func (h *mcpApiBridgeToolHandler) ToolType() core.MCPToolType {
	return h.definition.ToolType
}

// Name returns the name of the MCP tool
func (h *mcpApiBridgeToolHandler) Name() string {
	return h.definition.Name
}

// Description returns the description of the MCP tool
func (h *mcpApiBridgeToolHandler) Description() string {
	description := h.definition.Description

	if h.definition.RequireConfirm {
		description += " This operation cannot be undone from the user interface, it only executes when \"confirm\" is true, otherwise only a preview of the request is returned."
	}

	return description
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpApiBridgeToolHandler) DataOperationType() MCPToolDataOperationType {
	return h.definition.DataOperationType
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpApiBridgeToolHandler) IsIdempotent() bool {
	return h.definition.Idempotent
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpApiBridgeToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpApiBridgeToolHandler) InputType() reflect.Type {
	return h.definition.RequestType
}

// OutputType returns the output type for the MCP tool response
func (h *mcpApiBridgeToolHandler) OutputType() reflect.Type {
	return nil
}

// InputSchema returns the json schema of the tool arguments
func (h *mcpApiBridgeToolHandler) InputSchema() *jsonschema.Schema {
	return h.inputSchema
}

// Handle processes the MCP call tool request and returns the response
func (h *mcpApiBridgeToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	arguments := make(map[string]any)

	if len(callToolReq.Arguments) > 0 {
		if err := json.Unmarshal(callToolReq.Arguments, &arguments); err != nil {
			return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
		}
	}

	confirmed, timezoneName, err := h.extractMetaArguments(arguments)

	if err != nil {
		return nil, nil, err
	}

	if err := h.checkBatchLimits(arguments); err != nil {
		return nil, nil, err
	}

	if h.definition.RequireConfirm && !confirmed {
		log.Infof(c, "[api_bridge_tool_handler.Handle] user \"uid:%d\" previewed tool \"%s\" without confirmation", user.Uid, h.definition.Name)
		return h.createResponse(map[string]any{
			"executed":  false,
			"message":   "Nothing has been changed. Call this tool again with \"confirm\": true to execute this operation.",
			"arguments": arguments,
		})
	}

	result, apiErr := InvokeMCPApiHandler(c, h.definition.HttpMethod, arguments, timezoneName, h.definition.Handler)

	if apiErr != nil {
		log.Warnf(c, "[api_bridge_tool_handler.Handle] user \"uid:%d\" failed to execute tool \"%s\", because %s", user.Uid, h.definition.Name, apiErr.Error())
		return nil, nil, apiErr
	}

	if h.definition.DataOperationType != MCP_TOOL_DATA_OPERATION_READ_ONLY {
		log.Infof(c, "[api_bridge_tool_handler.Handle] user \"uid:%d\" has executed tool \"%s\" with arguments %s", user.Uid, h.definition.Name, string(callToolReq.Arguments))
	}

	return h.createResponse(map[string]any{
		"executed": true,
		"result":   result,
	})
}

func (h *mcpApiBridgeToolHandler) extractMetaArguments(arguments map[string]any) (bool, string, error) {
	confirmed := false
	timezoneName := ""

	if value, exists := arguments[mcpApiBridgeConfirmArgumentName]; exists {
		boolValue, ok := value.(bool)

		if !ok {
			return false, "", errs.ErrIncompleteOrIncorrectSubmission
		}

		confirmed = boolValue
		delete(arguments, mcpApiBridgeConfirmArgumentName)
	}

	if value, exists := arguments[mcpApiBridgeTimezoneArgumentName]; exists {
		stringValue, ok := value.(string)

		if !ok {
			return false, "", errs.ErrIncompleteOrIncorrectSubmission
		}

		if stringValue != "" {
			if _, err := time.LoadLocation(stringValue); err != nil {
				return false, "", errs.ErrClientTimezoneOffsetInvalid
			}
		}

		timezoneName = stringValue
		delete(arguments, mcpApiBridgeTimezoneArgumentName)
	}

	return confirmed, timezoneName, nil
}

func (h *mcpApiBridgeToolHandler) checkBatchLimits(arguments map[string]any) error {
	maxItems := h.definition.MaxBatchItems

	if maxItems <= 0 {
		maxItems = MCPApiBridgeDefaultMaxBatchItems
	}

	for _, field := range h.definition.BatchFields {
		value, exists := arguments[field]

		if !exists {
			continue
		}

		items, ok := value.([]any)

		if !ok {
			return errs.ErrIncompleteOrIncorrectSubmission
		}

		if len(items) > maxItems {
			return errs.NewIncompleteOrIncorrectSubmissionError(fmt.Errorf("field \"%s\" contains %d items, which exceeds the limit of %d items", field, len(items), maxItems))
		}
	}

	return nil
}

func (h *mcpApiBridgeToolHandler) createResponse(response map[string]any) (any, []*MCPTextContent, error) {
	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{
		NewMCPTextContent(string(content)),
	}, nil
}

func (h *mcpApiBridgeToolHandler) buildInputSchema() *jsonschema.Schema {
	var schema *jsonschema.Schema

	if h.definition.RequestType != nil {
		schema = BuildMCPInputSchemaFromRequestType(h.definition.RequestType, h.definition.HttpMethod == http.MethodGet)
	} else {
		schema = &jsonschema.Schema{
			Type: "object",
		}
	}

	if schema.Properties == nil {
		schema.Properties = jsonschema.NewProperties()
	}

	if h.definition.RequireConfirm {
		schema.Properties.Set(mcpApiBridgeConfirmArgumentName, &jsonschema.Schema{
			Type:        "boolean",
			Description: "Set to true to execute this operation, otherwise only a preview is returned",
		})
	}

	schema.Properties.Set(mcpApiBridgeTimezoneArgumentName, &jsonschema.Schema{
		Type:        "string",
		Description: "IANA timezone name of the client (e.g. Asia/Ho_Chi_Minh), used by the operations which depend on client timezone (optional, default is the timezone of the server)",
	})

	return schema
}

// InvokeMCPApiHandler invokes the existing web api handler with the given arguments in a copied web context of current mcp request
func InvokeMCPApiHandler(c *core.WebContext, httpMethod string, arguments map[string]any, timezoneName string, handler MCPApiHandlerFunc) (any, *errs.Error) {
	request, err := buildMCPApiRequest(c.Request, httpMethod, arguments, timezoneName)

	if err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	ginContext := c.Context.Copy()
	ginContext.Request = request

	return handler(core.WrapWebContextWithTrustedProxiesOf(ginContext, c))
}

func buildMCPApiRequest(originalRequest *http.Request, httpMethod string, arguments map[string]any, timezoneName string) (*http.Request, error) {
	var request *http.Request

	if originalRequest != nil {
		request = originalRequest.Clone(originalRequest.Context())
	} else {
		request = &http.Request{
			Header: make(http.Header),
		}
	}

	request.Method = httpMethod

	if request.URL == nil {
		request.URL = &url.URL{}
	} else {
		copiedUrl := *request.URL
		request.URL = &copiedUrl
	}

	if httpMethod == http.MethodGet {
		query, err := convertArgumentsToQuery(arguments)

		if err != nil {
			return nil, err
		}

		request.URL.RawQuery = query.Encode()
		request.Body = http.NoBody
		request.ContentLength = 0
	} else {
		body, err := json.Marshal(arguments)

		if err != nil {
			return nil, err
		}

		request.URL.RawQuery = ""
		request.Body = io.NopCloser(bytes.NewReader(body))
		request.ContentLength = int64(len(body))
		request.Header.Set("Content-Type", "application/json")
	}

	if timezoneName == "" && request.Header.Get(core.ClientTimezoneNameHeaderName) == "" && request.Header.Get(core.ClientTimezoneOffsetHeaderName) == "" {
		_, offset := time.Now().Zone()
		request.Header.Set(core.ClientTimezoneOffsetHeaderName, fmt.Sprintf("%d", offset/60))
	} else if timezoneName != "" {
		request.Header.Set(core.ClientTimezoneNameHeaderName, timezoneName)
	}

	return request, nil
}

func convertArgumentsToQuery(arguments map[string]any) (url.Values, error) {
	query := make(url.Values)
	keys := make([]string, 0, len(arguments))

	for key := range arguments {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	for _, key := range keys {
		value := arguments[key]

		switch typedValue := value.(type) {
		case nil:
			continue
		case []any:
			items := make([]string, 0, len(typedValue))

			for _, item := range typedValue {
				itemValue, err := convertScalarToQueryValue(item)

				if err != nil {
					return nil, fmt.Errorf("invalid value of argument \"%s\": %w", key, err)
				}

				items = append(items, itemValue)
			}

			query.Set(key, strings.Join(items, ","))
		default:
			itemValue, err := convertScalarToQueryValue(typedValue)

			if err != nil {
				return nil, fmt.Errorf("invalid value of argument \"%s\": %w", key, err)
			}

			query.Set(key, itemValue)
		}
	}

	return query, nil
}

func convertScalarToQueryValue(value any) (string, error) {
	switch typedValue := value.(type) {
	case string:
		return typedValue, nil
	case bool:
		if typedValue {
			return "true", nil
		}

		return "false", nil
	case float64:
		if typedValue == float64(int64(typedValue)) {
			return fmt.Sprintf("%d", int64(typedValue)), nil
		}

		return fmt.Sprintf("%v", typedValue), nil
	case int64:
		return fmt.Sprintf("%d", typedValue), nil
	case int:
		return fmt.Sprintf("%d", typedValue), nil
	default:
		return "", fmt.Errorf("unsupported value type %T", value)
	}
}
