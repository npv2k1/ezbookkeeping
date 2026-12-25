package mcp

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

type testBridgeNestedRequest struct {
	Name string `json:"name" binding:"required"`
}

type testBridgeEmbeddedRequest struct {
	StartYearMonth string `form:"start_year_month"`
}

type testBridgePostRequest struct {
	Id       int64                      `json:"id,string" binding:"required,min=1"`
	Amount   int64                      `json:"amount"`
	Hidden   bool                       `json:"hidden"`
	TagIds   []string                   `json:"tagIds,string"`
	Children []*testBridgeNestedRequest `json:"children"`
	Ignored  string                     `json:"-"`
}

type testBridgeGetRequest struct {
	testBridgeEmbeddedRequest
	Id    int64 `form:"id,string" binding:"required,min=1"`
	Count int32 `form:"count" binding:"min=1,max=50"`
}

func newTestBridgeContext(t *testing.T) *core.WebContext {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ginContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginContext.Request = httptest.NewRequest(http.MethodPost, "/mcp", nil)

	return core.WrapWebContext(ginContext, nil)
}

func newTestBridgeHandler(definition *MCPApiBridgeToolDefinition) *mcpApiBridgeToolHandler {
	return NewMCPApiBridgeToolHandler(definition).(*mcpApiBridgeToolHandler)
}

func TestMCPApiBridgeToolHandler_PostBodyIsForwarded(t *testing.T) {
	var receivedBody map[string]any
	var receivedMethod string

	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:          core.MCP_TOOL_TYPE_UPDATE_TRANSACTION,
		Name:              "update_transaction",
		HttpMethod:        http.MethodPost,
		RequestType:       reflect.TypeOf(testBridgePostRequest{}),
		DataOperationType: MCP_TOOL_DATA_OPERATION_MODIFY,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			receivedMethod = c.Request.Method
			body, _ := io.ReadAll(c.Request.Body)
			_ = json.Unmarshal(body, &receivedBody)
			return map[string]any{"ok": true}, nil
		},
	})

	structured, contents, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "update_transaction",
		Arguments: []byte(`{"id":"123","amount":1234,"timezone":"Asia/Ho_Chi_Minh"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)

	assert.Nil(t, err)
	assert.Equal(t, http.MethodPost, receivedMethod)
	assert.Equal(t, "123", receivedBody["id"])
	assert.Equal(t, float64(1234), receivedBody["amount"])
	_, timezoneForwarded := receivedBody["timezone"]
	assert.False(t, timezoneForwarded)
	assert.Equal(t, true, structured.(map[string]any)["executed"])
	assert.Len(t, contents, 1)
}

func TestMCPApiBridgeToolHandler_GetArgumentsAreQuery(t *testing.T) {
	var receivedQuery map[string][]string
	var receivedTimezone string

	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:          core.MCP_TOOL_TYPE_GET_TRANSACTION,
		Name:              "get_transaction",
		HttpMethod:        http.MethodGet,
		RequestType:       reflect.TypeOf(testBridgeGetRequest{}),
		DataOperationType: MCP_TOOL_DATA_OPERATION_READ_ONLY,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			receivedQuery = c.Request.URL.Query()
			receivedTimezone = c.GetHeader(core.ClientTimezoneNameHeaderName)
			return "ok", nil
		},
	})

	_, _, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "get_transaction",
		Arguments: []byte(`{"id":"42","count":10,"with_notes":true,"account_ids":["1","2"],"timezone":"Asia/Ho_Chi_Minh"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)

	assert.Nil(t, err)
	assert.Equal(t, []string{"42"}, receivedQuery["id"])
	assert.Equal(t, []string{"10"}, receivedQuery["count"])
	assert.Equal(t, []string{"true"}, receivedQuery["with_notes"])
	assert.Equal(t, []string{"1,2"}, receivedQuery["account_ids"])
	assert.Equal(t, "Asia/Ho_Chi_Minh", receivedTimezone)
}

func TestMCPApiBridgeToolHandler_DefaultTimezoneOffset(t *testing.T) {
	var receivedOffset string

	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_GET_TRANSACTION,
		Name:       "get_transaction",
		HttpMethod: http.MethodGet,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			receivedOffset = c.GetHeader(core.ClientTimezoneOffsetHeaderName)
			_, err := c.GetClientTimezone()
			assert.Nil(t, err)
			return "ok", nil
		},
	})

	_, _, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{Name: "get_transaction"}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	_, parseErr := strconv.Atoi(receivedOffset)
	assert.Nil(t, parseErr)
}

func TestMCPApiBridgeToolHandler_InvalidTimezone(t *testing.T) {
	called := false
	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_GET_TRANSACTION,
		Name:       "get_transaction",
		HttpMethod: http.MethodGet,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			called = true
			return "ok", nil
		},
	})

	_, _, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "get_transaction",
		Arguments: []byte(`{"timezone":"Not/AZone"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)

	assert.Equal(t, errs.ErrClientTimezoneOffsetInvalid, err)
	assert.False(t, called)
}

func TestMCPApiBridgeToolHandler_RequireConfirm(t *testing.T) {
	calledCount := 0
	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:          core.MCP_TOOL_TYPE_DELETE_ACCOUNT,
		Name:              "delete_account",
		HttpMethod:        http.MethodPost,
		DataOperationType: MCP_TOOL_DATA_OPERATION_MODIFY,
		RequireConfirm:    true,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			calledCount++
			body, _ := io.ReadAll(c.Request.Body)
			assert.NotContains(t, string(body), "confirm")
			return true, nil
		},
	})

	structured, _, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "delete_account",
		Arguments: []byte(`{"id":"1"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	assert.Equal(t, 0, calledCount)
	assert.Equal(t, false, structured.(map[string]any)["executed"])

	structured, _, err = handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "delete_account",
		Arguments: []byte(`{"id":"1","confirm":false}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	assert.Equal(t, 0, calledCount)
	assert.Equal(t, false, structured.(map[string]any)["executed"])

	_, _, err = handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "delete_account",
		Arguments: []byte(`{"id":"1","confirm":"yes"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Equal(t, errs.ErrIncompleteOrIncorrectSubmission, err)
	assert.Equal(t, 0, calledCount)

	structured, _, err = handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "delete_account",
		Arguments: []byte(`{"id":"1","confirm":true}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	assert.Equal(t, 1, calledCount)
	assert.Equal(t, true, structured.(map[string]any)["executed"])
}

func TestMCPApiBridgeToolHandler_BatchLimit(t *testing.T) {
	called := false
	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:          core.MCP_TOOL_TYPE_BATCH_CLEAR_TRANSACTIONS_TAGS,
		Name:              "batch_clear_transactions_tags",
		HttpMethod:        http.MethodPost,
		DataOperationType: MCP_TOOL_DATA_OPERATION_MODIFY,
		BatchFields:       []string{"transactionIds"},
		MaxBatchItems:     2,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			called = true
			return true, nil
		},
	})

	_, _, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "batch_clear_transactions_tags",
		Arguments: []byte(`{"transactionIds":["1","2","3"]}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.NotNil(t, err)
	assert.False(t, called)

	_, _, err = handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "batch_clear_transactions_tags",
		Arguments: []byte(`{"transactionIds":"1"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Equal(t, errs.ErrIncompleteOrIncorrectSubmission, err)
	assert.False(t, called)

	_, _, err = handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "batch_clear_transactions_tags",
		Arguments: []byte(`{"transactionIds":["1","2"]}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	assert.True(t, called)
}

func TestMCPApiBridgeToolHandler_ApiErrorIsReturned(t *testing.T) {
	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_UPDATE_TRANSACTION,
		Name:       "update_transaction",
		HttpMethod: http.MethodPost,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			return nil, errs.ErrTransactionNotFound
		},
	})

	actual, _, err := handler.Handle(newTestBridgeContext(t), &MCPCallToolRequest{
		Name:      "update_transaction",
		Arguments: []byte(`{"id":"1"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, actual)
	assert.Equal(t, errs.ErrTransactionNotFound, err)
}

func TestMCPApiBridgeToolHandler_OriginalRequestIsNotChanged(t *testing.T) {
	context := newTestBridgeContext(t)
	originalRequest := context.Request

	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_UPDATE_TRANSACTION,
		Name:       "update_transaction",
		HttpMethod: http.MethodPost,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			assert.NotSame(t, originalRequest, c.Request)
			return true, nil
		},
	})

	_, _, err := handler.Handle(context, &MCPCallToolRequest{
		Name:      "update_transaction",
		Arguments: []byte(`{"id":"1"}`),
	}, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	assert.Same(t, originalRequest, context.Request)
	assert.Equal(t, "", context.Request.Header.Get(core.ClientTimezoneOffsetHeaderName))
}

func TestBuildMCPInputSchemaFromRequestType_JsonTags(t *testing.T) {
	schema := BuildMCPInputSchemaFromRequestType(reflect.TypeOf(&testBridgePostRequest{}), false)

	assert.Equal(t, "object", schema.Type)
	assert.Equal(t, []string{"id"}, schema.Required)

	id, _ := schema.Properties.Get("id")
	assert.Equal(t, "string", id.Type)
	amount, _ := schema.Properties.Get("amount")
	assert.Equal(t, "integer", amount.Type)
	hidden, _ := schema.Properties.Get("hidden")
	assert.Equal(t, "boolean", hidden.Type)
	tagIds, _ := schema.Properties.Get("tagIds")
	assert.Equal(t, "array", tagIds.Type)
	assert.Equal(t, "string", tagIds.Items.Type)
	children, _ := schema.Properties.Get("children")
	assert.Equal(t, "array", children.Type)
	assert.Equal(t, "object", children.Items.Type)
	assert.Equal(t, []string{"name"}, children.Items.Required)

	_, exists := schema.Properties.Get("Ignored")
	assert.False(t, exists)
	_, exists = schema.Properties.Get("-")
	assert.False(t, exists)
}

func TestBuildMCPInputSchemaFromRequestType_FormTagsAndEmbeddedStruct(t *testing.T) {
	schema := BuildMCPInputSchemaFromRequestType(reflect.TypeOf(testBridgeGetRequest{}), true)

	assert.Equal(t, []string{"id"}, schema.Required)
	id, _ := schema.Properties.Get("id")
	assert.Equal(t, "string", id.Type)
	count, _ := schema.Properties.Get("count")
	assert.Equal(t, "integer", count.Type)
	_, exists := schema.Properties.Get("start_year_month")
	assert.True(t, exists)
}

func TestMCPApiBridgeToolHandler_InputSchemaHasMetaArguments(t *testing.T) {
	handler := newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:       core.MCP_TOOL_TYPE_DELETE_ACCOUNT,
		Name:           "delete_account",
		HttpMethod:     http.MethodPost,
		RequestType:    reflect.TypeOf(testBridgePostRequest{}),
		RequireConfirm: true,
	})

	_, exists := handler.InputSchema().Properties.Get("confirm")
	assert.True(t, exists)
	_, exists = handler.InputSchema().Properties.Get("timezone")
	assert.True(t, exists)
	assert.Contains(t, handler.Description(), "confirm")

	handler = newTestBridgeHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_LIST_TRANSACTION_TAGS,
		Name:       "list_transaction_tags",
		HttpMethod: http.MethodGet,
	})

	_, exists = handler.InputSchema().Properties.Get("confirm")
	assert.False(t, exists)
	assert.Equal(t, "object", handler.InputSchema().Type)
}

func TestInitializeMCPHandlers_FullAccessTools(t *testing.T) {
	previousContainer := Container
	t.Cleanup(func() {
		Container = previousContainer
	})

	fullAccessTool := NewMCPApiBridgeToolHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_GET_TRANSACTION,
		Name:       "get_transaction",
		HttpMethod: http.MethodGet,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			return "ok", nil
		},
	})

	err := InitializeMCPHandlers(&settings.Config{}, fullAccessTool)
	assert.Nil(t, err)
	assert.Len(t, Container.GetMCPTools(), 8)

	err = InitializeMCPHandlers(&settings.Config{EnableMCPFullAccessTools: true}, fullAccessTool)
	assert.Nil(t, err)
	assert.Len(t, Container.GetMCPTools(), 9)
	assert.True(t, slices.ContainsFunc(Container.GetMCPTools(), func(tool *MCPTool) bool {
		return tool.Name == "get_transaction" && tool.InputSchema != nil
	}))

	invalidTool := NewMCPApiBridgeToolHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_ADD_TRANSACTION,
		Name:       "invalid_tool",
		HttpMethod: http.MethodGet,
	})

	err = InitializeMCPHandlers(&settings.Config{EnableMCPFullAccessTools: true}, invalidTool)
	assert.Equal(t, errs.ErrMCPToolNotEnabled, err)
}

func TestMCPContainerHandleTool_TokenWithoutContextCannotUseFullAccessTools(t *testing.T) {
	previousContainer := Container
	t.Cleanup(func() {
		Container = previousContainer
	})

	called := false
	fullAccessTool := NewMCPApiBridgeToolHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_GET_TRANSACTION,
		Name:       "get_transaction",
		HttpMethod: http.MethodGet,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			called = true
			return "ok", nil
		},
	})

	err := InitializeMCPHandlers(&settings.Config{EnableMCPFullAccessTools: true}, fullAccessTool)
	assert.Nil(t, err)

	context := newTestBridgeContext(t)
	request := &MCPCallToolRequest{Name: "get_transaction"}

	actual, err := Container.HandleTool(context, request, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, actual)
	assert.Equal(t, errs.ErrMCPToolNotEnabled, err)
	assert.False(t, called)

	bit := int64(1) << (core.MCP_TOOL_TYPE_GET_TRANSACTION - 1)
	context.SetTokenRecord(&models.TokenRecord{
		Context: `{"enabledTools":"` + strconv.FormatInt(bit, 10) + `"}`,
	})

	actual, err = Container.HandleTool(context, request, &models.User{Uid: 1}, &settings.Config{}, nil)
	assert.Nil(t, err)
	assert.NotNil(t, actual)
	assert.True(t, called)
}

func TestMCPContainerHandleTool_GrantFullAccessToolsToAllTokens(t *testing.T) {
	previousContainer := Container
	t.Cleanup(func() {
		Container = previousContainer
	})

	called := false
	fullAccessTool := NewMCPApiBridgeToolHandler(&MCPApiBridgeToolDefinition{
		ToolType:   core.MCP_TOOL_TYPE_GET_TRANSACTION,
		Name:       "get_transaction",
		HttpMethod: http.MethodGet,
		Handler: func(c *core.WebContext) (any, *errs.Error) {
			called = true
			return "ok", nil
		},
	})

	config := &settings.Config{EnableMCPFullAccessTools: true, GrantMCPFullAccessToolsToAllTokens: true}
	err := InitializeMCPHandlers(config, fullAccessTool)
	assert.Nil(t, err)

	request := &MCPCallToolRequest{Name: "get_transaction"}

	// token created before upgrading (no token context)
	actual, err := Container.HandleTool(newTestBridgeContext(t), request, &models.User{Uid: 1}, config, nil)
	assert.Nil(t, err)
	assert.NotNil(t, actual)
	assert.True(t, called)

	// token which only selected legacy tools
	called = false
	context := newTestBridgeContext(t)
	context.SetTokenRecord(&models.TokenRecord{
		Context: `{"enabledTools":"64"}`,
	})
	_, err = Container.HandleTool(context, request, &models.User{Uid: 1}, config, nil)
	assert.Nil(t, err)
	assert.True(t, called)

	// token which explicitly selected other full access tools
	called = false
	bit := int64(1) << (core.MCP_TOOL_TYPE_DELETE_ACCOUNT - 1)
	context.SetTokenRecord(&models.TokenRecord{
		Context: `{"enabledTools":"` + strconv.FormatInt(bit, 10) + `"}`,
	})
	_, err = Container.HandleTool(context, request, &models.User{Uid: 1}, config, nil)
	assert.Equal(t, errs.ErrMCPToolNotEnabled, err)
	assert.False(t, called)
}
