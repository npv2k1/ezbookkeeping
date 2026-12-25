package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/mcp"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/validators"
)

func TestGetMCPFullAccessToolDefinitions_CoverAllFullAccessToolTypes(t *testing.T) {
	definitions := getMCPFullAccessToolDefinitions()
	names := make(map[string]bool)
	toolTypes := make(map[core.MCPToolType]bool)

	for _, definition := range definitions {
		assert.True(t, definition.ToolType.IsFullAccessTool(), definition.Name)
		assert.False(t, toolTypes[definition.ToolType], "duplicated tool type of %s", definition.Name)
		assert.False(t, names[definition.Name], "duplicated tool name %s", definition.Name)
		assert.NotNil(t, definition.Handler, definition.Name)
		assert.NotEmpty(t, definition.Description, definition.Name)

		toolTypes[definition.ToolType] = true
		names[definition.Name] = true
	}

	for toolType := core.MCP_TOOL_LEGACY_MAX_TYPE_VALUE + 1; toolType <= core.MCP_TOOL_MAX_TYPE_VALUE; toolType++ {
		assert.True(t, toolTypes[toolType], "tool type %d has no definition", toolType)
	}
}

func TestGetMCPFullAccessToolDefinitions_DestructiveToolsRequireConfirm(t *testing.T) {
	for _, definition := range getMCPFullAccessToolDefinitions() {
		if len(definition.Name) > 7 && definition.Name[:7] == "delete_" {
			assert.True(t, definition.RequireConfirm, definition.Name)
		}
	}
}

func TestGetMCPFullAccessToolDefinitions_ReadToolsAreReadOnly(t *testing.T) {
	for _, definition := range getMCPFullAccessToolDefinitions() {
		if definition.HttpMethod == "GET" {
			assert.Equal(t, mcp.MCP_TOOL_DATA_OPERATION_READ_ONLY, definition.DataOperationType, definition.Name)
		} else {
			assert.NotEqual(t, mcp.MCP_TOOL_DATA_OPERATION_READ_ONLY, definition.DataOperationType, definition.Name)
		}
	}
}

func TestInitializeMCPHandlers_WithFullAccessTools(t *testing.T) {
	previousContainer := mcp.Container
	t.Cleanup(func() {
		mcp.Container = previousContainer
	})

	err := mcp.InitializeMCPHandlers(&settings.Config{}, GetMCPFullAccessToolHandlers()...)
	assert.Nil(t, err)
	assert.Len(t, mcp.Container.GetMCPTools(), int(core.MCP_TOOL_LEGACY_MAX_TYPE_VALUE))

	err = mcp.InitializeMCPHandlers(&settings.Config{EnableMCPFullAccessTools: true}, GetMCPFullAccessToolHandlers()...)
	assert.Nil(t, err)
	assert.Len(t, mcp.Container.GetMCPTools(), int(core.MCP_TOOL_MAX_TYPE_VALUE))

	var allTools int64

	for _, tool := range mcp.Container.GetMCPTools() {
		bit := int64(1) << (tool.ToolType - 1)
		assert.Equal(t, int64(0), allTools&bit)
		allTools |= bit

		assert.NotNil(t, tool.InputSchema, tool.Name)
		assert.Equal(t, "object", tool.InputSchema.Type, tool.Name)

		if tool.ToolType.IsFullAccessTool() && !tool.Annotations.ReadOnlyHint {
			assert.Equal(t, tool.Annotations.DestructiveHint, tool.Name[:7] != "create_" && tool.Name != "add_transactions_batch", tool.Name)
		}
	}

	assert.Equal(t, core.MCPAllTools, allTools)
}

func TestTokensApiGetMCPToolsMask_FullAccessTools(t *testing.T) {
	previousContainer := mcp.Container
	t.Cleanup(func() {
		mcp.Container = previousContainer
	})

	tokensApi := &TokensApi{}

	err := mcp.InitializeMCPHandlers(&settings.Config{}, GetMCPFullAccessToolHandlers()...)
	assert.Nil(t, err)

	_, err = tokensApi.getMCPToolsMask(nil, []string{"update_transaction"})
	assert.NotNil(t, err)

	err = mcp.InitializeMCPHandlers(&settings.Config{EnableMCPFullAccessTools: true}, GetMCPFullAccessToolHandlers()...)
	assert.Nil(t, err)

	mask, err := tokensApi.getMCPToolsMask(nil, []string{"update_transaction", "query_transactions"})
	assert.Nil(t, err)
	assert.True(t, core.MCP_TOOL_TYPE_UPDATE_TRANSACTION.IsEnabled(mask))
	assert.True(t, core.MCP_TOOL_TYPE_QUERY_TRANSACTIONS.IsEnabled(mask))
	assert.False(t, core.MCP_TOOL_TYPE_DELETE_ACCOUNT.IsEnabled(mask))
}

func TestInvokeMCPApiHandler_RealHandlerValidatesRequest(t *testing.T) {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("validTransactionAmount", validators.ValidTransactionAmount)
	}

	gin.SetMode(gin.TestMode)
	ginContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginContext.Request = httptest.NewRequest(http.MethodPost, "/mcp", nil)
	context := core.WrapWebContext(ginContext, nil)

	result, err := mcp.InvokeMCPApiHandler(context, http.MethodPost, map[string]any{"id": "1"}, "", Transactions.TransactionModifyHandler)
	assert.Nil(t, result)
	assert.NotNil(t, err)
	assert.True(t, errors.Is(err, errs.ErrIncompleteOrIncorrectSubmission) || err.Code() == errs.ErrIncompleteOrIncorrectSubmission.Code())

	result, err = mcp.InvokeMCPApiHandler(context, http.MethodGet, map[string]any{}, "", Transactions.TransactionGetHandler)
	assert.Nil(t, result)
	assert.NotNil(t, err)
	assert.Equal(t, errs.ErrIncompleteOrIncorrectSubmission.Code(), err.Code())

	result, err = mcp.InvokeMCPApiHandler(context, http.MethodPost, map[string]any{}, "", mcpBatchDeleteTransactionsHandler)
	assert.Nil(t, result)
	assert.NotNil(t, err)
}
