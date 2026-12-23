package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"

	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
)

const charset = "abcdefghijklmnopqrstuvwxyz0123456789"

func generateID(prefix string) (string, error) {
	id := make([]byte, 8)

	for i := range id {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("generate ID: %w", err)
		}

		id[i] = charset[n.Int64()]
	}

	return prefix + string(id), nil
}

func buildVault(namespace string, req *coremeshv1.CreateVaultRequest) (*vault.Set, error) {
	tableID, err := generateID("t_")
	if err != nil {
		return nil, err
	}

	columnList := make([]columns.Column, 0, len(req.GetColumns()))
	usedIDs := make(map[string]struct{}, len(req.GetColumns()))

	for _, col := range req.GetColumns() {
		var columnID string

		for {
			columnID, err = generateID("c_")
			if err != nil {
				return nil, err
			}

			if _, exists := usedIDs[columnID]; !exists {
				usedIDs[columnID] = struct{}{}
				break
			}
		}

		columnList = append(columnList, columns.Column{
			ID:       columnID,
			Name:     col.GetName(),
			DataType: col.GetDataType(),
		})
	}

	return vault.NewSet(&vault.SetOptions{
		Namespace:  namespace,
		VaultID:    uuid.NewString(),
		Name:       req.GetName(),
		Version:    1,
		CreateTime: time.Now().UnixNano(),
		TableBin:   table.NewBin(tableID, req.GetTable()),
		ColumnsBin: columns.NewBin(columnList),
	}), nil
}

func buildUpdatedVault(
	existing *vault.Set,
	req *coremeshv1.UpdateVaultRequest,
) (*vault.Set, error) {
	if existing == nil || req == nil {
		return nil, fmt.Errorf("existing vault and update request are required")
	}

	if existing.TableBin() == nil || existing.ColumnsBin() == nil {
		return nil, fmt.Errorf("existing vault has incomplete table or columns")
	}

	existingColumns := existing.ColumnsBin().Columns()

	// Map existing column names to their IDs.
	existingByName := make(map[string]columns.Column, len(existingColumns))
	usedIDs := make(map[string]struct{}, len(existingColumns)+len(req.GetColumns()))

	for _, col := range existingColumns {
		existingByName[col.Name] = col
		usedIDs[col.ID] = struct{}{}
	}

	updatedColumns := make([]columns.Column, 0, len(req.GetColumns()))

	for _, col := range req.GetColumns() {
		columnName := col.GetName()

		// Preserve the ID of an existing column.
		if oldColumn, exists := existingByName[columnName]; exists {
			updatedColumns = append(updatedColumns, columns.Column{
				ID:       oldColumn.ID,
				Name:     oldColumn.Name,
				DataType: col.GetDataType(),
			})
			continue
		}

		// Generate a fresh ID for a new column.
		var columnID string

		for {
			var err error
			columnID, err = generateID("c_")
			if err != nil {
				return nil, err
			}

			if _, exists := usedIDs[columnID]; !exists {
				usedIDs[columnID] = struct{}{}
				break
			}
		}

		updatedColumns = append(updatedColumns, columns.Column{
			ID:       columnID,
			Name:     columnName,
			DataType: col.GetDataType(),
		})
	}

	return vault.NewSet(&vault.SetOptions{
		Namespace:  existing.Namespace(),
		VaultID:    existing.VaultID(),
		Name:       existing.Name(),
		Version:    existing.Version() + 1,
		CreateTime: existing.CreateTime(),
		Generation: existing.Generation(),
		TableBin: table.NewBin(
			existing.TableBin().ID(),
			req.GetTable(),
		),
		ColumnsBin: columns.NewBin(updatedColumns),
	}), nil
}
