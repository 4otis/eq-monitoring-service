package cases

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var _ Task = (*TaskScanner)(nil)

type TaskScanner struct {
	FilePath         string
	StorageUseCase   StorageUseCase
	EquimpentUseCase EquipmentUseCase
	ReportUseCase    ReportUseCase
}

func ScanTSVDir(ctx context.Context,
	signalCh <-chan struct{},
	outputCh chan Task,
	inputDir string,
	storageUseCase StorageUseCase,
	equimpentUseCase EquipmentUseCase,
	reportUseCase ReportUseCase,
) error {
	for {
		select {
		case <-signalCh:
			files, err := os.ReadDir(inputDir)
			if err != nil {
				return err
			}

			for _, f := range files {
				if f.IsDir() {
					continue
				}
				path := filepath.Join(inputDir, f.Name())
				task := &TaskScanner{
					FilePath:         path,
					StorageUseCase:   storageUseCase,
					EquimpentUseCase: equimpentUseCase,
					ReportUseCase:    reportUseCase,
				}
				select {
				case outputCh <- task:
				case <-ctx.Done():
					return nil
				}
			}
		case <-ctx.Done():
			return nil
		}
	}
}

func ScanTSVDirWithTicker(
	ctx context.Context,
	outputCh chan Task,
	inputDir string,
	storageUseCase StorageUseCase,
	equipmentUseCase EquipmentUseCase,
	reportUseCase ReportUseCase,
) error {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			files, err := os.ReadDir(inputDir)
			if err != nil {
				return err
			}

			for _, f := range files {
				if f.IsDir() {
					continue
				}
				path := filepath.Join(inputDir, f.Name())
				task := &TaskScanner{
					FilePath:         path,
					StorageUseCase:   storageUseCase,
					EquimpentUseCase: equipmentUseCase,
					ReportUseCase:    reportUseCase,
				}

				select {
				case outputCh <- task:
				case <-ctx.Done():
					return nil
				}
			}

		case <-ctx.Done():
			return nil
		}
	}
}

func (t *TaskScanner) Process(ctx context.Context) (Task, error) {

	hash, err := t.StorageUseCase.CalcHash(ctx, t.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to calc hash: %w", err)
	}

	err = t.StorageUseCase.AddNewFile(ctx, t.FilePath, hash)
	if err != nil {
		return nil, fmt.Errorf("failed to add file: %w", err)
	}

	return &TaskProcessor{
		FilePath:         t.FilePath,
		Hash:             hash,
		StorageUseCase:   t.StorageUseCase,
		EquipmentUseCase: t.EquimpentUseCase,
		ReportUseCase:    t.ReportUseCase,
	}, nil
}
