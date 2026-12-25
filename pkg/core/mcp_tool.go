package core

// MCPToolType represents the type of MCP tool
type MCPToolType int64

// Legacy (upstream) MCP tools. DO NOT change these values, they are persisted in token contexts
const (
	MCP_TOOL_TYPE_QUERY_ALL_ACCOUNTS               MCPToolType = 1
	MCP_TOOL_TYPE_QUERY_ALL_ACCOUNTS_BALANCE       MCPToolType = 2
	MCP_TOOL_TYPE_QUERY_ALL_TRANSACTION_CATEGORIES MCPToolType = 3
	MCP_TOOL_TYPE_QUERY_ALL_TRANSACTION_TAGS       MCPToolType = 4
	MCP_TOOL_TYPE_QUERY_LATEST_EXCHANGE_RATES      MCPToolType = 5
	MCP_TOOL_TYPE_QUERY_TRANSACTIONS               MCPToolType = 6
	MCP_TOOL_TYPE_ADD_TRANSACTION                  MCPToolType = 7
	MCP_TOOL_TYPE_DELETE_TRANSACTION               MCPToolType = 8

	MCP_TOOL_LEGACY_MAX_TYPE_VALUE = MCP_TOOL_TYPE_DELETE_TRANSACTION
)

// Full access MCP tools (custom build), only registered when "enable_full_access_tools" is enabled.
// DO NOT change these values, they are persisted in token contexts. The max value must not exceed 62.
const (
	MCP_TOOL_TYPE_GET_TRANSACTION                        MCPToolType = 9
	MCP_TOOL_TYPE_LIST_TRANSACTIONS                      MCPToolType = 10
	MCP_TOOL_TYPE_UPDATE_TRANSACTION                     MCPToolType = 11
	MCP_TOOL_TYPE_ADD_TRANSACTIONS_BATCH                 MCPToolType = 12
	MCP_TOOL_TYPE_DELETE_TRANSACTIONS_BATCH              MCPToolType = 13
	MCP_TOOL_TYPE_BATCH_UPDATE_TRANSACTIONS_CATEGORY     MCPToolType = 14
	MCP_TOOL_TYPE_BATCH_UPDATE_TRANSACTIONS_ACCOUNT      MCPToolType = 15
	MCP_TOOL_TYPE_BATCH_ADD_TRANSACTIONS_TAGS            MCPToolType = 16
	MCP_TOOL_TYPE_BATCH_REMOVE_TRANSACTIONS_TAGS         MCPToolType = 17
	MCP_TOOL_TYPE_BATCH_CLEAR_TRANSACTIONS_TAGS          MCPToolType = 18
	MCP_TOOL_TYPE_MOVE_ALL_TRANSACTIONS_BETWEEN_ACCOUNTS MCPToolType = 19
	MCP_TOOL_TYPE_LIST_ACCOUNTS                          MCPToolType = 20
	MCP_TOOL_TYPE_GET_ACCOUNT                            MCPToolType = 21
	MCP_TOOL_TYPE_CREATE_ACCOUNT                         MCPToolType = 22
	MCP_TOOL_TYPE_UPDATE_ACCOUNT                         MCPToolType = 23
	MCP_TOOL_TYPE_UPDATE_ACCOUNT_LAST_RECONCILED_TIME    MCPToolType = 24
	MCP_TOOL_TYPE_HIDE_ACCOUNTS                          MCPToolType = 25
	MCP_TOOL_TYPE_MOVE_ACCOUNTS                          MCPToolType = 26
	MCP_TOOL_TYPE_DELETE_ACCOUNT                         MCPToolType = 27
	MCP_TOOL_TYPE_DELETE_SUB_ACCOUNT                     MCPToolType = 28
	MCP_TOOL_TYPE_LIST_TRANSACTION_CATEGORIES            MCPToolType = 29
	MCP_TOOL_TYPE_CREATE_TRANSACTION_CATEGORY            MCPToolType = 30
	MCP_TOOL_TYPE_CREATE_TRANSACTION_CATEGORIES_BATCH    MCPToolType = 31
	MCP_TOOL_TYPE_UPDATE_TRANSACTION_CATEGORY            MCPToolType = 32
	MCP_TOOL_TYPE_HIDE_TRANSACTION_CATEGORIES            MCPToolType = 33
	MCP_TOOL_TYPE_MOVE_TRANSACTION_CATEGORIES            MCPToolType = 34
	MCP_TOOL_TYPE_DELETE_TRANSACTION_CATEGORY            MCPToolType = 35
	MCP_TOOL_TYPE_LIST_TRANSACTION_TAGS                  MCPToolType = 36
	MCP_TOOL_TYPE_CREATE_TRANSACTION_TAG                 MCPToolType = 37
	MCP_TOOL_TYPE_CREATE_TRANSACTION_TAGS_BATCH          MCPToolType = 38
	MCP_TOOL_TYPE_UPDATE_TRANSACTION_TAG                 MCPToolType = 39
	MCP_TOOL_TYPE_HIDE_TRANSACTION_TAGS                  MCPToolType = 40
	MCP_TOOL_TYPE_MOVE_TRANSACTION_TAGS                  MCPToolType = 41
	MCP_TOOL_TYPE_DELETE_TRANSACTION_TAG                 MCPToolType = 42
	MCP_TOOL_TYPE_LIST_TRANSACTION_TAG_GROUPS            MCPToolType = 43
	MCP_TOOL_TYPE_CREATE_TRANSACTION_TAG_GROUP           MCPToolType = 44
	MCP_TOOL_TYPE_UPDATE_TRANSACTION_TAG_GROUP           MCPToolType = 45
	MCP_TOOL_TYPE_MOVE_TRANSACTION_TAG_GROUPS            MCPToolType = 46
	MCP_TOOL_TYPE_DELETE_TRANSACTION_TAG_GROUP           MCPToolType = 47
	MCP_TOOL_TYPE_LIST_TRANSACTION_TEMPLATES             MCPToolType = 48
	MCP_TOOL_TYPE_GET_TRANSACTION_TEMPLATE               MCPToolType = 49
	MCP_TOOL_TYPE_LIST_SCHEDULED_TRANSACTIONS_BY_MONTH   MCPToolType = 50
	MCP_TOOL_TYPE_CREATE_TRANSACTION_TEMPLATE            MCPToolType = 51
	MCP_TOOL_TYPE_UPDATE_TRANSACTION_TEMPLATE            MCPToolType = 52
	MCP_TOOL_TYPE_HIDE_TRANSACTION_TEMPLATES             MCPToolType = 53
	MCP_TOOL_TYPE_MOVE_TRANSACTION_TEMPLATES             MCPToolType = 54
	MCP_TOOL_TYPE_DELETE_TRANSACTION_TEMPLATE            MCPToolType = 55
	MCP_TOOL_TYPE_QUERY_TRANSACTION_STATISTICS           MCPToolType = 56
	MCP_TOOL_TYPE_QUERY_TRANSACTION_STATISTICS_TRENDS    MCPToolType = 57
	MCP_TOOL_TYPE_QUERY_TRANSACTION_ASSET_TRENDS         MCPToolType = 58
	MCP_TOOL_TYPE_QUERY_TRANSACTION_AMOUNTS              MCPToolType = 59
	MCP_TOOL_TYPE_QUERY_RECONCILIATION_STATEMENTS        MCPToolType = 60
	MCP_TOOL_TYPE_UPDATE_CUSTOM_EXCHANGE_RATE            MCPToolType = 61
	MCP_TOOL_TYPE_DELETE_CUSTOM_EXCHANGE_RATE            MCPToolType = 62

	MCP_TOOL_MAX_TYPE_VALUE = MCP_TOOL_TYPE_DELETE_CUSTOM_EXCHANGE_RATE
)

const (
	// MCPLegacyTools is the mask of the upstream tools, which is the default permission of the mcp token without token context
	MCPLegacyTools int64 = (1 << MCP_TOOL_LEGACY_MAX_TYPE_VALUE) - 1

	// MCPAllTools is the mask of all currently supported tools
	MCPAllTools int64 = (1 << MCP_TOOL_MAX_TYPE_VALUE) - 1

	// MCPFullAccessTools is the mask of the full access tools
	MCPFullAccessTools int64 = MCPAllTools & ^MCPLegacyTools
)

// GetEffectiveMCPToolsMask returns the tool mask used for permission checking,
// when grantFullAccessToolsToAllTokens is true, the token which does not select any full access tool is granted all full access tools
func GetEffectiveMCPToolsMask(mask int64, grantFullAccessToolsToAllTokens bool) int64 {
	if !grantFullAccessToolsToAllTokens || mask < 0 || mask&MCPFullAccessTools != 0 {
		return mask
	}

	return mask | MCPFullAccessTools
}

// IsEnabled returns whether the tool is enabled in the given permission mask
func (t MCPToolType) IsEnabled(mask int64) bool {
	return t >= 1 && mask >= 0 && mask&(int64(1)<<(t-1)) != 0
}

// IsFullAccessTool returns whether the tool is one of the full access tools
func (t MCPToolType) IsFullAccessTool() bool {
	return t > MCP_TOOL_LEGACY_MAX_TYPE_VALUE && t <= MCP_TOOL_MAX_TYPE_VALUE
}
