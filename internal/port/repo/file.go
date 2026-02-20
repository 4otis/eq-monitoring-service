package repo

import "context"

type FileRepo interface {
	Create(ctx context.Context, filename, hash string) error
	ReadStatus(ctx context.Context, filename, hash string) (string, error)
	MarkPending(ctx context.Context, filename, hash string) error
	MarkFailed(ctx context.Context, filename, hash, errorMsg string) error
	// MarkProcessing(ctx context.Context, filename, hash string) error
	MarkProcessed(ctx context.Context, filename, hash string) error
	TryToCatchForProcessing(ctx context.Context, filename, hash string) (bool, error)
}
