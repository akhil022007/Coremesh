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

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, resp.GetVaultId())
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
			Expect(records.Close()).To(Succeed())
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
		svc := NewVaultService(db, validation.NewValidator(), namespace)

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

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, createResp.GetVaultId())
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		resp, getErr := vaultService.GetVault(
			context.Background(),
			&coremeshv1.GetVaultRequest{VaultId: createResp.GetVaultId()},
		)

		Expect(getErr).NotTo(HaveOccurred())
		Expect(resp).NotTo(BeNil())
		Expect(resp.GetVaultId()).To(Equal(createResp.GetVaultId()))
		Expect(resp.GetName()).To(Equal("getvaulttest"))
		Expect(resp.GetTable()).To(Equal("students"))
		Expect(resp.GetVersion()).To(Equal(int32(1)))
		Expect(resp.GetColumns()).To(HaveLen(1))
		Expect(resp.GetCreateTime()).NotTo(BeNil())
	})

	It("should delete an existing vault", func() {
		createResp, createErr := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "delete-test",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
				},
			},
		)
		Expect(createErr).NotTo(HaveOccurred())

		vaultID := createResp.GetVaultId()

		resp, deleteErr := vaultService.DeleteVault(
			context.Background(),
			&coremeshv1.DeleteVaultRequest{VaultId: vaultID},
		)

		Expect(deleteErr).NotTo(HaveOccurred())
		Expect(resp.GetVaultId()).To(Equal(vaultID))

		_, getErr := vaultService.GetVault(
			context.Background(),
			&coremeshv1.GetVaultRequest{VaultId: vaultID},
		)
		Expect(status.Code(getErr)).To(Equal(codes.NotFound))
	})

	It("should update a vault by adding a column", func() {
		createResp, createErr := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "update-test",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
					{Name: "email", DataType: "string"},
				},
			},
		)
		Expect(createErr).NotTo(HaveOccurred())

		vaultID := createResp.GetVaultId()

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		resp, updateErr := vaultService.UpdateVault(
			context.Background(),
			&coremeshv1.UpdateVaultRequest{
				VaultId: vaultID,
				Table:   "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
					{Name: "email", DataType: "string"},
					{Name: "phone", DataType: "string"},
				},
			},
		)

		Expect(updateErr).NotTo(HaveOccurred())
		Expect(resp).NotTo(BeNil())
		Expect(resp.GetVault().GetVaultId()).To(Equal(vaultID))
		Expect(resp.GetVault().GetVersion()).To(Equal(int32(2)))
		Expect(resp.GetVault().GetTable()).To(Equal("students"))
		Expect(resp.GetVault().GetColumns()).To(HaveLen(3))
	})

	It("should reject changing an existing column's data type", func() {
		createResp, createErr := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "datatype-update-test",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "email", DataType: "string"},
				},
			},
		)
		Expect(createErr).NotTo(HaveOccurred())

		vaultID := createResp.GetVaultId()

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(keyErr).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		_, updateErr := vaultService.UpdateVault(
			context.Background(),
			&coremeshv1.UpdateVaultRequest{
				VaultId: vaultID,
				Table:   "students",
				Columns: []*coremeshv1.Column{
					{Name: "email", DataType: "int"},
					{Name: "phone", DataType: "string"},
				},
			},
		)

		Expect(updateErr).To(HaveOccurred())
		Expect(status.Code(updateErr)).To(Equal(codes.InvalidArgument))
		Expect(status.Convert(updateErr).Message()).To(
			Equal(fmt.Sprintf(cerrors.MsgColumnTypeChanged, "email", "string", "int")),
		)
	})

	It("should list vaults with the requested limit", func() {
		var keys []*aero.Key

		for i := 0; i < 2; i++ {
			createResp, createErr := vaultService.CreateVault(
				context.Background(),
				&coremeshv1.CreateVaultRequest{
					Name:  fmt.Sprintf("list-test-%d", i),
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
			keys = append(keys, key)
		}

		DeferCleanup(func() {
			for _, key := range keys {
				_, deleteErr := dbClient.Delete(nil, key)
				Expect(deleteErr).NotTo(HaveOccurred())
			}
		})

		resp, listErr := vaultService.ListVaults(
			context.Background(),
			&coremeshv1.ListVaultsRequest{Limit: 2},
		)

		Expect(listErr).NotTo(HaveOccurred())
		Expect(resp.GetVaults()).To(HaveLen(2))
	})
})
