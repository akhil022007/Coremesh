package service

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

var _ = Describe("Record Service", func() {
	var (
		svc *RecordService
		ctx context.Context
	)

	BeforeEach(func() {
		svc = NewRecordService()
		ctx = context.Background()
	})

	Describe("Insert", func() {
		It("creates records with IDs, tokens and echoed data in order", func() {
			data1, err := structpb.NewStruct(map[string]interface{}{
				"name": "Akhil",
				"age":  21,
			})
			Expect(err).NotTo(HaveOccurred())

			data2, err := structpb.NewStruct(map[string]interface{}{
				"name": "Rahul",
				"city": "Delhi",
			})
			Expect(err).NotTo(HaveOccurred())

			req := &coremeshv1.InsertRequest{
				TableName: "students",
				Records: []*coremeshv1.InsertRecordData{
					{Data: data1},
					{Data: data2},
				},
			}

			res, err := svc.Insert(ctx, req)

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(2))

			Expect(res.Records[0].RecordId).To(HavePrefix("r_"))
			Expect(res.Records[1].RecordId).To(HavePrefix("r_"))
			Expect(res.Records[0].RecordId).NotTo(Equal(res.Records[1].RecordId))

			Expect(res.Records[0].Data.AsMap()).To(Equal(data1.AsMap()))
			Expect(res.Records[1].Data.AsMap()).To(Equal(data2.AsMap()))

			Expect(res.Records[0].Tokens).To(HaveLen(2))
			Expect(res.Records[0].Tokens).To(HaveKey("name"))
			Expect(res.Records[0].Tokens).To(HaveKey("age"))

			Expect(res.Records[1].Tokens).To(HaveLen(2))
			Expect(res.Records[1].Tokens).To(HaveKey("name"))
			Expect(res.Records[1].Tokens).To(HaveKey("city"))

			for _, record := range res.Records {
				Expect(record.HttpCode).To(Equal(int32(200)))
				Expect(record.TableName).To(Equal("students"))

				for _, token := range record.Tokens {
					Expect(token).To(HavePrefix("tok_"))
				}
			}
		})
	})

	Describe("Update", func() {
		It("preserves record IDs and generates tokens only for submitted columns", func() {
			data, err := structpb.NewStruct(map[string]interface{}{
				"name": "Updated",
			})
			Expect(err).NotTo(HaveOccurred())

			req := &coremeshv1.UpdateRequest{
				TableName: "students",
				Records: []*coremeshv1.UpdateRecordData{
					{
						RecordId: "r_existing123",
						Data:     data,
					},
				},
			}

			res, err := svc.Update(ctx, req)

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(1))

			record := res.Records[0]
			Expect(record.RecordId).To(Equal("r_existing123"))
			Expect(record.Data.AsMap()).To(Equal(data.AsMap()))
			Expect(record.Tokens).To(HaveLen(1))
			Expect(record.Tokens).To(HaveKey("name"))
			Expect(record.Tokens["name"]).To(HavePrefix("tok_"))
			Expect(record.HttpCode).To(Equal(int32(200)))
			Expect(record.TableName).To(Equal("students"))
		})
	})

	Describe("Get", func() {
		It("returns one fake record for each requested ID", func() {
			ids := []string{"r_one", "r_two", "r_three"}

			res, err := svc.Get(ctx, &coremeshv1.GetRequest{
				TableName: "students",
				RecordIds: ids,
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(3))

			for i, record := range res.Records {
				Expect(record.RecordId).To(Equal(ids[i]))
				Expect(record.Data.AsMap()).To(Equal(map[string]interface{}{
					"name": "fake",
				}))
				Expect(record.Tokens).To(HaveKey("name"))
				Expect(record.Tokens["name"]).To(HavePrefix("tok_"))
				Expect(record.HttpCode).To(Equal(int32(200)))
				Expect(record.TableName).To(Equal("students"))
			}
		})

		It("returns the requested number of fake records", func() {
			res, err := svc.Get(ctx, &coremeshv1.GetRequest{
				TableName: "students",
				Limit:     5,
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(5))

			for _, record := range res.Records {
				Expect(record.RecordId).To(HavePrefix("r_"))
				Expect(record.HttpCode).To(Equal(int32(200)))
			}
		})

		It("defaults to 10 records when limit is zero", func() {
			res, err := svc.Get(ctx, &coremeshv1.GetRequest{
				TableName: "students",
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(10))
		})

		It("accepts the maximum limit of 100", func() {
			res, err := svc.Get(ctx, &coremeshv1.GetRequest{
				TableName: "students",
				Limit:     100,
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(100))
		})

		It("rejects a negative limit", func() {
			_, err := svc.Get(ctx, &coremeshv1.GetRequest{
				TableName: "students",
				Limit:     -1,
			})

			Expect(status.Code(err)).To(Equal(codes.InvalidArgument))
			Expect(status.Convert(err).Message()).To(Equal(
				"limit must be between 1 and 100, got -1",
			))
		})

		It("rejects a limit greater than 100", func() {
			_, err := svc.Get(ctx, &coremeshv1.GetRequest{
				TableName: "students",
				Limit:     101,
			})

			Expect(status.Code(err)).To(Equal(codes.InvalidArgument))
			Expect(status.Convert(err).Message()).To(Equal(
				"limit must be between 1 and 100, got 101",
			))
		})
	})

	Describe("Delete", func() {
		It("returns success for every requested record ID", func() {
			ids := []string{"r_one", "r_two"}

			res, err := svc.Delete(ctx, &coremeshv1.DeleteRequest{
				RecordIds: ids,
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Records).To(HaveLen(2))

			for i, record := range res.Records {
				Expect(record.RecordId).To(Equal(ids[i]))
				Expect(record.HttpCode).To(Equal(int32(200)))
				Expect(record.Error).To(BeEmpty())
			}
		})
	})

	Describe("Detokenize", func() {
		It("returns fake values for every token", func() {
			tokens := []string{"tok_one", "tok_two"}

			res, err := svc.Detokenize(ctx, &coremeshv1.DetokenizeRequest{
				Tokens: tokens,
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(res.Response).To(HaveLen(2))

			for i, record := range res.Response {
				Expect(record.Token).To(Equal(tokens[i]))
				Expect(record.Value.GetStringValue()).To(Equal("fake-value"))
				Expect(record.HttpCode).To(Equal(int32(200)))
				Expect(record.Error).To(BeEmpty())
			}
		})
	})
})
