package cases

import (
	"context"
	"fmt"
	"strings"

	"github.com/4otis/eq-parsing-service/internal/entity"
)

type TaskProcessor struct {
	FilePath         string
	Hash             string
	StorageUseCase   StorageUseCase
	EquipmentUseCase EquipmentUseCase
	ReportUseCase    ReportUseCase
}

func (t *TaskProcessor) Process(ctx context.Context) (Task, error) {
	wasCatched, err := t.StorageUseCase.TryToCatchForProcessing(ctx, t.FilePath, t.Hash)
	if err != nil || !wasCatched {
		return nil, fmt.Errorf("failed to catch file for processing: %w", err)
	}

	equipments, err := t.StorageUseCase.ParseTSV(ctx, t.FilePath)
	if err != nil {
		_ = t.StorageUseCase.MarkFailed(ctx, t.FilePath, t.Hash, err.Error())
		err := fmt.Errorf("%w", t.ReportUseCase.CompilePDFWithErr(ctx, extractFilename(t.FilePath), err.Error()))
		return nil, fmt.Errorf("failed to parse TSV: %w", err)
	}

	eq := make([]entity.EquipmentRecord, len(equipments))
	for i, e := range equipments {
		eq[i] = *e
	}
	if err = t.EquipmentUseCase.CreateOrUpdateCollection(ctx, eq); err != nil {
		_ = t.StorageUseCase.MarkFailed(ctx, t.FilePath, t.Hash, err.Error())
		err := fmt.Errorf("%w", t.ReportUseCase.CompilePDFWithErr(ctx, extractFilename(t.FilePath), err.Error()))
		return nil, fmt.Errorf("failed to write in DB: %w", err)
	}

	guidSet := make(map[string]struct{})
	for _, e := range equipments {
		guidSet[e.UnitGUID] = struct{}{}
	}
	guids := make([]string, 0, len(guidSet))
	for guid := range guidSet {
		guids = append(guids, guid)
	}

	if err = t.ReportUseCase.MakeReports(ctx, guids); err != nil {
		return nil, fmt.Errorf("failed to make reports: %w", err)
	}

	if err = t.StorageUseCase.MarkProcessed(ctx, t.FilePath, t.Hash); err != nil {
		return nil, fmt.Errorf("mark processed: %w", err)
	}

	return nil, nil
}

func extractFilename(path string) string {
	if !strings.HasPrefix(path, "data/input/") {
		return ""
	}
	withoutPrefix := strings.TrimPrefix(path, "data/input/")
	return strings.TrimSuffix(withoutPrefix, ".tsv")
}
