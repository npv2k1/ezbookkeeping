import type { NameAndDisplayName } from '@/core/base.ts';

export const ALL_MCP_TOOLS: NameAndDisplayName[] = [
    {
        name: 'query_all_accounts',
        displayName:'Query All Accounts'
    },
    {
        name: 'query_all_accounts_balance',
        displayName:'Query All Account Balances'
    },
    {
        name: 'query_all_transaction_categories',
        displayName:'Query All Transaction Categories'
    },
    {
        name: 'query_all_transaction_tags',
        displayName:'Query All Transaction Tags'
    },
    {
        name: 'query_latest_exchange_rates',
        displayName:'Query Latest Exchange Rates'
    },
    {
        name: 'query_transactions',
        displayName:'Query Transactions'
    },
    {
        name: 'add_transaction',
        displayName:'Add Transaction'
    },
    {
        name: 'delete_transaction',
        displayName:'Delete Transaction'
    }
];

// Full access MCP tools of the custom build, only available when "enable_full_access_tools" is enabled in server config
export const ALL_FULL_ACCESS_MCP_TOOLS: NameAndDisplayName[] = [
    {
        name: 'get_transaction',
        displayName: 'Get Transaction'
    },
    {
        name: 'list_transactions',
        displayName: 'List Transactions'
    },
    {
        name: 'update_transaction',
        displayName: 'Update Transaction'
    },
    {
        name: 'add_transactions_batch',
        displayName: 'Add Transactions Batch'
    },
    {
        name: 'delete_transactions_batch',
        displayName: 'Delete Transactions Batch'
    },
    {
        name: 'batch_update_transactions_category',
        displayName: 'Batch Update Transactions Category'
    },
    {
        name: 'batch_update_transactions_account',
        displayName: 'Batch Update Transactions Account'
    },
    {
        name: 'batch_add_transactions_tags',
        displayName: 'Batch Add Transactions Tags'
    },
    {
        name: 'batch_remove_transactions_tags',
        displayName: 'Batch Remove Transactions Tags'
    },
    {
        name: 'batch_clear_transactions_tags',
        displayName: 'Batch Clear Transactions Tags'
    },
    {
        name: 'move_all_transactions_between_accounts',
        displayName: 'Move All Transactions Between Accounts'
    },
    {
        name: 'list_accounts',
        displayName: 'List Accounts'
    },
    {
        name: 'get_account',
        displayName: 'Get Account'
    },
    {
        name: 'create_account',
        displayName: 'Create Account'
    },
    {
        name: 'update_account',
        displayName: 'Update Account'
    },
    {
        name: 'update_account_last_reconciled_time',
        displayName: 'Update Account Last Reconciled Time'
    },
    {
        name: 'hide_account',
        displayName: 'Hide Account'
    },
    {
        name: 'move_accounts',
        displayName: 'Move Accounts'
    },
    {
        name: 'delete_account',
        displayName: 'Delete Account'
    },
    {
        name: 'delete_sub_account',
        displayName: 'Delete Sub Account'
    },
    {
        name: 'list_transaction_categories',
        displayName: 'List Transaction Categories'
    },
    {
        name: 'create_transaction_category',
        displayName: 'Create Transaction Category'
    },
    {
        name: 'create_transaction_categories_batch',
        displayName: 'Create Transaction Categories Batch'
    },
    {
        name: 'update_transaction_category',
        displayName: 'Update Transaction Category'
    },
    {
        name: 'hide_transaction_category',
        displayName: 'Hide Transaction Category'
    },
    {
        name: 'move_transaction_categories',
        displayName: 'Move Transaction Categories'
    },
    {
        name: 'delete_transaction_category',
        displayName: 'Delete Transaction Category'
    },
    {
        name: 'list_transaction_tags',
        displayName: 'List Transaction Tags'
    },
    {
        name: 'create_transaction_tag',
        displayName: 'Create Transaction Tag'
    },
    {
        name: 'create_transaction_tags_batch',
        displayName: 'Create Transaction Tags Batch'
    },
    {
        name: 'update_transaction_tag',
        displayName: 'Update Transaction Tag'
    },
    {
        name: 'hide_transaction_tag',
        displayName: 'Hide Transaction Tag'
    },
    {
        name: 'move_transaction_tags',
        displayName: 'Move Transaction Tags'
    },
    {
        name: 'delete_transaction_tag',
        displayName: 'Delete Transaction Tag'
    },
    {
        name: 'list_transaction_tag_groups',
        displayName: 'List Transaction Tag Groups'
    },
    {
        name: 'create_transaction_tag_group',
        displayName: 'Create Transaction Tag Group'
    },
    {
        name: 'update_transaction_tag_group',
        displayName: 'Update Transaction Tag Group'
    },
    {
        name: 'move_transaction_tag_groups',
        displayName: 'Move Transaction Tag Groups'
    },
    {
        name: 'delete_transaction_tag_group',
        displayName: 'Delete Transaction Tag Group'
    },
    {
        name: 'list_transaction_templates',
        displayName: 'List Transaction Templates'
    },
    {
        name: 'get_transaction_template',
        displayName: 'Get Transaction Template'
    },
    {
        name: 'list_scheduled_transactions_by_month',
        displayName: 'List Scheduled Transactions By Month'
    },
    {
        name: 'create_transaction_template',
        displayName: 'Create Transaction Template'
    },
    {
        name: 'update_transaction_template',
        displayName: 'Update Transaction Template'
    },
    {
        name: 'hide_transaction_template',
        displayName: 'Hide Transaction Template'
    },
    {
        name: 'move_transaction_templates',
        displayName: 'Move Transaction Templates'
    },
    {
        name: 'delete_transaction_template',
        displayName: 'Delete Transaction Template'
    },
    {
        name: 'query_transaction_statistics',
        displayName: 'Query Transaction Statistics'
    },
    {
        name: 'query_transaction_statistics_trends',
        displayName: 'Query Transaction Statistics Trends'
    },
    {
        name: 'query_transaction_asset_trends',
        displayName: 'Query Transaction Asset Trends'
    },
    {
        name: 'query_transaction_amounts',
        displayName: 'Query Transaction Amounts'
    },
    {
        name: 'query_reconciliation_statements',
        displayName: 'Query Reconciliation Statements'
    },
    {
        name: 'update_custom_exchange_rate',
        displayName: 'Update Custom Exchange Rate'
    },
    {
        name: 'delete_custom_exchange_rate',
        displayName: 'Delete Custom Exchange Rate'
    }
];

export const ALL_MCP_TOOL_NAMES: string[] = ALL_MCP_TOOLS.map(tool => tool.name);

export const ALL_FULL_ACCESS_MCP_TOOL_NAMES: string[] = ALL_FULL_ACCESS_MCP_TOOLS.map(tool => tool.name);

export const DEFAULT_ENABLED_MCP_TOOL_NAMES: string[] = [
    'query_all_accounts',
    'query_all_accounts_balance',
    'query_all_transaction_categories',
    'query_all_transaction_tags',
    'query_latest_exchange_rates',
    'query_transactions',
    'add_transaction'
]
