package service

import (
	"context"

	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
)

type Service interface {
	CreateVault(ctx context.Context, s *vault.Set) error
	GetVault(ctx context.Context, namespace, vaultID string) (*vault.Set, error)
	DeleteVault(ctx context.Context, namespace, vaultID string) error
	ListVaults(ctx context.Context, namespace string, limit int) ([]*vault.Set, error)
	UpdateVault(ctx context.Context, s *vault.Set) error
}
