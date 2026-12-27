package service

import (
	"context"

	coremesherrors "github.com/abhi022002/Coremesh/internal/errors"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type RecordService struct {
	coremeshv1.UnimplementedRecordServiceServer
}

func NewRecordService() *RecordService {
	return &RecordService{}
}

func generateTokens(data *structpb.Struct) (map[string]string, error) {
	tokens := make(map[string]string)

	if data == nil {
		return tokens, nil
	}

	for column := range data.GetFields() {
		token, err := generateID("tok_")
		if err != nil {
			return nil, err
		}

		tokens[column] = token
	}

	return tokens, nil
}

func (s *RecordService) Insert(
	_ context.Context,
	req *coremeshv1.InsertRequest,
) (*coremeshv1.InsertResponse, error) {
	response := &coremeshv1.InsertResponse{}

	for _, record := range req.GetRecords() {
		recordID, err := generateID("r_")
		if err != nil {
			return nil, err
		}

		tokens, err := generateTokens(record.GetData())
		if err != nil {
			return nil, err
		}

		response.Records = append(response.Records, &coremeshv1.RecordResponseObject{
			RecordId:  recordID,
			Tokens:    tokens,
			Data:      record.GetData(),
			HttpCode:  200,
			TableName: req.GetTableName(),
		})
	}

	return response, nil
}

func (s *RecordService) Update(
	_ context.Context,
	req *coremeshv1.UpdateRequest,
) (*coremeshv1.UpdateResponse, error) {
	response := &coremeshv1.UpdateResponse{}

	for _, record := range req.GetRecords() {
		tokens, err := generateTokens(record.GetData())
		if err != nil {
			return nil, err
		}

		response.Records = append(response.Records, &coremeshv1.RecordResponseObject{
			RecordId:  record.GetRecordId(),
			Tokens:    tokens,
			Data:      record.GetData(),
			HttpCode:  200,
			TableName: req.GetTableName(),
		})
	}

	return response, nil
}

func (s *RecordService) Get(
	_ context.Context,
	req *coremeshv1.GetRequest,
) (*coremeshv1.GetResponse, error) {
	response := &coremeshv1.GetResponse{}

	if len(req.GetRecordIds()) > 0 {
		for _, recordID := range req.GetRecordIds() {
			record, err := buildFakeRecord(recordID, req.GetTableName())
			if err != nil {
				return nil, err
			}

			response.Records = append(response.Records, record)
		}

		return response, nil
	}

	limit := req.GetLimit()
	if limit == 0 {
		limit = 10
	}

	if limit < 1 || limit > 100 {
		return nil, status.Errorf(
			codes.InvalidArgument,
			coremesherrors.MsgInvalidLimit,
			limit,
		)
	}

	for i := int32(0); i < limit; i++ {
		recordID, err := generateID("r_")
		if err != nil {
			return nil, err
		}

		record, err := buildFakeRecord(recordID, req.GetTableName())
		if err != nil {
			return nil, err
		}

		response.Records = append(response.Records, record)
	}

	return response, nil
}

func buildFakeRecord(
	recordID string,
	tableName string,
) (*coremeshv1.RecordResponseObject, error) {
	data, err := structpb.NewStruct(map[string]interface{}{
		"name": "fake",
	})
	if err != nil {
		return nil, err
	}

	tokens, err := generateTokens(data)
	if err != nil {
		return nil, err
	}

	return &coremeshv1.RecordResponseObject{
		RecordId:  recordID,
		Tokens:    tokens,
		Data:      data,
		HttpCode:  200,
		TableName: tableName,
	}, nil
}

func (s *RecordService) Delete(
	_ context.Context,
	req *coremeshv1.DeleteRequest,
) (*coremeshv1.DeleteResponse, error) {
	response := &coremeshv1.DeleteResponse{}

	for _, recordID := range req.GetRecordIds() {
		response.Records = append(response.Records, &coremeshv1.DeleteResponseObject{
			RecordId: recordID,
			HttpCode: 200,
		})
	}

	return response, nil
}

func (s *RecordService) Detokenize(
	_ context.Context,
	req *coremeshv1.DetokenizeRequest,
) (*coremeshv1.DetokenizeResponse, error) {
	response := &coremeshv1.DetokenizeResponse{}

	for _, token := range req.GetTokens() {
		response.Response = append(response.Response, &coremeshv1.DetokenizeResponseObject{
			Token:    token,
			Value:    structpb.NewStringValue("fake-value"),
			HttpCode: 200,
		})
	}

	return response, nil
}
