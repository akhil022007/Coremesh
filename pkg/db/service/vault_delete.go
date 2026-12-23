package service

import (
	"context"
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity"
)

func (s *DBServiceImpl) DeleteVault(
	ctx context.Context,
	namespace string,
	vaultID string,
) error {
	key, err := aero.NewKey(namespace, entity.VaultSetName, vaultID)
	if err != nil {
		return fmt.Errorf("create vault key: %w", err)
	}

	existed, err := s.client.Delete(nil, key)
	if err != nil {
		return fmt.Errorf("delete vault %s: %w", vaultID, err)
	}

	if !existed {
		return cerrors.ErrVaultNotFound
	}

	return nil
}
