package api

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/mcp"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

const (
	mcpFullAccessCommonHint = " All IDs are strings. Amounts are integers in 1/100 of the currency unit (e.g. 1234 means 12.34). Times are unix timestamps in seconds, utcOffset is in minutes."
	mcpFullAccessModifyHint = " Pass the complete object, not only the changed fields: read it first with the corresponding get / list tool, then send it back with your changes."
)

// mcpBatchDeleteTransactionsRequest represents all parameters of the mcp batch delete transactions request
type mcpBatchDeleteTransactionsRequest struct {
	Ids []string `json:"ids" binding:"required"`
}

// GetMCPFullAccessToolHandlers returns all the full access MCP tool handlers,
// each tool reuses the existing web api handler, so the behavior is exactly the same as the web user interface
func GetMCPFullAccessToolHandlers() []mcp.MCPToolHandler[mcp.MCPTextContent] {
	definitions := getMCPFullAccessToolDefinitions()
	handlers := make([]mcp.MCPToolHandler[mcp.MCPTextContent], 0, len(definitions))

	for _, definition := range definitions {
		handlers = append(handlers, mcp.NewMCPApiBridgeToolHandler(definition))
	}

	return handlers
}

func getMCPFullAccessToolDefinitions() []*mcp.MCPApiBridgeToolDefinition {
	return []*mcp.MCPApiBridgeToolDefinition{
		// Transactions
		readTool(core.MCP_TOOL_TYPE_GET_TRANSACTION, "get_transaction", models.TransactionGetRequest{}, Transactions.TransactionGetHandler,
			"Get the details of a transaction by id in ezBookkeeping, including category, accounts, tags and notes."),
		readTool(core.MCP_TOOL_TYPE_LIST_TRANSACTIONS, "list_transactions", models.TransactionListByMaxTimeRequest{}, Transactions.TransactionListHandler,
			"List transactions (newest first) with ids in ezBookkeeping, supports filters by type, category ids, account ids, tags, amount and keyword. max_time / min_time are transaction time sequence ids for paging, use 0 for no limit."),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_TRANSACTION, "update_transaction", models.TransactionModifyRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionModifyHandler,
			"Modify an existing transaction in ezBookkeeping (type, category, time, accounts, amounts, tags, comment, notes). Transfer-in transactions cannot be modified directly, modify the paired transfer-out transaction instead."+mcpFullAccessModifyHint),
		writeTool(core.MCP_TOOL_TYPE_ADD_TRANSACTIONS_BATCH, "add_transactions_batch", models.TransactionCreateBatchRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, Transactions.TransactionCreateBatchHandler,
			"Add multiple transactions at once in ezBookkeeping by ids (type: 1 balance modification, 2 income, 3 expense, 4 transfer).", batchFields("transactions")),
		writeTool(core.MCP_TOOL_TYPE_DELETE_TRANSACTIONS_BATCH, "delete_transactions_batch", mcpBatchDeleteTransactionsRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, mcpBatchDeleteTransactionsHandler,
			"Delete multiple transactions by ids in ezBookkeeping. Transfer-in transactions are deleted together with their transfer-out transactions, pass the transfer-out id. The transactions are deleted one by one, the result lists the deleted ids and the first failure.", requireConfirm(), batchFields("ids")),
		writeTool(core.MCP_TOOL_TYPE_BATCH_UPDATE_TRANSACTIONS_CATEGORY, "batch_update_transactions_category", models.TransactionBatchUpdateCategoryRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionBatchUpdateCategoriesHandler,
			"Change the category of multiple transactions at once in ezBookkeeping.", batchFields("transactionIds")),
		writeTool(core.MCP_TOOL_TYPE_BATCH_UPDATE_TRANSACTIONS_ACCOUNT, "batch_update_transactions_account", models.TransactionBatchUpdateAccountRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionBatchUpdateAccountsHandler,
			"Change the source account (or the destination account of transfers when isDestinationAccount is true) of multiple transactions at once in ezBookkeeping.", batchFields("transactionIds")),
		writeTool(core.MCP_TOOL_TYPE_BATCH_ADD_TRANSACTIONS_TAGS, "batch_add_transactions_tags", models.TransactionBatchAddTagsRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionBatchAddTagsHandler,
			"Add tags to multiple transactions at once in ezBookkeeping.", batchFields("transactionIds")),
		writeTool(core.MCP_TOOL_TYPE_BATCH_REMOVE_TRANSACTIONS_TAGS, "batch_remove_transactions_tags", models.TransactionBatchRemoveTagsRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionBatchRemoveTagsHandler,
			"Remove tags from multiple transactions at once in ezBookkeeping.", batchFields("transactionIds")),
		writeTool(core.MCP_TOOL_TYPE_BATCH_CLEAR_TRANSACTIONS_TAGS, "batch_clear_transactions_tags", models.TransactionBatchClearTagsRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionBatchClearTagsHandler,
			"Remove all tags from multiple transactions at once in ezBookkeeping.", batchFields("transactionIds")),
		writeTool(core.MCP_TOOL_TYPE_MOVE_ALL_TRANSACTIONS_BETWEEN_ACCOUNTS, "move_all_transactions_between_accounts", models.TransactionMoveBetweenAccountsRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Transactions.TransactionMoveAllBetweenAccountsHandler,
			"Move all transactions of an account to another account in ezBookkeeping.", requireConfirm()),

		// Accounts
		readTool(core.MCP_TOOL_TYPE_LIST_ACCOUNTS, "list_accounts", models.AccountListRequest{}, Accounts.AccountListHandler,
			"List all accounts with ids, categories, currencies, balances and sub accounts in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_GET_ACCOUNT, "get_account", models.AccountGetRequest{}, Accounts.AccountGetHandler,
			"Get the details of an account by id in ezBookkeeping, including its sub accounts."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_ACCOUNT, "create_account", models.AccountCreateRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, Accounts.AccountCreateHandler,
			"Create an account in ezBookkeeping, same as the account form in the user interface. category: 1 cash, 2 checking account, 3 credit card, 4 virtual, 5 debt, 6 receivables, 7 investment, 8 savings account, 9 certificate of deposit. type: 1 single account, 2 account with sub accounts (pass subAccounts). icon and color are required, use the values of an existing account if unsure."),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_ACCOUNT, "update_account", models.AccountModifyRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Accounts.AccountModifyHandler,
			"Modify an account (and add, modify or remove its sub accounts) in ezBookkeeping. The currency can only be changed when the account has no transactions."+mcpFullAccessModifyHint),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_ACCOUNT_LAST_RECONCILED_TIME, "update_account_last_reconciled_time", models.AccountUpdateLastReconciledTimeRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Accounts.AccountUpdateLastReconciledTimeHandler,
			"Update the last reconciled time of an account in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_HIDE_ACCOUNTS, "hide_account", models.AccountHideRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Accounts.AccountHideHandler,
			"Hide or show an account in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_MOVE_ACCOUNTS, "move_accounts", models.AccountMoveRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Accounts.AccountMoveHandler,
			"Change the display order of accounts in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_DELETE_ACCOUNT, "delete_account", models.AccountDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Accounts.AccountDeleteHandler,
			"Delete an account and its sub accounts in ezBookkeeping. It fails when the account still has transactions.", requireConfirm()),
		writeTool(core.MCP_TOOL_TYPE_DELETE_SUB_ACCOUNT, "delete_sub_account", models.AccountDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, Accounts.SubAccountDeleteHandler,
			"Delete a sub account in ezBookkeeping. It fails when the sub account still has transactions.", requireConfirm()),

		// Transaction categories
		readTool(core.MCP_TOOL_TYPE_LIST_TRANSACTION_CATEGORIES, "list_transaction_categories", models.TransactionCategoryListRequest{}, TransactionCategories.CategoryListHandler,
			"List transaction categories with ids in ezBookkeeping (type: 1 income, 2 expense, 3 transfer, 0 all)."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_TRANSACTION_CATEGORY, "create_transaction_category", models.TransactionCategoryCreateRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, TransactionCategories.CategoryCreateHandler,
			"Create a primary category (parentId 0) or a secondary category in ezBookkeeping (type: 1 income, 2 expense, 3 transfer). Transactions can only use secondary categories."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_TRANSACTION_CATEGORIES_BATCH, "create_transaction_categories_batch", models.TransactionCategoryCreateBatchRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, TransactionCategories.CategoryCreateBatchHandler,
			"Create multiple primary categories with their secondary categories at once in ezBookkeeping.", batchFields("categories")),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_TRANSACTION_CATEGORY, "update_transaction_category", models.TransactionCategoryModifyRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionCategories.CategoryModifyHandler,
			"Modify a transaction category in ezBookkeeping."+mcpFullAccessModifyHint),
		writeTool(core.MCP_TOOL_TYPE_HIDE_TRANSACTION_CATEGORIES, "hide_transaction_category", models.TransactionCategoryHideRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionCategories.CategoryHideHandler,
			"Hide or show a transaction category in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_MOVE_TRANSACTION_CATEGORIES, "move_transaction_categories", models.TransactionCategoryMoveRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionCategories.CategoryMoveHandler,
			"Change the display order of transaction categories in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_DELETE_TRANSACTION_CATEGORY, "delete_transaction_category", models.TransactionCategoryDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionCategories.CategoryDeleteHandler,
			"Delete a transaction category (and its secondary categories) in ezBookkeeping. It fails when the category is used by transactions.", requireConfirm()),

		// Transaction tags
		readTool(core.MCP_TOOL_TYPE_LIST_TRANSACTION_TAGS, "list_transaction_tags", nil, TransactionTags.TagListHandler,
			"List all transaction tags with ids and tag group ids in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_TRANSACTION_TAG, "create_transaction_tag", models.TransactionTagCreateRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, TransactionTags.TagCreateHandler,
			"Create a transaction tag in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_TRANSACTION_TAGS_BATCH, "create_transaction_tags_batch", models.TransactionTagCreateBatchRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, TransactionTags.TagCreateBatchHandler,
			"Create multiple transaction tags at once in ezBookkeeping.", batchFields("tags")),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_TRANSACTION_TAG, "update_transaction_tag", models.TransactionTagModifyRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTags.TagModifyHandler,
			"Modify a transaction tag in ezBookkeeping."+mcpFullAccessModifyHint),
		writeTool(core.MCP_TOOL_TYPE_HIDE_TRANSACTION_TAGS, "hide_transaction_tag", models.TransactionTagHideRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTags.TagHideHandler,
			"Hide or show a transaction tag in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_MOVE_TRANSACTION_TAGS, "move_transaction_tags", models.TransactionTagMoveRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTags.TagMoveHandler,
			"Change the display order of transaction tags in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_DELETE_TRANSACTION_TAG, "delete_transaction_tag", models.TransactionTagDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTags.TagDeleteHandler,
			"Delete a transaction tag in ezBookkeeping. It fails when the tag is used by transactions.", requireConfirm()),

		// Transaction tag groups
		readTool(core.MCP_TOOL_TYPE_LIST_TRANSACTION_TAG_GROUPS, "list_transaction_tag_groups", nil, TransactionTagGroups.TagGroupListHandler,
			"List all transaction tag groups with ids in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_TRANSACTION_TAG_GROUP, "create_transaction_tag_group", models.TransactionTagGroupCreateRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, TransactionTagGroups.TagGroupCreateHandler,
			"Create a transaction tag group in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_TRANSACTION_TAG_GROUP, "update_transaction_tag_group", models.TransactionTagGroupModifyRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTagGroups.TagGroupModifyHandler,
			"Modify a transaction tag group in ezBookkeeping."+mcpFullAccessModifyHint),
		writeTool(core.MCP_TOOL_TYPE_MOVE_TRANSACTION_TAG_GROUPS, "move_transaction_tag_groups", models.TransactionTagGroupMoveRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTagGroups.TagGroupMoveHandler,
			"Change the display order of transaction tag groups in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_DELETE_TRANSACTION_TAG_GROUP, "delete_transaction_tag_group", models.TransactionTagGroupDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTagGroups.TagGroupDeleteHandler,
			"Delete a transaction tag group in ezBookkeeping.", requireConfirm()),

		// Transaction templates and scheduled transactions
		readTool(core.MCP_TOOL_TYPE_LIST_TRANSACTION_TEMPLATES, "list_transaction_templates", models.TransactionTemplateListRequest{}, TransactionTemplates.TemplateListHandler,
			"List transaction templates (templateType 1) or scheduled transactions (templateType 2) with ids in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_GET_TRANSACTION_TEMPLATE, "get_transaction_template", models.TransactionTemplateGetRequest{}, TransactionTemplates.TemplateGetHandler,
			"Get the details of a transaction template or scheduled transaction by id in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_LIST_SCHEDULED_TRANSACTIONS_BY_MONTH, "list_scheduled_transactions_by_month", models.ScheduledTransactionMonthRequest{}, TransactionTemplates.ScheduledTransactionMonthListHandler,
			"List the scheduled transactions which will be created in a month in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_CREATE_TRANSACTION_TEMPLATE, "create_transaction_template", models.TransactionTemplateCreateRequest{}, mcp.MCP_TOOL_DATA_OPERATION_ADD, TransactionTemplates.TemplateCreateHandler,
			"Create a transaction template or a scheduled transaction in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_UPDATE_TRANSACTION_TEMPLATE, "update_transaction_template", models.TransactionTemplateModifyRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTemplates.TemplateModifyHandler,
			"Modify a transaction template or a scheduled transaction in ezBookkeeping."+mcpFullAccessModifyHint),
		writeTool(core.MCP_TOOL_TYPE_HIDE_TRANSACTION_TEMPLATES, "hide_transaction_template", models.TransactionTemplateHideRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTemplates.TemplateHideHandler,
			"Hide or show a transaction template or scheduled transaction in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_MOVE_TRANSACTION_TEMPLATES, "move_transaction_templates", models.TransactionTemplateMoveRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTemplates.TemplateMoveHandler,
			"Change the display order of transaction templates in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_DELETE_TRANSACTION_TEMPLATE, "delete_transaction_template", models.TransactionTemplateDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, TransactionTemplates.TemplateDeleteHandler,
			"Delete a transaction template or a scheduled transaction in ezBookkeeping.", requireConfirm()),

		// Statistics and reconciliation
		readTool(core.MCP_TOOL_TYPE_QUERY_TRANSACTION_STATISTICS, "query_transaction_statistics", models.TransactionStatisticRequest{}, Transactions.TransactionStatisticsHandler,
			"Query the income and expense statistics grouped by category and account in a time range in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_QUERY_TRANSACTION_STATISTICS_TRENDS, "query_transaction_statistics_trends", models.TransactionStatisticTrendsRequest{}, Transactions.TransactionStatisticsTrendsHandler,
			"Query the monthly income and expense statistics trends in a year-month range in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_QUERY_TRANSACTION_ASSET_TRENDS, "query_transaction_asset_trends", models.TransactionStatisticAssetTrendsRequest{}, Transactions.TransactionStatisticsAssetTrendsHandler,
			"Query the daily account balance (asset) trends in a time range in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_QUERY_TRANSACTION_AMOUNTS, "query_transaction_amounts", models.TransactionAmountsRequest{}, Transactions.TransactionAmountsHandler,
			"Query the total income and expense amounts of multiple time ranges in ezBookkeeping."),
		readTool(core.MCP_TOOL_TYPE_QUERY_RECONCILIATION_STATEMENTS, "query_reconciliation_statements", models.TransactionReconciliationStatementRequest{}, Transactions.TransactionReconciliationStatementHandler,
			"Query the reconciliation statement (transactions with opening and closing balance) of an account in a time range in ezBookkeeping."),

		// Exchange rates
		writeTool(core.MCP_TOOL_TYPE_UPDATE_CUSTOM_EXCHANGE_RATE, "update_custom_exchange_rate", models.UserCustomExchangeRateUpdateRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, ExchangeRates.UserCustomExchangeRateUpdateHandler,
			"Set a user custom exchange rate of a currency in ezBookkeeping."),
		writeTool(core.MCP_TOOL_TYPE_DELETE_CUSTOM_EXCHANGE_RATE, "delete_custom_exchange_rate", models.UserCustomExchangeRateDeleteRequest{}, mcp.MCP_TOOL_DATA_OPERATION_MODIFY, ExchangeRates.UserCustomExchangeRateDeleteHandler,
			"Delete a user custom exchange rate of a currency in ezBookkeeping.", requireConfirm()),
	}
}

type mcpFullAccessToolOption func(definition *mcp.MCPApiBridgeToolDefinition)

func requireConfirm() mcpFullAccessToolOption {
	return func(definition *mcp.MCPApiBridgeToolDefinition) {
		definition.RequireConfirm = true
	}
}

func batchFields(fields ...string) mcpFullAccessToolOption {
	return func(definition *mcp.MCPApiBridgeToolDefinition) {
		definition.BatchFields = fields
		definition.MaxBatchItems = mcp.MCPApiBridgeDefaultMaxBatchItems
	}
}

func readTool(toolType core.MCPToolType, name string, request any, handler mcp.MCPApiHandlerFunc, description string, options ...mcpFullAccessToolOption) *mcp.MCPApiBridgeToolDefinition {
	definition := &mcp.MCPApiBridgeToolDefinition{
		ToolType:          toolType,
		Name:              name,
		Description:       description + mcpFullAccessCommonHint,
		HttpMethod:        http.MethodGet,
		RequestType:       getMCPRequestType(request),
		DataOperationType: mcp.MCP_TOOL_DATA_OPERATION_READ_ONLY,
		Idempotent:        true,
		Handler:           handler,
	}

	for _, option := range options {
		option(definition)
	}

	return definition
}

func writeTool(toolType core.MCPToolType, name string, request any, dataOperationType mcp.MCPToolDataOperationType, handler mcp.MCPApiHandlerFunc, description string, options ...mcpFullAccessToolOption) *mcp.MCPApiBridgeToolDefinition {
	definition := &mcp.MCPApiBridgeToolDefinition{
		ToolType:          toolType,
		Name:              name,
		Description:       description + mcpFullAccessCommonHint,
		HttpMethod:        http.MethodPost,
		RequestType:       getMCPRequestType(request),
		DataOperationType: dataOperationType,
		Idempotent:        false,
		Handler:           handler,
	}

	for _, option := range options {
		option(definition)
	}

	return definition
}

func getMCPRequestType(request any) reflect.Type {
	if request == nil {
		return nil
	}

	return reflect.TypeOf(request)
}

// mcpBatchDeleteTransactionsHandler deletes transactions one by one by the single delete api, so it does not require the user password like the batch delete api
func mcpBatchDeleteTransactionsHandler(c *core.WebContext) (any, *errs.Error) {
	var batchDeleteReq mcpBatchDeleteTransactionsRequest
	err := c.ShouldBindJSON(&batchDeleteReq)

	if err != nil {
		log.Warnf(c, "[model_context_protocol_full_access_tools.mcpBatchDeleteTransactionsHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if len(batchDeleteReq.Ids) < 1 {
		return nil, errs.ErrTransactionIdInvalid
	}

	deletedIds := make([]string, 0, len(batchDeleteReq.Ids))

	for _, id := range batchDeleteReq.Ids {
		_, apiErr := mcp.InvokeMCPApiHandler(c, http.MethodPost, map[string]any{"id": id}, "", Transactions.TransactionDeleteHandler)

		if apiErr != nil {
			return map[string]any{
				"deletedIds":  deletedIds,
				"failedId":    id,
				"failedError": apiErr.Error(),
			}, nil
		}

		deletedIds = append(deletedIds, id)
	}

	log.Infof(c, "[model_context_protocol_full_access_tools.mcpBatchDeleteTransactionsHandler] user \"uid:%d\" has deleted %d transactions via mcp", c.GetCurrentUid(), len(deletedIds))

	return map[string]any{
		"deletedIds": deletedIds,
		"message":    fmt.Sprintf("%d transactions deleted", len(deletedIds)),
	}, nil
}
