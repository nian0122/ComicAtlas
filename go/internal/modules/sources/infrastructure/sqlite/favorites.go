package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type favoriteRepository struct{ database *persistence.Database }

// NewFavorites 创建在线收藏存储。
func NewFavorites(database *persistence.Database) *favoriteRepository {
	return &favoriteRepository{database: database}
}

var _ ports.FavoriteStore = (*favoriteRepository)(nil)

// Upsert 写入来源作品快照；重复收藏刷新可编辑字段并保留首次收藏时间。
func (repository *favoriteRepository) Upsert(ctx context.Context, favorite domain.OnlineFavorite) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO online_favorites(source_id,work_key,title,author,cover,created_at) VALUES(?,?,?,?,?,?)
ON CONFLICT(source_id,work_key) DO UPDATE SET title=excluded.title,author=excluded.author,cover=excluded.cover`,
		favorite.SourceID, favorite.WorkKey, favorite.Title, favorite.Author, favorite.Cover, favorite.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

const favoriteStateColumns = `f.source_id,f.work_key,f.title,f.author,f.cover,f.created_at,
 COALESCE(w.comic_id,''),COALESCE(c.lifecycle_state,''),
 COALESCE(t.auto_download,0),COALESCE(t.baseline_done,0),COALESCE(t.last_checked_at,''),COALESCE(t.last_error,''),
 COALESCE(t.latest_chapter_key,''),COALESCE(t.latest_chapter_title,''),
 (SELECT COUNT(*) FROM online_chapter_map m JOIN active_chapters ch ON ch.id=m.chapter_id
   WHERE m.source_id=f.source_id AND m.work_key=f.work_key),
 (SELECT COUNT(*) FROM online_favorite_chapters c2
   WHERE c2.source_id=f.source_id AND c2.work_key=f.work_key AND c2.is_new=1)`

const favoriteStateFrom = ` FROM online_favorites f
 LEFT JOIN online_work_map w ON w.source_id=f.source_id AND w.work_key=f.work_key
 LEFT JOIN comics c ON c.id=w.comic_id
 LEFT JOIN online_favorite_tracks t ON t.source_id=f.source_id AND t.work_key=f.work_key`

func scanFavoriteState(scanner interface{ Scan(...any) error }) (domain.FavoriteState, error) {
	var state domain.FavoriteState
	var comicID, comicState string
	var autoDownload, baselineDone, downloaded, newChapters int
	err := scanner.Scan(&state.SourceID, &state.WorkKey, &state.Title, &state.Author, &state.Cover, &state.CreatedAt,
		&comicID, &comicState, &autoDownload, &baselineDone, &state.Track.LastCheckedAt, &state.Track.LastError,
		&state.Track.LatestChapterKey, &state.Track.LatestChapterTitle, &downloaded, &newChapters)
	if err != nil {
		return domain.FavoriteState{}, err
	}
	state.ComicID = comicID
	state.Track.SourceID = state.SourceID
	state.Track.WorkKey = state.WorkKey
	state.Track.AutoDownload = autoDownload == 1
	state.Track.BaselineDone = baselineDone == 1
	state.DownloadedChapters = downloaded
	state.NewChapters = newChapters
	state.Binding = domain.BindingNone
	if comicID != "" {
		if comicState == "active" {
			state.Binding = domain.BindingActive
		} else {
			state.Binding = domain.BindingTrashed
		}
	}
	return state, nil
}

// List 按首次收藏时间倒序返回全部收藏视图；同一时间按来源与作品键稳定排序。
func (repository *favoriteRepository) List(ctx context.Context) ([]domain.FavoriteState, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT "+favoriteStateColumns+favoriteStateFrom+" ORDER BY f.created_at DESC,f.source_id,f.work_key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.FavoriteState, 0, 16)
	for rows.Next() {
		item, scanErr := scanFavoriteState(rows)
		if scanErr != nil {
			return nil, scanErr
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

// State 读取单条收藏视图；收藏不存在时返回 ports.ErrFavoriteNotFound。
func (repository *favoriteRepository) State(ctx context.Context, sourceID, workKey string) (domain.FavoriteState, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return domain.FavoriteState{}, err
	}
	defer tx.Rollback()
	state, err := scanFavoriteState(tx.QueryRowContext(ctx, "SELECT "+favoriteStateColumns+favoriteStateFrom+" WHERE f.source_id=? AND f.work_key=?", sourceID, workKey))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.FavoriteState{}, ports.ErrFavoriteNotFound
	}
	if err != nil {
		return domain.FavoriteState{}, err
	}
	return state, tx.Commit()
}

// Delete 取消收藏；目标不存在时同样成功，重复取消幂等。
func (repository *favoriteRepository) Delete(ctx context.Context, sourceID, workKey string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "DELETE FROM online_favorites WHERE source_id=? AND work_key=?", sourceID, workKey); err != nil {
		return err
	}
	return tx.Commit()
}
