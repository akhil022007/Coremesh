package service

import (
	"context"
	"fmt"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"
	"github.com/abhi022002/Coremesh/pkg/validation"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	aero "github.com/aerospike/aerospike-client-go/v8"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ = Describe("VaultService", func() {
	var vaultService *VaultService

	BeforeEach(func() {
		db := dbservice.NewDBService(dbClient)

		vaultService = NewVaultService(
			db,
			validation.NewValidator(),
			namespace,
		)
	})

	It("should create and persist a vault", func() {
		resp, err := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "test-vault",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
					{Name: "age", DataType: "int"},
				},
			},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp).NotTo(BeNil())
		Expect(resp.GetVaultId()).NotTo(BeEmpty())

		key, keyErr := aero.NewKey(
			namespace,
			entity.VaultSetName,
			resp.GetVaultId(),
		)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		record, getErr := dbClient.Get(nil, key)
		Expect(getErr).NotTo(HaveOccurred())
		Expect(record).NotTo(BeNil())

		Expect(record.Bins[entity.VaultNameBin]).To(Equal("test-vault"))
		Expect(record.Bins[entity.VaultVersionBin]).To(Equal(1))
		Expect(record.Bins[entity.VaultCreateTimeBin]).NotTo(BeZero())

		tableBin, ok := record.Bins[entity.VaultTableBin].(map[interface{}]interface{})
		Expect(ok).To(BeTrue())
		Expect(tableBin["id"]).NotTo(BeEmpty())
		Expect(tableBin["name"]).To(Equal("students"))

		columnsBin, ok := record.Bins[entity.VaultColumnsBin].([]interface{})
		Expect(ok).To(BeTrue())
		Expect(columnsBin).To(HaveLen(2))

		firstColumn, ok := columnsBin[0].(map[interface{}]interface{})
		Expect(ok).To(BeTrue())
		Expect(firstColumn["id"]).NotTo(BeEmpty())
		Expect(firstColumn["name"]).To(Equal("name"))
		Expect(firstColumn["data_type"]).To(Equal("string"))

		secondColumn, ok := columnsBin[1].(map[interface{}]interface{})
		Expect(ok).To(BeTrue())
		Expect(secondColumn["id"]).NotTo(BeEmpty())
		Expect(secondColumn["name"]).To(Equal("age"))
		Expect(secondColumn["data_type"]).To(Equal("int"))

		Expect(firstColumn["id"]).NotTo(Equal(secondColumn["id"]))
	})

	It("should reject duplicate column names", func() {
		_, err := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "duplicate-test",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "Email", DataType: "string"},
					{Name: "email", DataType: "string"},
				},
			},
		)

		Expect(status.Code(err)).To(Equal(codes.InvalidArgument))
		Expect(status.Convert(err).Message()).To(
			Equal(fmt.Sprintf(cerrors.MsgDuplicateColumn, "email")),
		)

		records, scanErr := dbClient.ScanAll(
			nil,
			namespace,
			entity.VaultSetName,
			entity.VaultNameBin,
		)
		Expect(scanErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			records.Close()
		})

		vaultFound := false

		for result := range records.Results() {
			Expect(result.Err).NotTo(HaveOccurred())

			if result.Record != nil &&
				result.Record.Bins[entity.VaultNameBin] == "duplicate-test" {
				vaultFound = true
			}
		}

		Expect(vaultFound).To(BeFalse())
	})

	It("should return Internal when the database client is closed", func() {
		client, clientErr := aero.NewClient("localhost", 3000)
		Expect(clientErr).NotTo(HaveOccurred())

		client.Close()

		db := dbservice.NewDBService(client)
		svc := NewVaultService(
			db,
			validation.NewValidator(),
			namespace,
		)

		_, createErr := svc.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "database-down-test",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
				},
			},
		)

		Expect(createErr).To(HaveOccurred())
		Expect(status.Code(createErr)).To(Equal(codes.Internal))
		Expect(status.Convert(createErr).Message()).To(
			Equal(cerrors.MsgCreateVaultFailed),
		)
	})

	It("should get an existing vault", func() {
		createResp, createErr := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "getvaulttest",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
				},
			},
		)

		Expect(createErr).NotTo(HaveOccurred())

		key, keyErr := aero.NewKey(
			namespace,
			entity.VaultSetName,
			createResp.GetVaultId(),
		)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		resp, getErr := vaultService.GetVault(
			context.Background(),
			&coremeshv1.GetVaultRequest{
				VaultId: createResp.GetVaultId(),
			},
		)

		Expect(getErr).NotTo(HaveOccurred())
		Expect(resp).NotTo(BeNil())
		Expect(resp.GetVaultId()).To(Equal(createResp.GetVaultId()))
		Expect(resp.GetName()).To(Equal("getvaulttest"))
		Expect(resp.GetTable()).To(Equal("students"))
	})

	It("should delete a vault ID", func() {
		resp, err := vaultService.DeleteVault(
			context.Background(),
			&coremeshv1.DeleteVaultRequest{VaultId: "test-id"},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVaultId()).To(Equal("test-id"))
	})

	It("should update a vault's display name, table and columns", func() {
		columns := []*coremeshv1.Column{
			{Name: "name", DataType: "string"},
			{Name: "age", DataType: "int32"},
			{Name: "email", DataType: "string"},
		}

		resp, err := vaultService.UpdateVault(
			context.Background(),
			&coremeshv1.UpdateVaultRequest{
				VaultId:     "vault-1",
				DisplayName: "Updated Vault",
				Table:       "students",
				Columns:     columns,
			},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVault().GetVaultId()).To(Equal("vault-1"))
		Expect(resp.GetVault().GetDisplayName()).To(Equal("Updated Vault"))
		Expect(resp.GetVault().GetTable()).To(Equal("students"))
		Expect(resp.GetVault().GetColumns()).To(Equal(columns))
	})

	It("should list all vaults", func() {
		resp, err := vaultService.ListVaults(
			context.Background(),
			&coremeshv1.ListVaultsRequest{},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVaults()).To(HaveLen(2))
	})
})
