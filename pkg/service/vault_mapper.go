package service

import (
	"time"

	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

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
