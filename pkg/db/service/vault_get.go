package service

import (
	"context"
	"errors"
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"
	ast "github.com/aerospike/aerospike-client-go/v8/types"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
)

func (s *DBServiceImpl) GetVault(
	ctx context.Context,
	namespace string,
	vaultID string,
) (*vault.Set, error) {
	key, err := aero.NewKey(namespace, entity.VaultSetName, vaultID)
	if err != nil {
		return nil, fmt.Errorf("create vault key: %w", err)
	}

	rec, err := s.client.Get(nil, key)
	if err != nil {
		var ae *aero.AerospikeError
		if errors.As(err, &ae) && ae.ResultCode == ast.KEY_NOT_FOUND_ERROR {
			return nil, cerrors.ErrVaultNotFound
		}

		return nil, fmt.Errorf("get vault from aerospike: %w", err)
	}

	if rec == nil {
		return nil, cerrors.ErrVaultNotFound
	}

	result, decodeErr := vault.FromAero(rec)
	if decodeErr != nil {
		return nil, fmt.Errorf("decode vault record: %w", decodeErr)
	}

	return result, nil
}
