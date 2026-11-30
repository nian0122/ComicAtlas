package sqlite

import (
	"context"
	"database/sql"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type chapterStateRepository struct{ database *persistence.Database }

// NewChapterStates 创建在线章节状态存储。
func NewChapterStates(database *persistence.Database) *chapterStateRepository {
	return &chapterStateRepository{database: database}
}

var _ ports.ChapterStateStore = (*chapterStateRepository)(nil)

func (repository *chapterStateRepository) List(ctx context.Context, sourceID, workKey string) ([]domain.OnlineChapterState, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT source_id,work_key,chapter_key,read_at,bookmarked_at FROM online_chapter_states WHERE source_id=? AND work_key=? ORDER BY chapter_key", sourceID, workKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.OnlineChapterState, 0, 32)
	for rows.Next() {
		var item domain.OnlineChapterState
		if err = rows.Scan(&item.SourceID, &item.WorkKey, &item.ChapterKey, &item.ReadAt, &item.BookmarkedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	return items, tx.Commit()
}

func (repository *chapterStateRepository) SetRead(ctx context.Context, ref domain.ChapterRef, readAt string) (domain.OnlineChapterState, error) {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return domain.OnlineChapterState{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO online_chapter_states(source_id,work_key,chapter_key,read_at,bookmarked_at) VALUES(?,?,?,?,'')
ON CONFLICT(source_id,work_key,chapter_key) DO UPDATE SET read_at=excluded.read_at`,
		ref.SourceID, ref.WorkKey, ref.ChapterKey, readAt); err != nil {
		return domain.OnlineChapterState{}, err
	}
	state, err := readChapterState(ctx, tx, ref)
	if err != nil {
		return domain.OnlineChapterState{}, err
	}
	return state, tx.Commit()
}

func (repository *chapterStateRepository) SetBookmarked(ctx context.Context, ref domain.ChapterRef, bookmarkedAt string) (domain.OnlineChapterState, error) {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return domain.OnlineChapterState{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO online_chapter_states(source_id,work_key,chapter_key,read_at,bookmarked_at) VALUES(?,?,?,'',?)
ON CONFLICT(source_id,work_key,chapter_key) DO UPDATE SET bookmarked_at=excluded.bookmarked_at`,
		ref.SourceID, ref.WorkKey, ref.ChapterKey, bookmarkedAt); err != nil {
		return domain.OnlineChapterState{}, err
	}
	state, err := readChapterState(ctx, tx, ref)
	if err != nil {
		return domain.OnlineChapterState{}, err
	}
	return state, tx.Commit()
}

func (repository *chapterStateRepository) MarkRead(ctx context.Context, refs []domain.ChapterRef, readAt string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, ref := range refs {
		if _, err = tx.ExecContext(ctx, `INSERT INTO online_chapter_states(source_id,work_key,chapter_key,read_at,bookmarked_at) VALUES(?,?,?,?,'')
ON CONFLICT(source_id,work_key,chapter_key) DO UPDATE SET read_at=excluded.read_at`,
			ref.SourceID, ref.WorkKey, ref.ChapterKey, readAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func readChapterState(ctx context.Context, tx *sql.Tx, ref domain.ChapterRef) (domain.OnlineChapterState, error) {
	var state domain.OnlineChapterState
	err := tx.QueryRowContext(ctx, "SELECT source_id,work_key,chapter_key,read_at,bookmarked_at FROM online_chapter_states WHERE source_id=? AND work_key=? AND chapter_key=?", ref.SourceID, ref.WorkKey, ref.ChapterKey).
		Scan(&state.SourceID, &state.WorkKey, &state.ChapterKey, &state.ReadAt, &state.BookmarkedAt)
	return state, err
}
