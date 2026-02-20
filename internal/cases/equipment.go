package cases

import (
	"context"
	"math"

	"github.com/4otis/eq-parsing-service/internal/entity"
	"github.com/4otis/eq-parsing-service/internal/port/repo"
	"go.uber.org/zap"
)

type EquipmentUseCase interface {
	GetWithPagination(ctx context.Context, page, limit int) ([]*entity.EquipmentRecord, error)
	CreateOrUpdateCollection(ctx context.Context, eq []entity.EquipmentRecord) error
}

type EquipmentUseCaseImpl struct {
	repo   repo.EquipmentRepo
	logger *zap.Logger
}

func NewEquipmentUseCase(repo repo.EquipmentRepo, logger *zap.Logger) EquipmentUseCase {
	return &EquipmentUseCaseImpl{
		repo:   repo,
		logger: logger,
	}
}

func (uc *EquipmentUseCaseImpl) GetWithPagination(ctx context.Context, page, limit int) ([]*entity.EquipmentRecord, error) {
	equipments, totalCount, err := uc.repo.ReadWithPagination(ctx, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	uc.logger.Debug("totalPages calculation",
		zap.Int("totalCount", totalCount),
		zap.Int("limit", limit),
		zap.Int("totalPages", totalPages),
	)

	return equipments, nil
}

func (uc *EquipmentUseCaseImpl) CreateOrUpdateCollection(ctx context.Context, eq []entity.EquipmentRecord) error {
	uc.logger.Debug("createOrUpdateCollection",
		zap.Any("equipment", eq),
	)

	err := uc.repo.BulkCreateOrUpdate(ctx, eq)
	if err != nil {
		uc.logger.Error("failed to do bulk createOrUpdate",
			zap.Any("first 3 recs", eq),
			zap.Error(err),
		)
		return err
	}

	return nil
}
