package repo

import (
	"context"

	"github.com/4otis/eq-parsing-service/internal/entity"
)

type EquipmentRepo interface {
	Create(ctx context.Context, eq entity.EquipmentRecord) error
	CreateOrUpdate(ctx context.Context, eq entity.EquipmentRecord) error
	BulkCreateOrUpdate(ctx context.Context, records []entity.EquipmentRecord) error
	ReadByGUID(ctx context.Context, guid string) ([]*entity.EquipmentRecord, error)
	ReadWithPagination(ctx context.Context, page, limit int) ([]*entity.EquipmentRecord, int, error)
}
