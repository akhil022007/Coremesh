package service

import (
	"context"
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"

	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
)

func (s *DBServiceImpl) ListVaults(
	ctx context.Context,
	namespace string,
	limit int,
) ([]*vault.Set, error) {
	recordset, err := s.client.ScanAll(
		nil,
		namespace,
		entity.VaultSetName,
	)
	if err != nil {
		return nil, fmt.Errorf("scan vaults: %w", err)
	}
	defer recordset.Close()

	vaults := make([]*vault.Set, 0, limit)

	for record, scanErr := range recordset.Records() {
		if scanErr != nil {
			return nil, fmt.Errorf("read vault record: %w", scanErr)
		}

		if record == nil {
			continue
		}

		v, decodeErr := vault.FromAero(record)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode vault record: %w", decodeErr)
		}

		vaults = append(vaults, v)

		if len(vaults) >= limit {
			break
		}
	}

	return vaults, nil
}

// Ensure the Aerospike client API is used with the expected record type.
var _ *aero.Recordset
