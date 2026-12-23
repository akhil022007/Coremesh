package service

import (
	"context"
	"errors"
	"log"
	"time"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"
	"github.com/abhi022002/Coremesh/pkg/validation"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type VaultService struct {
	coremeshv1.UnimplementedSchemaServiceServer
	db        dbservice.Service
	validator *validation.Validator
	namespace string
}

func NewVaultService(
	db dbservice.Service,
	validator *validation.Validator,
	namespace string,
) *VaultService {
	return &VaultService{
		db:        db,
		validator: validator,
		namespace: namespace,
	}
}

func (s *VaultService) CreateVault(
	ctx context.Context,
	req *coremeshv1.CreateVaultRequest,
) (*coremeshv1.CreateVaultResponse, error) {
	v, err := buildVault(s.namespace, req)
	if err != nil {
		log.Printf("build vault: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgCreateVaultFailed)
	}

	if err := s.validator.ValidateCreateVaultRequest(v); err != nil {
		return nil, err
	}

	if err := s.db.CreateVault(ctx, v); err != nil {
		log.Printf("create vault: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgCreateVaultFailed)
	}

	return &coremeshv1.CreateVaultResponse{
		VaultId: v.VaultID(),
	}, nil
}

func (s *VaultService) GetVault(
	ctx context.Context,
	req *coremeshv1.GetVaultRequest,
) (*coremeshv1.GetVaultResponse, error) {
	if req.GetVaultId() == "" {
		return nil, status.Error(codes.InvalidArgument, cerrors.MsgVaultIDRequired)
	}

	v, err := s.db.GetVault(ctx, s.namespace, req.GetVaultId())
	if err != nil {
		if errors.Is(err, cerrors.ErrVaultNotFound) {
			return nil, status.Errorf(
				codes.NotFound,
				cerrors.MsgVaultNotFound,
				req.GetVaultId(),
			)
		}

		log.Printf("get vault: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgGetVaultFailed)
	}

	return toProto(v), nil
}

func (s *VaultService) DeleteVault(
	ctx context.Context,
	req *coremeshv1.DeleteVaultRequest,
) (*coremeshv1.DeleteVaultResponse, error) {
	if req.GetVaultId() == "" {
		return nil, status.Error(codes.InvalidArgument, cerrors.MsgVaultIDRequired)
	}

	if err := s.db.DeleteVault(ctx, s.namespace, req.GetVaultId()); err != nil {
		if errors.Is(err, cerrors.ErrVaultNotFound) {
			return nil, status.Errorf(
				codes.NotFound,
				cerrors.MsgVaultNotFound,
				req.GetVaultId(),
			)
		}

		log.Printf("delete vault: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgDeleteVaultFailed)
	}

	return &coremeshv1.DeleteVaultResponse{
		VaultId: req.GetVaultId(),
	}, nil
}

func (s *VaultService) ListVaults(
	ctx context.Context,
	req *coremeshv1.ListVaultsRequest,
) (*coremeshv1.ListVaultsResponse, error) {
	limit := int(req.GetLimit())

	if limit == 0 {
		limit = 10
	}

	if limit < 1 || limit > 100 {
		return nil, status.Errorf(
			codes.InvalidArgument,
			cerrors.MsgInvalidLimit,
			limit,
		)
	}

	vaults, err := s.db.ListVaults(ctx, s.namespace, limit)
	if err != nil {
		log.Printf("list vaults: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgListVaultsFailed)
	}

	result := make([]*coremeshv1.GetVaultResponse, 0, len(vaults))

	for _, v := range vaults {
		result = append(result, toProto(v))
	}

	return &coremeshv1.ListVaultsResponse{
		Vaults: result,
	}, nil
}

func (s *VaultService) UpdateVault(
	ctx context.Context,
	req *coremeshv1.UpdateVaultRequest,
) (*coremeshv1.UpdateVaultResponse, error) {
	if req.GetVaultId() == "" {
		return nil, status.Error(codes.InvalidArgument, cerrors.MsgVaultIDRequired)
	}

	existing, err := s.db.GetVault(ctx, s.namespace, req.GetVaultId())
	if err != nil {
		if errors.Is(err, cerrors.ErrVaultNotFound) {
			return nil, status.Errorf(
				codes.NotFound,
				cerrors.MsgVaultNotFound,
				req.GetVaultId(),
			)
		}

		log.Printf("get vault for update: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgUpdateVaultFailed)
	}

	updated, err := buildUpdatedVault(existing, req)
	if err != nil {
		log.Printf("build updated vault: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgUpdateVaultFailed)
	}

	if err := s.validator.ValidateUpdateVaultRequest(existing, updated); err != nil {
		return nil, err
	}

	if err := s.db.UpdateVault(ctx, updated); err != nil {
		if errors.Is(err, cerrors.ErrVaultNotFound) {
			return nil, status.Errorf(
				codes.NotFound,
				cerrors.MsgVaultNotFound,
				req.GetVaultId(),
			)
		}

		if errors.Is(err, cerrors.ErrVaultChanged) {
			return nil, status.Error(codes.Aborted, cerrors.MsgVaultChanged)
		}

		log.Printf("update vault: %v", err)
		return nil, status.Error(codes.Internal, cerrors.MsgUpdateVaultFailed)
	}

	return &coremeshv1.UpdateVaultResponse{
		Vault: toProto(updated),
	}, nil
}

func toProto(v *vault.Set) *coremeshv1.GetVaultResponse {
	result := &coremeshv1.GetVaultResponse{
		VaultId:    v.VaultID(),
		Name:       v.Name(),
		Version:    int32(v.Version()),
		Table:      v.TableBin().Name(),
		CreateTime: timestamppb.New(time.Unix(0, v.CreateTime())),
	}

	for _, col := range v.ColumnsBin().Columns() {
		result.Columns = append(result.Columns, &coremeshv1.Column{
			Name:     col.Name,
			DataType: col.DataType,
		})
	}

	return result
}
