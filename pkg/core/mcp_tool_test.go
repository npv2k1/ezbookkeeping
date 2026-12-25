package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMCPToolTypeIsEnabled(t *testing.T) {
	assert.True(t, MCP_TOOL_TYPE_ADD_TRANSACTION.IsEnabled(MCPAllTools))
	assert.True(t, MCP_TOOL_TYPE_QUERY_LATEST_EXCHANGE_RATES.IsEnabled(MCPAllTools))
	assert.False(t, MCP_TOOL_TYPE_ADD_TRANSACTION.IsEnabled(0))

	assert.True(t, MCP_TOOL_TYPE_ADD_TRANSACTION.IsEnabled(65))
	assert.False(t, MCP_TOOL_TYPE_QUERY_TRANSACTIONS.IsEnabled(65))
	assert.True(t, MCP_TOOL_TYPE_QUERY_LATEST_EXCHANGE_RATES.IsEnabled(17))
	assert.True(t, MCP_TOOL_TYPE_QUERY_ALL_TRANSACTION_TAGS.IsEnabled(127))
}

func TestMCPToolTypeIsEnabled_InvalidMask(t *testing.T) {
	assert.False(t, MCP_TOOL_TYPE_ADD_TRANSACTION.IsEnabled(-1))
}

func TestMCPToolTypeIsEnabled_InvalidToolType(t *testing.T) {
	assert.False(t, MCPToolType(0).IsEnabled(MCPAllTools))
	assert.False(t, MCPToolType(4503599627370496).IsEnabled(MCPAllTools))
}

func TestMCPToolTypeIsEnabled_HighBit(t *testing.T) {
	assert.True(t, MCPToolType(63).IsEnabled(4611686018427387904))
}

func TestMCPLegacyToolsMask(t *testing.T) {
	assert.Equal(t, int64(255), MCPLegacyTools)
	assert.True(t, MCP_TOOL_TYPE_DELETE_TRANSACTION.IsEnabled(MCPLegacyTools))
	assert.False(t, MCP_TOOL_TYPE_GET_TRANSACTION.IsEnabled(MCPLegacyTools))
	assert.False(t, MCP_TOOL_TYPE_DELETE_CUSTOM_EXCHANGE_RATE.IsEnabled(MCPLegacyTools))
	assert.True(t, MCP_TOOL_TYPE_DELETE_CUSTOM_EXCHANGE_RATE.IsEnabled(MCPAllTools))
	assert.True(t, MCPAllTools > 0)
	assert.LessOrEqual(t, int64(MCP_TOOL_MAX_TYPE_VALUE), int64(62))
}

func TestMCPToolTypeIsFullAccessTool(t *testing.T) {
	assert.False(t, MCP_TOOL_TYPE_ADD_TRANSACTION.IsFullAccessTool())
	assert.False(t, MCP_TOOL_TYPE_DELETE_TRANSACTION.IsFullAccessTool())
	assert.True(t, MCP_TOOL_TYPE_GET_TRANSACTION.IsFullAccessTool())
	assert.True(t, MCP_TOOL_TYPE_DELETE_CUSTOM_EXCHANGE_RATE.IsFullAccessTool())
	assert.False(t, MCPToolType(63).IsFullAccessTool())
}

func TestGetEffectiveMCPToolsMask(t *testing.T) {
	assert.Equal(t, MCPLegacyTools, GetEffectiveMCPToolsMask(MCPLegacyTools, false))
	assert.Equal(t, MCPAllTools, GetEffectiveMCPToolsMask(MCPLegacyTools, true))

	onlyQuery := int64(1) << (MCP_TOOL_TYPE_QUERY_TRANSACTIONS - 1)
	assert.Equal(t, onlyQuery|MCPFullAccessTools, GetEffectiveMCPToolsMask(onlyQuery, true))

	explicit := onlyQuery | int64(1)<<(MCP_TOOL_TYPE_GET_TRANSACTION-1)
	assert.Equal(t, explicit, GetEffectiveMCPToolsMask(explicit, true))
	assert.False(t, MCP_TOOL_TYPE_DELETE_ACCOUNT.IsEnabled(GetEffectiveMCPToolsMask(explicit, true)))

	assert.Equal(t, int64(-1), GetEffectiveMCPToolsMask(-1, true))
	assert.Equal(t, MCPFullAccessTools, GetEffectiveMCPToolsMask(0, true))
	assert.Equal(t, int64(0), MCPFullAccessTools&MCPLegacyTools)
}
