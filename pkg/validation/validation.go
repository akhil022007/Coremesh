package validation

import (
	"regexp"
	"strings"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

var validName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func (v *Validator) ValidateCreateVaultRequest(s *vault.Set) error {
	if s == nil {
		return status.Error(codes.InvalidArgument, "vault is required")
	}

	if s.Name() == "" {
		return status.Error(codes.InvalidArgument, cerrors.MsgVaultNameRequired)
	}

	if s.TableBin() == nil || s.TableBin().Name() == "" {
		return status.Error(codes.InvalidArgument, cerrors.MsgTableNameRequired)
	}

	if !validName.MatchString(s.TableBin().Name()) {
		return status.Errorf(
			codes.InvalidArgument,
			cerrors.MsgInvalidTableName,
			s.TableBin().Name(),
		)
	}

	if s.ColumnsBin() == nil || len(s.ColumnsBin().Columns()) == 0 {
		return status.Error(codes.InvalidArgument, cerrors.MsgColumnsRequired)
	}

	usedNames := make(map[string]struct{})
	usedIDs := make(map[string]struct{})

	for _, col := range s.ColumnsBin().Columns() {
		if col.Name == "" {
			return status.Error(codes.InvalidArgument, cerrors.MsgColumnNameRequired)
		}

		if !validName.MatchString(col.Name) {
			return status.Errorf(
				codes.InvalidArgument,
				cerrors.MsgInvalidColumnName,
				col.Name,
			)
		}

		// Accept only the exact lowercase data types.
		switch col.DataType {
		case "string", "int", "float", "bool":
		default:
			return status.Errorf(
				codes.InvalidArgument,
				cerrors.MsgInvalidDataType,
				col.Name,
				col.DataType,
			)
		}

		name := strings.ToLower(col.Name)
		if _, exists := usedNames[name]; exists {
			return status.Errorf(
				codes.InvalidArgument,
				cerrors.MsgDuplicateColumn,
				name,
			)
		}
		usedNames[name] = struct{}{}

		if col.ID == "" {
			return status.Errorf(
				codes.InvalidArgument,
				cerrors.MsgMissingID,
				"column",
			)
		}

		if _, exists := usedIDs[col.ID]; exists {
			return status.Errorf(
				codes.InvalidArgument,
				cerrors.MsgDuplicateColumnID,
				col.ID,
			)
		}
		usedIDs[col.ID] = struct{}{}
	}

	if s.VaultID() == "" {
		return status.Errorf(codes.InvalidArgument, cerrors.MsgMissingID, "vault")
	}

	if s.TableBin().ID() == "" {
		return status.Errorf(codes.InvalidArgument, cerrors.MsgMissingID, "table")
	}

	if s.Version() != 1 {
		return status.Errorf(
			codes.InvalidArgument,
			cerrors.MsgInvalidVersion,
			s.Version(),
		)
	}

	if s.CreateTime() <= 0 {
		return status.Error(codes.InvalidArgument, cerrors.MsgInvalidCreateTime)
	}

	return nil
}
