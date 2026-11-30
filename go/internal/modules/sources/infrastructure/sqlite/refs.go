package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type refRepository struct{ database *persistence.Database }

// NewRefs 创建扩展稳定引用存储。
func NewRefs(database *persistence.Database) ports.MihonRefStore {
	return &refRepository{database: database}
}

// EnsureWork 保证稳定键唯一映射到原始定位；已存在时回读校验，不一致明确报错。
func (repository *refRepository) EnsureWork(ctx context.Context, sourceID, workKey, raw string) error {
	if sourceID == "" || workKey == "" || raw == "" {
		return domain.ErrMihonRefConflict
	}
	return repository.write(ctx, func(tx *sql.Tx) error {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, `INSERT INTO mihon_work_refs(source_id,work_key,raw_key,created_at) VALUES(?,?,?,?)
ON CONFLICT(source_id,work_key) DO NOTHING`, sourceID, workKey, raw, now); err != nil {
			return err
		}
		var stored string
		if err := tx.QueryRowContext(ctx, "SELECT raw_key FROM mihon_work_refs WHERE source_id=? AND work_key=?", sourceID, workKey).Scan(&stored); err != nil {
			return err
		}
		if stored != raw {
			return fmt.Errorf("%w: 作品键 %s 已绑定其他定位", domain.ErrMihonRefConflict, workKey)
		}
		return nil
	})
}

// EnsureChapter 保证章节稳定键唯一映射到原始定位。
func (repository *refRepository) EnsureChapter(ctx context.Context, sourceID, workKey, chapterKey, raw string) error {
	if sourceID == "" || workKey == "" || chapterKey == "" || raw == "" {
		return domain.ErrMihonRefConflict
	}
	return repository.write(ctx, func(tx *sql.Tx) error {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, `INSERT INTO mihon_chapter_refs(source_id,work_key,chapter_key,raw_key,created_at) VALUES(?,?,?,?,?)
ON CONFLICT(source_id,work_key,chapter_key) DO NOTHING`, sourceID, workKey, chapterKey, raw, now); err != nil {
			return err
		}
		var stored string
		if err := tx.QueryRowContext(ctx, "SELECT raw_key FROM mihon_chapter_refs WHERE source_id=? AND work_key=? AND chapter_key=?", sourceID, workKey, chapterKey).Scan(&stored); err != nil {
			return err
		}
		if stored != raw {
			return fmt.Errorf("%w: 章节键 %s 已绑定其他定位", domain.ErrMihonRefConflict, chapterKey)
		}
		return nil
	})
}

func (repository *refRepository) WorkRaw(ctx context.Context, sourceID, workKey string) (string, error) {
	var raw string
	err := repository.database.Reader.QueryRowContext(ctx, "SELECT raw_key FROM mihon_work_refs WHERE source_id=? AND work_key=?", sourceID, workKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrMihonRefNotFound
	}
	return raw, err
}

func (repository *refRepository) ChapterRaw(ctx context.Context, sourceID, workKey, chapterKey string) (string, error) {
	var raw string
	err := repository.database.Reader.QueryRowContext(ctx, "SELECT raw_key FROM mihon_chapter_refs WHERE source_id=? AND work_key=? AND chapter_key=?", sourceID, workKey, chapterKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrMihonRefNotFound
	}
	return raw, err
}

func (repository *refRepository) write(ctx context.Context, action func(*sql.Tx) error) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = action(tx); err != nil {
		return err
	}
	return tx.Commit()
}
