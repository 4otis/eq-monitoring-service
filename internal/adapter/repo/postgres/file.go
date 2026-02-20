package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/4otis/eq-parsing-service/internal/port/repo"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ repo.FileRepo = (*FileRepo)(nil)

type FileRepo struct {
	pool *pgxpool.Pool
}

func NewFileRepo(pool *pgxpool.Pool) *FileRepo {
	return &FileRepo{
		pool: pool,
	}
}

func (r *FileRepo) Create(ctx context.Context, filename, hash string) error {
	query := `
	INSERT INTO processed_files (
		filename, file_hash, status
	) VALUES (
		$1, $2, $3
	);
	`

	_, err := r.pool.Exec(ctx, query,
		filename, hash, "pending",
	)
	if err != nil {
		return fmt.Errorf("failed to insert file with status='pending' into processed_files: %w", err)
	}

	return nil
}

func (r *FileRepo) ReadStatus(ctx context.Context, filename, hash string) (string, error) {
	query := `
	SELECT status
	FROM processed_files
    WHERE filename=$1 AND file_hash=$2;
	`

	var status string
	err := r.pool.QueryRow(ctx, query, filename, hash).Scan(&status)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", err // тогда создаем запись status='pending'
		}
		return "", err
	}
	// return status == "processed", nil
	return status, nil
}

func (r *FileRepo) MarkPending(ctx context.Context, filename, hash string) error {
	return nil
}

func (r *FileRepo) MarkFailed(ctx context.Context, filename, hash, errorMsg string) error {
	query := `
	INSERT INTO processed_files (
		filename, file_hash, status, error_message
	) VALUES (
		$1, $2, 'failed', $3
	)
    ON CONFLICT (filename, file_hash) DO UPDATE SET
            status = 'failed',
            error_message = $3,
            updated_at = NOW();
	`

	_, err := r.pool.Exec(ctx, query,
		filename, hash, errorMsg,
	)
	if err != nil {
		return fmt.Errorf("failed to mark file as failed: %w", err)
	}

	return nil
}

func (r *FileRepo) MarkProcessed(ctx context.Context, filename, hash string) error {
	query := `
	INSERT INTO processed_files (
		filename, file_hash, status, error_message
	) VALUES (
	 	$1, $2, 'processed', NULL
	)
	ON CONFLICT (filename, file_hash) DO UPDATE SET
		status = 'processed',
		error_message = NULL,
		updated_at = NOW();
	`

	_, err := r.pool.Exec(ctx, query,
		filename, hash,
	)
	if err != nil {
		return fmt.Errorf("failed to mark file as processed: %w", err)
	}

	return nil
}

func (r *FileRepo) TryToCatchForProcessing(ctx context.Context, filename, hash string) (bool, error) {
	query := `
	UPDATE processed_files SET status='processing', updated_at=NOW()
	WHERE filename=$1 AND file_hash=$2 AND status IN ('pending', 'failed')
	RETURNING id;
	`

	var id int
	err := r.pool.QueryRow(ctx, query, filename, hash).Scan(&id)
	if err != nil {
		return false, err
	}

	return true, nil
}
