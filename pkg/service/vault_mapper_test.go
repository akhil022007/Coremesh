package service

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
)

var _ = Describe("Vault Mapper", func() {
	It("maps a vault entity to a proto response correctly", func() {
		req := &coremeshv1.CreateVaultRequest{
			Name:  "customers",
			Table: "students",
			Columns: []*coremeshv1.Column{
				{Name: "name", DataType: "string"},
				{Name: "age", DataType: "int"},
			},
		}

		v, err := buildVault("coremesh", req)
		Expect(err).NotTo(HaveOccurred())

		result := toProto(v)

		Expect(result).NotTo(BeNil())
		Expect(result.VaultId).To(Equal(v.VaultID()))
		Expect(result.Name).To(Equal("customers"))
		Expect(result.Version).To(Equal(int32(1)))
		Expect(result.Table).To(Equal("students"))

		Expect(result.Columns).To(HaveLen(2))
		Expect(result.Columns[0].Name).To(Equal("name"))
		Expect(result.Columns[0].DataType).To(Equal("string"))
		Expect(result.Columns[1].Name).To(Equal("age"))
		Expect(result.Columns[1].DataType).To(Equal("int"))

		Expect(result.CreateTime.AsTime().UnixNano()).To(Equal(v.CreateTime()))

		// Internal table and column IDs must not appear in the response.
		Expect(result.Table).NotTo(Equal(v.TableBin().ID()))

		for _, col := range result.Columns {
			for _, internalCol := range v.ColumnsBin().Columns() {
				Expect(col.Name).NotTo(Equal(internalCol.ID))
			}
		}
	})
})
