package service_test

import (
	"context"
	"errors"
	"time"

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

var _ = Describe("DBService GetVault", func() {
	It("retrieves an existing vault", func() {
		vaultID := uuid.NewString()
		createTime := time.Now().UnixNano()

		v := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    vaultID,
			Name:       "customers",
			Version:    1,
			CreateTime: createTime,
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

		result, getErr := db.GetVault(context.Background(), namespace, vaultID)

		Expect(getErr).NotTo(HaveOccurred())
		Expect(result).NotTo(BeNil())

		Expect(result.VaultID()).To(Equal(vaultID))
		Expect(result.Name()).To(Equal("customers"))
		Expect(result.Version()).To(Equal(1))
		Expect(result.CreateTime()).To(Equal(createTime))

		Expect(result.TableBin()).NotTo(BeNil())
		Expect(result.TableBin().ID()).To(Equal("t_12345678"))
		Expect(result.TableBin().Name()).To(Equal("students"))

		Expect(result.ColumnsBin()).NotTo(BeNil())
		Expect(result.ColumnsBin().Columns()).To(Equal([]columns.Column{
			{
				ID:       "c_12345678",
				Name:     "email",
				DataType: "string",
			},
		}))
	})

	It("returns ErrVaultNotFound when vault does not exist", func() {
		db := dbservice.NewDBService(dbClient)

		result, getErr := db.GetVault(
			context.Background(),
			namespace,
			uuid.NewString(),
		)

		Expect(getErr).To(HaveOccurred())
		Expect(errors.Is(getErr, cerrors.ErrVaultNotFound)).To(BeTrue())
		Expect(result).To(BeNil())
	})
})
