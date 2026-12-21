package service

import (
	"context"
	"log"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"
	"github.com/abhi022002/Coremesh/pkg/validation"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

// CreateVault creates and persists a new vault.
func (s *VaultService) CreateVault(
	ctx context.Context,
	req *coremeshv1.CreateVaultRequest,
) (*coremeshv1.CreateVaultResponse, error) {

	v, err := buildVault(s.namespace, req)
	if err != nil {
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

// GetVault retrieves a vault.
func (s *VaultService) GetVault(
	ctx context.Context,
	req *coremeshv1.GetVaultRequest,
) (*coremeshv1.GetVaultResponse, error) {

	v, err := s.db.GetVault(ctx, s.namespace, req.GetVaultId())
	if err != nil {
		log.Printf("get vault: %v", err)
		return nil, status.Error(codes.NotFound, "vault not found")
	}

	return &coremeshv1.GetVaultResponse{
		VaultId: v.VaultID(),
		Name:    v.Name(),
		Table:   v.TableBin().Name(),
	}, nil
}

// DeleteVault deletes a vault.
func (s *VaultService) DeleteVault(
	ctx context.Context,
	req *coremeshv1.DeleteVaultRequest,
) (*coremeshv1.DeleteVaultResponse, error) {
	return &coremeshv1.DeleteVaultResponse{
		VaultId: req.GetVaultId(),
	}, nil
}

// UpdateVault updates an existing vault.
func (s *VaultService) UpdateVault(
	ctx context.Context,
	req *coremeshv1.UpdateVaultRequest,
) (*coremeshv1.UpdateVaultResponse, error) {
	return &coremeshv1.UpdateVaultResponse{
		Vault: &coremeshv1.GetVaultResponse{
			VaultId:     req.GetVaultId(),
			DisplayName: req.GetDisplayName(),
			Table:       req.GetTable(),
			Columns:     req.GetColumns(),
		},
	}, nil
}

// ListVaults lists vaults.
func (s *VaultService) ListVaults(
	ctx context.Context,
	req *coremeshv1.ListVaultsRequest,
) (*coremeshv1.ListVaultsResponse, error) {
	return &coremeshv1.ListVaultsResponse{
		Vaults: []*coremeshv1.GetVaultResponse{
			{
				VaultId: "vault-1",
				Name:    "Vault 1",
			},
			{
				VaultId: "vault-2",
				Name:    "Vault 2",
			},
		},
	}, nil
}
