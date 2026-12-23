package service_test

import (
	"context"
	"errors"

	"github.com/google/uuid"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"

	aero "github.com/aerospike/aerospike-client-go/v8"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DBService UpdateVault", func() {
	It("updates a vault with new columns and version", func() {
		vaultID := uuid.NewString()
		db := dbservice.NewDBService(dbClient)

		original := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    vaultID,
			Name:       "customers",
			Version:    1,
			CreateTime: 123456789,
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{ID: "c_12345678", Name: "email", DataType: "string"},
			}),
		})

		Expect(db.CreateVault(context.Background(), original)).To(Succeed())

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		existing, getErr := db.GetVault(context.Background(), namespace, vaultID)
		Expect(getErr).NotTo(HaveOccurred())

		updated := vault.NewSet(&vault.SetOptions{
			Namespace:  existing.Namespace(),
			VaultID:    existing.VaultID(),
			Name:       existing.Name(),
			Version:    2,
			CreateTime: existing.CreateTime(),
			Generation: existing.Generation(),
			TableBin:   existing.TableBin(),
			ColumnsBin: columns.NewBin([]columns.Column{
				{ID: "c_12345678", Name: "email", DataType: "string"},
				{ID: "c_87654321", Name: "phone", DataType: "string"},
			}),
		})

		Expect(db.UpdateVault(context.Background(), updated)).To(Succeed())

		result, resultErr := db.GetVault(context.Background(), namespace, vaultID)
		Expect(resultErr).NotTo(HaveOccurred())
		Expect(result.Version()).To(Equal(2))
		Expect(result.ColumnsBin().Columns()).To(HaveLen(2))
	})

	It("returns ErrVaultChanged when using a stale generation", func() {
		vaultID := uuid.NewString()
		db := dbservice.NewDBService(dbClient)

		original := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    vaultID,
			Name:       "customers",
			Version:    1,
			CreateTime: 123456789,
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{ID: "c_12345678", Name: "email", DataType: "string"},
			}),
		})

		Expect(db.CreateVault(context.Background(), original)).To(Succeed())

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		existing, getErr := db.GetVault(context.Background(), namespace, vaultID)
		Expect(getErr).NotTo(HaveOccurred())

		makeUpdated := func(columnName, columnID string) *vault.Set {
			return vault.NewSet(&vault.SetOptions{
				Namespace:  existing.Namespace(),
				VaultID:    existing.VaultID(),
				Name:       existing.Name(),
				Version:    2,
				CreateTime: existing.CreateTime(),
				Generation: existing.Generation(),
				TableBin:   existing.TableBin(),
				ColumnsBin: columns.NewBin([]columns.Column{
					{ID: "c_12345678", Name: "email", DataType: "string"},
					{ID: columnID, Name: columnName, DataType: "string"},
				}),
			})
		}

		firstUpdate := makeUpdated("phone", "c_87654321")
		Expect(db.UpdateVault(context.Background(), firstUpdate)).To(Succeed())

		staleUpdate := makeUpdated("address", "c_abcdefgh")
		updateErr := db.UpdateVault(context.Background(), staleUpdate)

		Expect(updateErr).To(HaveOccurred())
		Expect(errors.Is(updateErr, cerrors.ErrVaultChanged)).To(BeTrue())
	})

	It("returns ErrVaultNotFound when updating a missing vault", func() {
		db := dbservice.NewDBService(dbClient)

		updated := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    uuid.NewString(),
			Name:       "customers",
			Version:    2,
			CreateTime: 123456789,
			Generation: 1,
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{ID: "c_12345678", Name: "email", DataType: "string"},
				{ID: "c_87654321", Name: "phone", DataType: "string"},
			}),
		})

		updateErr := db.UpdateVault(context.Background(), updated)

		Expect(updateErr).To(HaveOccurred())
		Expect(errors.Is(updateErr, cerrors.ErrVaultNotFound)).To(BeTrue())
	})
})
