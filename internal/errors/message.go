package errors

// Validation messages
const (
	MsgVaultNameRequired  = "vault name is required"
	MsgTableNameRequired  = "table name is required"
	MsgInvalidTableName   = "table name %q can only contain letters, digits and _"
	MsgColumnsRequired    = "at least one column is required"
	MsgColumnNameRequired = "column name is required"
	MsgInvalidColumnName  = "column name %q can only contain letters, digits and _"
	MsgInvalidDataType    = "column %q has unknown data type %q, allowed: string, int, float, bool"
	MsgDuplicateColumn    = "duplicate column name %q"
	MsgMissingID          = "%s id is missing"
	MsgDuplicateColumnID  = "duplicate column id %q"
	MsgInvalidVersion     = "new vault must have version 1, got %d"
	MsgInvalidCreateTime  = "create_time must be set"

	MsgVaultIDRequired   = "vault_id is required"
	MsgInvalidLimit      = "limit must be between 1 and 100, got %d"
	MsgVaultNotFound     = "vault %q not found"
	MsgTableNameChanged  = "table name can't be changed, it is %q"
	MsgColumnRemoved     = "column %q can't be removed"
	MsgColumnTypeChanged = "column %q data type can't be changed from %q to %q"
	MsgNoNewColumns      = "no new columns to add"
	MsgVaultChanged      = "vault was changed by another request, try again"
)

// Service messages
const (
	MsgCreateVaultFailed = "failed to create vault"
	MsgGetVaultFailed    = "failed to get vault"
	MsgDeleteVaultFailed = "failed to delete vault"
	MsgListVaultsFailed  = "failed to list vaults"
	MsgUpdateVaultFailed = "failed to update vault"
)
