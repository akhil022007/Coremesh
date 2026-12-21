package validation_test

import (
	"fmt"
	"time"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
	"github.com/abhi022002/Coremesh/pkg/validation"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ = Describe("Vault Validator", func() {
	var (
		validator  *validation.Validator
		validVault *vault.Set
	)

	BeforeEach(func() {
		validator = validation.NewValidator()
		validVault = vault.NewSet(&vault.SetOptions{
			Namespace:  "coremesh",
			VaultID:    "vault-123",
			Name:       "customers",
			Version:    1,
			CreateTime: time.Now().UnixNano(),
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{ID: "c_12345678", Name: "first_name", DataType: "string"},
			}),
		})
	})

	It("accepts a valid vault", func() {
		Expect(validator.ValidateCreateVaultRequest(validVault)).To(Succeed())
	})

	It("rejects an empty vault name", func() {
		s := makeSet("", "students", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, cerrors.MsgVaultNameRequired)
	})

	It("rejects an empty table name", func() {
		s := makeSet("customers", "", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, cerrors.MsgTableNameRequired)
	})

	It("rejects an invalid table name", func() {
		s := makeSet("customers", "my table", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgInvalidTableName, "my table"))
	})

	It("rejects missing columns", func() {
		s := makeSet("customers", "students", nil, 1, 1)
		expectInvalid(s, cerrors.MsgColumnsRequired)
	})

	It("rejects an empty column name", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, cerrors.MsgColumnNameRequired)
	})

	It("rejects invalid column names", func() {
		for _, name := range []string{"first name", "e-mail"} {
			s := makeSet("customers", "students", []columns.Column{
				{ID: "c_12345678", Name: name, DataType: "string"},
			}, 1, 1)
			expectInvalid(s, fmt.Sprintf(cerrors.MsgInvalidColumnName, name))
		}
	})

	It("rejects unknown data types", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "date"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgInvalidDataType, "email", "date"))
	})

	It("rejects uppercase data types", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "STRING"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgInvalidDataType, "email", "STRING"))
	})

	It("rejects mixed-case data types", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "String"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgInvalidDataType, "email", "String"))
	})

	It("accepts all supported lowercase data types", func() {
		for _, dataType := range []string{"string", "int", "float", "bool"} {
			s := makeSet("customers", "students", []columns.Column{
				{ID: "c_12345678", Name: "email", DataType: dataType},
			}, 1, 1)

			Expect(validator.ValidateCreateVaultRequest(s)).To(Succeed())
		}
	})

	It("rejects duplicate column names case-insensitively", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", Name: "Email", DataType: "string"},
			{ID: "c_87654321", Name: "email", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgDuplicateColumn, "email"))
	})

	It("rejects missing column IDs", func() {
		s := makeSet("customers", "students", []columns.Column{
			{Name: "email", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgMissingID, "column"))
	})

	It("rejects duplicate column IDs", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "string"},
			{ID: "c_12345678", Name: "phone", DataType: "string"},
		}, 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgDuplicateColumnID, "c_12345678"))
	})

	It("rejects missing vault ID", func() {
		s := makeSetWithIDs("", "t_12345678", 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgMissingID, "vault"))
	})

	It("rejects missing table ID", func() {
		s := makeSetWithIDs("vault-123", "", 1, 1)
		expectInvalid(s, fmt.Sprintf(cerrors.MsgMissingID, "table"))
	})

	It("rejects versions other than 1", func() {
		for _, version := range []int{0, 2} {
			s := makeSet("customers", "students", []columns.Column{
				{ID: "c_12345678", Name: "email", DataType: "string"},
			}, version, 1)
			expectInvalid(s, fmt.Sprintf(cerrors.MsgInvalidVersion, version))
		}
	})

	It("rejects zero creation time", func() {
		s := makeSet("customers", "students", []columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "string"},
		}, 1, 0)
		expectInvalid(s, cerrors.MsgInvalidCreateTime)
	})
})

func makeSet(name, tableName string, cols []columns.Column, version int, createTime int64) *vault.Set {
	return vault.NewSet(&vault.SetOptions{
		Namespace:  "coremesh",
		VaultID:    "vault-123",
		Name:       name,
		Version:    version,
		CreateTime: createTime,
		TableBin:   table.NewBin("t_12345678", tableName),
		ColumnsBin: columns.NewBin(cols),
	})
}

func makeSetWithIDs(vaultID, tableID string, version int, createTime int64) *vault.Set {
	return vault.NewSet(&vault.SetOptions{
		Namespace:  "coremesh",
		VaultID:    vaultID,
		Name:       "customers",
		Version:    version,
		CreateTime: createTime,
		TableBin:   table.NewBin(tableID, "students"),
		ColumnsBin: columns.NewBin([]columns.Column{
			{ID: "c_12345678", Name: "email", DataType: "string"},
		}),
	})
}

func expectInvalid(s *vault.Set, message string) {
	err := validation.NewValidator().ValidateCreateVaultRequest(s)
	Expect(status.Code(err)).To(Equal(codes.InvalidArgument))
	Expect(status.Convert(err).Message()).To(Equal(message))
}
