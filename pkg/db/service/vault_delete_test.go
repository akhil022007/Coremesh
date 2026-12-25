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

var _ = Describe("DBService DeleteVault", func() {
	It("deletes an existing vault", func() {
		vaultID := uuid.NewString()

		v := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    vaultID,
			Name:       "customers",
			Version:    1,
			CreateTime: 123456789,
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{
					ID:       "c_12345678",
					Name:     "email",
					DataType: "string",
				},
			}),
		})

		db := dbservice.NewDBService(dbClient)
		Expect(db.CreateVault(context.Background(), v)).To(Succeed())

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		Expect(db.DeleteVault(
			context.Background(),
			namespace,
			vaultID,
		)).To(Succeed())

		// Deleting the same vault again should return ErrVaultNotFound.
		deleteErr := db.DeleteVault(
			context.Background(),
			namespace,
			vaultID,
		)

		Expect(deleteErr).To(HaveOccurred())
		Expect(errors.Is(deleteErr, cerrors.ErrVaultNotFound)).To(BeTrue())
	})
})
