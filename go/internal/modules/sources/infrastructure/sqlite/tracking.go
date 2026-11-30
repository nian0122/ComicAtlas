package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type trackingRepository struct{ database *persistence.Database }

func NewTracking(database *persistence.Database) *trackingRepository {
	return &trackingRepository{database: database}
}

var _ ports.TrackingStore = (*trackingRepository)(nil)

func (repository *trackingRepository) ListCheckTargets(ctx context.Context) ([]ports.CheckTarget, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT f.source_id,f.work_key,COALESCE(t.auto_download,0),COALESCE(t.baseline_done,0),COALESCE(t.last_checked_at,'')
 FROM online_favorites f LEFT JOIN online_favorite_tracks t ON t.source_id=f.source_id AND t.work_key=f.work_key
 ORDER BY COALESCE(t.last_checked_at,'') ASC,f.source_id,f.work_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]ports.CheckTarget, 0, 16)
	for rows.Next() {
		var item ports.CheckTarget
		var autoDownload, baselineDone int
		if err = rows.Scan(&item.SourceID, &item.WorkKey, &autoDownload, &baselineDone, &item.LastCheckedAt); err != nil {
			return nil, err
		}
		item.AutoDownload = autoDownload == 1
		item.BaselineDone = baselineDone == 1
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

func (repository *trackingRepository) listKeys(ctx context.Context, query, sourceID, workKey string) (map[string]bool, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, query, sourceID, workKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := map[string]bool{}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return nil, err
		}
		keys[key] = true
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	return keys, tx.Commit()
}

func (repository *trackingRepository) KnownChapterKeys(ctx context.Context, sourceID, workKey string) (map[string]bool, error) {
	return repository.listKeys(ctx, `SELECT chapter_key FROM online_favorite_chapters WHERE source_id=? AND work_key=?`, sourceID, workKey)
}

func (repository *trackingRepository) PendingChapterKeys(ctx context.Context, sourceID, workKey string) (map[string]bool, error) {
	return repository.listKeys(ctx, `SELECT c.chapter_key FROM online_favorite_chapters c
 WHERE c.source_id=? AND c.work_key=? AND c.auto_pending=1
 AND NOT EXISTS (SELECT 1 FROM online_chapter_map m JOIN active_chapters ch ON ch.id=m.chapter_id
  WHERE m.source_id=c.source_id AND m.work_key=c.work_key AND m.chapter_key=c.chapter_key)`, sourceID, workKey)
}

func (repository *trackingRepository) Binding(ctx context.Context, sourceID, workKey string) (domain.Binding, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return domain.BindingNone, err
	}
	defer tx.Rollback()
	var comicID, state string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(w.comic_id,''),COALESCE(c.lifecycle_state,'')
 FROM online_favorites f LEFT JOIN online_work_map w ON w.source_id=f.source_id AND w.work_key=f.work_key
 LEFT JOIN comics c ON c.id=w.comic_id WHERE f.source_id=? AND f.work_key=?`, sourceID, workKey).Scan(&comicID, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.BindingNone, tx.Commit()
	}
	if err != nil {
		return domain.BindingNone, err
	}
	binding := domain.BindingNone
	if comicID != "" {
		if state == "active" {
			binding = domain.BindingActive
		} else {
			binding = domain.BindingTrashed
		}
	}
	return binding, tx.Commit()
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func readTrack(ctx context.Context, tx *sql.Tx, sourceID, workKey string) (domain.FavoriteTrack, error) {
	var track domain.FavoriteTrack
	var autoDownload, baselineDone int
	err := tx.QueryRowContext(ctx, `SELECT source_id,work_key,auto_download,baseline_done,last_checked_at,last_error,latest_chapter_key,latest_chapter_title,updated_at
 FROM online_favorite_tracks WHERE source_id=? AND work_key=?`, sourceID, workKey).Scan(&track.SourceID, &track.WorkKey, &autoDownload, &baselineDone, &track.LastCheckedAt, &track.LastError, &track.LatestChapterKey, &track.LatestChapterTitle, &track.UpdatedAt)
	track.AutoDownload = autoDownload == 1
	track.BaselineDone = baselineDone == 1
	return track, err
}

func (repository *trackingRepository) SaveAutoDownload(ctx context.Context, sourceID, workKey string, value bool, now string) (domain.FavoriteTrack, error) {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return domain.FavoriteTrack{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO online_favorite_tracks(source_id,work_key,auto_download,baseline_done,last_checked_at,last_error,latest_chapter_key,latest_chapter_title,updated_at)
 VALUES(?,?,?,0,'','','','',?)
 ON CONFLICT(source_id,work_key) DO UPDATE SET auto_download=excluded.auto_download,updated_at=excluded.updated_at`, sourceID, workKey, boolInt(value), now); err != nil {
		return domain.FavoriteTrack{}, err
	}
	track, err := readTrack(ctx, tx, sourceID, workKey)
	if err != nil {
		return domain.FavoriteTrack{}, err
	}
	return track, tx.Commit()
}

func (repository *trackingRepository) upsertTrack(ctx context.Context, tx *sql.Tx, sourceID, workKey string, baselineDone bool, latestKey, latestTitle, checkedAt, lastError string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO online_favorite_tracks(source_id,work_key,auto_download,baseline_done,last_checked_at,last_error,latest_chapter_key,latest_chapter_title,updated_at)
 VALUES(?,?,0,?,?,?,?,?,?)
 ON CONFLICT(source_id,work_key) DO UPDATE SET baseline_done=excluded.baseline_done,last_checked_at=excluded.last_checked_at,last_error=excluded.last_error,latest_chapter_key=excluded.latest_chapter_key,latest_chapter_title=excluded.latest_chapter_title,updated_at=excluded.updated_at`,
		sourceID, workKey, boolInt(baselineDone), checkedAt, lastError, latestKey, latestTitle, checkedAt)
	return err
}

func (repository *trackingRepository) RecordBaseline(ctx context.Context, sourceID, workKey string, chapters []ports.ChapterRecord, latestKey, latestTitle, checkedAt string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE online_favorite_chapters SET auto_pending=0 WHERE source_id=? AND work_key=?`, sourceID, workKey); err != nil {
		return err
	}
	for _, chapter := range chapters {
		if _, err = tx.ExecContext(ctx, `INSERT INTO online_favorite_chapters(source_id,work_key,chapter_key,title,baseline,is_new,auto_pending,first_seen_at)
 VALUES(?,?,?,?,1,0,0,?)
 ON CONFLICT(source_id,work_key,chapter_key) DO NOTHING`, sourceID, workKey, chapter.ChapterKey, chapter.Title, checkedAt); err != nil {
			return err
		}
	}
	if err = repository.upsertTrack(ctx, tx, sourceID, workKey, true, latestKey, latestTitle, checkedAt, ""); err != nil {
		return err
	}
	return tx.Commit()
}

func (repository *trackingRepository) RecordCheck(ctx context.Context, sourceID, workKey string, chapters []ports.ChapterRecord, pending map[string]bool, latestKey, latestTitle, checkedAt string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE online_favorite_chapters SET auto_pending=0 WHERE source_id=? AND work_key=?`, sourceID, workKey); err != nil {
		return err
	}
	for _, chapter := range chapters {
		if _, err = tx.ExecContext(ctx, `INSERT INTO online_favorite_chapters(source_id,work_key,chapter_key,title,baseline,is_new,auto_pending,first_seen_at)
 VALUES(?,?,?,?,0,?,?,?)
 ON CONFLICT(source_id,work_key,chapter_key) DO UPDATE SET title=excluded.title,auto_pending=excluded.auto_pending`,
			sourceID, workKey, chapter.ChapterKey, chapter.Title, boolInt(chapter.IsNew), boolInt(pending[chapter.ChapterKey]), checkedAt); err != nil {
			return err
		}
	}
	if err = repository.upsertTrack(ctx, tx, sourceID, workKey, true, latestKey, latestTitle, checkedAt, ""); err != nil {
		return err
	}
	return tx.Commit()
}

func (repository *trackingRepository) RecordFailure(ctx context.Context, sourceID, workKey, message, checkedAt string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO online_favorite_tracks(source_id,work_key,auto_download,baseline_done,last_checked_at,last_error,latest_chapter_key,latest_chapter_title,updated_at)
 VALUES(?,?,0,0,?,?,'','',?)
 ON CONFLICT(source_id,work_key) DO UPDATE SET last_checked_at=excluded.last_checked_at,last_error=excluded.last_error,updated_at=excluded.updated_at`,
		sourceID, workKey, checkedAt, message, checkedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (repository *trackingRepository) RecordSubmissionError(ctx context.Context, sourceID, workKey, message string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE online_favorite_tracks SET last_error=?,updated_at=? WHERE source_id=? AND work_key=?`,
		message, time.Now().UTC().Format(time.RFC3339), sourceID, workKey); err != nil {
		return err
	}
	return tx.Commit()
}

func (repository *trackingRepository) Seen(ctx context.Context, sourceID, workKey string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE online_favorite_chapters SET is_new=0 WHERE source_id=? AND work_key=?`, sourceID, workKey); err != nil {
		return err
	}
	return tx.Commit()
}

// ListNewChapters 读取全部收藏中尚未确认看过的新章节，按首次发现时间倒序。
// 已读状态来自在线章节标记；更新动态不因下载完成自动消失。
func (repository *trackingRepository) ListNewChapters(ctx context.Context, page, pageSize int) ([]domain.FavoriteUpdate, int, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	var total int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM online_favorite_chapters WHERE is_new=1`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT c.source_id,c.work_key,f.title,f.author,f.cover,
 c.chapter_key,c.title,c.first_seen_at,
 CASE WHEN COALESCE(s.read_at,'')<>'' THEN 1 ELSE 0 END
 FROM online_favorite_chapters c
 JOIN online_favorites f ON f.source_id=c.source_id AND f.work_key=c.work_key
 LEFT JOIN online_chapter_states s ON s.source_id=c.source_id AND s.work_key=c.work_key AND s.chapter_key=c.chapter_key
 WHERE c.is_new=1
 ORDER BY c.first_seen_at DESC,c.source_id,c.work_key,c.chapter_key
 LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.FavoriteUpdate, 0, pageSize)
	for rows.Next() {
		var item domain.FavoriteUpdate
		var read int
		if err = rows.Scan(&item.SourceID, &item.WorkKey, &item.WorkTitle, &item.Author, &item.Cover,
			&item.ChapterKey, &item.ChapterTitle, &item.FirstSeenAt, &read); err != nil {
			return nil, 0, err
		}
		item.Read = read == 1
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	if err = rows.Close(); err != nil {
		return nil, 0, err
	}
	return items, total, tx.Commit()
}
