package cases

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/4otis/eq-parsing-service/internal/entity"
	"github.com/4otis/eq-parsing-service/internal/port/repo"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

var (
	ErrPendingFile    = errors.New("this file has status 'pending'")
	ErrProcessingFile = errors.New("this file has status 'processing'")
	ErrFailedFile     = errors.New("this file has status 'failed'")
	ErrProcessedFile  = errors.New("this file has status 'processed'")
)

var expectedHeader = []string{
	"n", "mqtt", "invid", "unit_guid", "msg_id", "text",
	"context", "class", "level", "area", "addr", "block",
	"type", "bit", "invert_bit",
}

type StorageUseCase interface {
	CalcHash(ctx context.Context, filename string) (string, error)
	ParseTSV(ctx context.Context, filename string) ([]*entity.EquipmentRecord, error)
	AddNewFile(ctx context.Context, filename, hash string) error
	MarkFailed(ctx context.Context, filename, hash, errorMsg string) error
	MarkProcessed(ctx context.Context, filename, hash string) error
	TryToCatchForProcessing(ctx context.Context, filename, hash string) (bool, error)
}

type StorageUseCaseImpl struct {
	fileRepo repo.FileRepo
	logger   *zap.Logger
}

func NewStorageUseCase(fileRepo repo.FileRepo, logger *zap.Logger) *StorageUseCaseImpl {
	return &StorageUseCaseImpl{
		fileRepo: fileRepo,
		logger:   logger,
	}
}

func (uc *StorageUseCaseImpl) CalcHash(ctx context.Context, filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		uc.logger.Error("failed to open file while calcing hash",
			zap.String("filename", filename),
			zap.Error(err),
		)
		return "", err

	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		uc.logger.Error("failed to calc hash",
			zap.String("filename", filename),
			zap.Error(err),
		)
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func (uc *StorageUseCaseImpl) AddNewFile(ctx context.Context, filename, hash string) error {
	status, err := uc.fileRepo.ReadStatus(ctx, filename, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			uc.logger.Debug("try to create pending file", zap.String("filename", filename))
			err = uc.fileRepo.Create(ctx, filename, hash)
			if err != nil {
				uc.logger.Error("failed to create pending file", zap.Error(err))
				return err
			}
		} else {
			uc.logger.Error("failed to read status while adding new file",
				zap.String("filename", filename),
				zap.String("hash", hash),
				zap.Error(err),
			)
			return err
		}
	}

	uc.logger.Debug("check file status",
		zap.String("filename", filename),
		zap.String("hash", hash),
		zap.String("status", status),
	)

	switch status {
	case "processed":
		return ErrProcessedFile
	case "processing":
		return ErrProcessingFile
	case "failed":
		return ErrFailedFile
	case "pending":
		return ErrPendingFile
	}

	return nil
}

func (uc *StorageUseCaseImpl) ParseTSV(ctx context.Context, filename string) ([]*entity.EquipmentRecord, error) {
	uc.logger.Debug("start parsing TSV",
		zap.String("filename", filename),
	)

	file, err := os.Open(filename)
	if err != nil {
		uc.logger.Error("failed to open file before parsing .tsv",
			zap.String("filename", filename),
			zap.Error(err),
		)
		return nil, err

	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReader(file))
	reader.Comma = '\t'
	reader.Comment = '#'
	reader.FieldsPerRecord = len(expectedHeader)

	headers, err := reader.Read()
	if err != nil {
		uc.logger.Error("failed to read headers",
			zap.String("filename", filename),
			zap.Strings("headers", headers),
		)
		return nil, err
	}

	if err := validateHeader(headers); err != nil {
		uc.logger.Error("invalid headers",
			zap.String("filename", filename),
			zap.Strings("headers", headers),
		)
		return nil, fmt.Errorf("invalid headers: %w", err)
	}

	var records []*entity.EquipmentRecord
	lineNum := 1
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		lineNum++

		rec, err := parseRow(row)
		if err != nil {
			uc.logger.Warn("skipping malformed row",
				zap.Int("line", lineNum),
				zap.Error(err))
			return nil, fmt.Errorf("failed to parse .tsv with name (%v) invalid row (line: %v): %w",
				filename, lineNum, err)
		}
		records = append(records, rec)
	}

	uc.logger.Debug("finishing parsing TSV",
		zap.String("filename", filename),
	)

	return records, nil

}

func (uc *StorageUseCaseImpl) MarkFailed(ctx context.Context, filename, hash, errorMsg string) error {
	err := uc.fileRepo.MarkFailed(ctx, filename, hash, errorMsg)
	if err != nil {
		uc.logger.Error("failed to mark failed",
			zap.String("filename", filename),
			zap.String("hash", hash),
			zap.String("errorMsg", errorMsg),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (uc *StorageUseCaseImpl) MarkProcessed(ctx context.Context, filename, hash string) error {
	err := uc.fileRepo.MarkProcessed(ctx, filename, hash)
	if err != nil {
		uc.logger.Error("failed to mark failed",
			zap.String("filename", filename),
			zap.String("hash", hash),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (uc *StorageUseCaseImpl) TryToCatchForProcessing(ctx context.Context, filename, hash string) (bool, error) {

	wasCatched, err := uc.fileRepo.TryToCatchForProcessing(ctx, filename, hash)
	if err != nil {
		uc.logger.Debug("failed to update with condition",
			zap.String("filename", filename),
			zap.String("hash", hash),
			zap.Error(err),
		)
		return wasCatched, err
	}
	if wasCatched {
		uc.logger.Debug("sucessfully catched file for processing",
			zap.String("filename", filename),
			zap.String("hash", hash),
		)
	}
	return wasCatched, nil
}

func validateHeader(h []string) error {
	if len(h) != len(expectedHeader) {
		return fmt.Errorf("expected %d columns, got %d", len(expectedHeader), len(h))
	}
	for i, col := range expectedHeader {
		if strings.TrimSpace(h[i]) != col {
			return fmt.Errorf("column %d: expected %q, got %q", i+1, col, h[i])
		}
	}
	return nil
}

func parseRow(fields []string) (*entity.EquipmentRecord, error) {
	data := make([]string, len(expectedHeader))
	for i, f := range fields {
		if i < len(data) {
			data[i] = strings.TrimSpace(f)
		}
	}

	n := 0
	if data[0] != "" {
		nVal, err := strconv.Atoi(data[0])
		if err != nil {
			return nil, fmt.Errorf("parse n: %w", err)
		}
		n = nVal
	}

	level := 0
	if data[8] != "" {
		lVal, err := strconv.Atoi(data[8])
		if err != nil {
			return nil, fmt.Errorf("parse level: %w", err)
		}
		level = lVal
	}

	bit := 0
	if data[13] != "" {
		bVal, err := strconv.Atoi(data[13])
		if err != nil {
			return nil, fmt.Errorf("parse bit: %w", err)
		}
		bit = bVal
	}

	invertBit := false
	if data[14] != "" {
		switch data[14] {
		case "true":
			invertBit = true
		case "false":
			invertBit = false
		default:
			return nil, fmt.Errorf("parse invert_bit: expected 'true' or 'false', got %v", data[14])
		}
	}

	return &entity.EquipmentRecord{
		N:         n,
		MQTT:      data[1],
		InvID:     data[2],
		UnitGUID:  data[3],
		MsgID:     data[4],
		Text:      data[5],
		Context:   data[6],
		Class:     data[7],
		Level:     level,
		Area:      data[9],
		Addr:      data[10],
		Block:     data[11],
		Type:      data[12],
		Bit:       bit,
		InvertBit: invertBit,
	}, nil
}
