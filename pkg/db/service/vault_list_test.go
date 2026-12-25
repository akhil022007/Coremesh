package service_test

import (
	"context"

	"github.com/google/uuid"

	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"

	aero "github.com/aerospike/aerospike-client-go/v8"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DBService ListVaults", func() {
	It("returns at most the requested limit", func() {
		db := dbservice.NewDBService(dbClient)

		for i := 0; i < 3; i++ {
			vaultID := uuid.NewString()

			v := vault.NewSet(&vault.SetOptions{
				Namespace:  namespace,
				VaultID:    vaultID,
				Name:       "customers",
				Version:    1,
				CreateTime: int64(i + 100),
				TableBin:   table.NewBin("t_12345678", "students"),
				ColumnsBin: columns.NewBin([]columns.Column{
					{
						ID:       "c_12345678",
						Name:     "email",
						DataType: "string",
					},
				}),
			})

			Expect(db.CreateVault(context.Background(), v)).To(Succeed())

			key, err := aero.NewKey(namespace, entity.VaultSetName, vaultID)
			Expect(err).NotTo(HaveOccurred())

			DeferCleanup(func() {
				_, deleteErr := dbClient.Delete(nil, key)
				Expect(deleteErr).NotTo(HaveOccurred())
			})
		}

		result, err := db.ListVaults(context.Background(), namespace, 2)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(HaveLen(2))
	})

	It("returns all available vaults when limit is greater than the count", func() {
		db := dbservice.NewDBService(dbClient)

		for i := 0; i < 3; i++ {
			vaultID := uuid.NewString()

			v := vault.NewSet(&vault.SetOptions{
				Namespace:  namespace,
				VaultID:    vaultID,
				Name:       "customers",
				Version:    1,
				CreateTime: int64(i + 200),
				TableBin:   table.NewBin("t_12345678", "students"),
				ColumnsBin: columns.NewBin([]columns.Column{
					{
						ID:       "c_12345678",
						Name:     "email",
						DataType: "string",
					},
				}),
			})

			Expect(db.CreateVault(context.Background(), v)).To(Succeed())

			key, err := aero.NewKey(namespace, entity.VaultSetName, vaultID)
			Expect(err).NotTo(HaveOccurred())

			DeferCleanup(func() {
				_, deleteErr := dbClient.Delete(nil, key)
				Expect(deleteErr).NotTo(HaveOccurred())
			})
		}

		result, err := db.ListVaults(context.Background(), namespace, 100)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(HaveLen(3))
	})
})
