package service

import (
	"context"
	"errors"
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"
	ast "github.com/aerospike/aerospike-client-go/v8/types"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
)

func (s *DBServiceImpl) UpdateVault(
	ctx context.Context,
	v *vault.Set,
) error {
	key, err := v.AeroKey()
	if err != nil {
		return fmt.Errorf("create vault key: %w", err)
	}

	policy := aero.NewWritePolicy(v.Generation(), 0)
	policy.RecordExistsAction = aero.REPLACE_ONLY
	policy.GenerationPolicy = aero.EXPECT_GEN_EQUAL
	policy.SendKey = true

	if err := s.client.PutBins(policy, key, v.ToAero()...); err != nil {
		var ae *aero.AerospikeError

		if errors.As(err, &ae) {
			switch ae.ResultCode {
			case ast.GENERATION_ERROR:
				return cerrors.ErrVaultChanged
			case ast.KEY_NOT_FOUND_ERROR:
				return cerrors.ErrVaultNotFound
			}
		}

		return fmt.Errorf("update vault %s: %w", v.VaultID(), err)
	}

	return nil
}
