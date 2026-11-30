package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"comicatlas.local/backend/internal/modules/ingestion/application/ports"
	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type onlineRepository struct{ database *persistence.Database }

func NewOnline(database *persistence.Database) *onlineRepository {
	return &onlineRepository{database: database}
}

func (repository *onlineRepository) OnlineChapter(ctx context.Context, sourceID, workKey, chapterKey string) (string, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var chapterID string
	err = tx.QueryRowContext(ctx, "SELECT m.chapter_id FROM online_chapter_map m JOIN active_chapters ch ON ch.id=m.chapter_id WHERE m.source_id=? AND m.work_key=? AND m.chapter_key=?", sourceID, workKey, chapterKey).Scan(&chapterID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", librarydomain.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return chapterID, tx.Commit()
}

func (repository *onlineRepository) OnlineWorkComic(ctx context.Context, sourceID, workKey string) (string, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var comicID string
	err = tx.QueryRowContext(ctx, "SELECT comic_id FROM online_work_map WHERE source_id=? AND work_key=?", sourceID, workKey).Scan(&comicID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", librarydomain.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return comicID, tx.Commit()
}

func (repository *onlineRepository) ComicExists(ctx context.Context, comicID string) (bool, error) {
	var exists int
	err := repository.database.Reader.QueryRowContext(ctx, "SELECT COUNT(*) FROM active_comics WHERE id=?", comicID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// ImportedChapters 读取来源作品整部章节的本地映射；无映射时返回空映射。
func (repository *onlineRepository) ImportedChapters(ctx context.Context, sourceID, workKey string) (map[string]string, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT m.chapter_key,m.chapter_id FROM online_chapter_map m JOIN active_chapters ch ON ch.id=m.chapter_id WHERE m.source_id=? AND m.work_key=?", sourceID, workKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]string, 16)
	for rows.Next() {
		var chapterKey, chapterID string
		if err = rows.Scan(&chapterKey, &chapterID); err != nil {
			return nil, err
		}
		result[chapterKey] = chapterID
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	return result, tx.Commit()
}

// OnlineAdmission 在创建任务的事务内确认章节尚未入库、目标可写且未绑定其他作品。
func (repository *onlineRepository) OnlineAdmission(ref ingestiondomain.OnlineChapterRef, targetComicID string) jobsports.Admission {
	valid := ingestiondomain.ValidOnlineRef(ref)
	return func(string) persistence.WriteAction {
		return func(ctx context.Context, tx *sql.Tx) error {
			if !valid {
				return librarydomain.ErrValidation
			}
			var mapped int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM online_chapter_map m JOIN active_chapters ch ON ch.id=m.chapter_id WHERE m.source_id=? AND m.work_key=? AND m.chapter_key=?", ref.SourceID, ref.WorkKey, ref.ChapterKey).Scan(&mapped); err != nil {
				return err
			}
			if mapped > 0 {
				return librarydomain.ErrConflict
			}
			var bound string
			switch err := tx.QueryRowContext(ctx, "SELECT comic_id FROM online_work_map WHERE source_id=? AND work_key=?", ref.SourceID, ref.WorkKey).Scan(&bound); {
			case err == nil && targetComicID != "" && bound != targetComicID:
				return &ingestiondomain.OnlineWorkConflictError{ComicID: bound}
			case err == nil:
				return nil
			case !errors.Is(err, sql.ErrNoRows):
				return err
			}
			if targetComicID == "" {
				return nil
			}
			var exists int
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM active_comics WHERE id=?", targetComicID).Scan(&exists); err != nil {
				return err
			}
			if exists == 0 {
				return librarydomain.ErrNotFound
			}
			return nil
		}
	}
}

// Publish 在同一事务内仲裁来源作品绑定，再执行章节追加与映射写入。
func (repository *onlineRepository) Publish(action persistence.WriteAction, publish ports.OnlinePublish) persistence.WriteAction {
	return func(ctx context.Context, tx *sql.Tx) error {
		var bound string
		switch err := tx.QueryRowContext(ctx, "SELECT comic_id FROM online_work_map WHERE source_id=? AND work_key=?", publish.Work.SourceID, publish.Work.WorkKey).Scan(&bound); {
		case err == nil && bound != publish.Work.ComicID:
			return &ingestiondomain.OnlineWorkConflictError{ComicID: bound}
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		}
		if err := action(ctx, tx); err != nil {
			return err
		}
		var active int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM active_comics WHERE id=?", publish.Work.ComicID).Scan(&active); err != nil {
			return err
		}
		if active == 0 {
			return ingestiondomain.ErrBoundComicTrashed
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO online_work_map(source_id,work_key,comic_id,created_at) VALUES(?,?,?,?) ON CONFLICT(source_id,work_key) DO NOTHING", publish.Work.SourceID, publish.Work.WorkKey, publish.Work.ComicID, publish.Work.CreatedAt); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO online_chapter_map(source_id,work_key,chapter_key,comic_id,chapter_id,created_at)
 VALUES(?,?,?,?,?,?)
 ON CONFLICT(source_id,work_key,chapter_key) DO UPDATE SET
  comic_id=excluded.comic_id,chapter_id=excluded.chapter_id,created_at=excluded.created_at`,
			publish.Chapter.SourceID, publish.Chapter.WorkKey, publish.Chapter.ChapterKey, publish.Chapter.ComicID, publish.Chapter.ChapterID, publish.Chapter.CreatedAt)
		return err
	}
}

func (repository *onlineRepository) Noop() persistence.WriteAction {
	return func(context.Context, *sql.Tx) error { return nil }
}

var _ ports.OnlineDownloadRepository = (*onlineRepository)(nil)
