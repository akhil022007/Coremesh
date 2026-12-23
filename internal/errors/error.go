package errors

import "errors"

var (
	ErrVaultExists   = errors.New("vault already exists")
	ErrVaultNotFound = errors.New("vault not found")
	ErrVaultChanged  = errors.New("vault was changed by another request")
)
