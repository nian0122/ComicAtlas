package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	animeports "comicatlas.local/backend/internal/modules/anime/application/ports"
	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
)

var _ animeports.SourceSettingsStore = (*sqliteRepository)(nil)
var _ animeports.ParityStore = (*sqliteRepository)(nil)

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (store *sqliteRepository) ListSourceSettings(ctx context.Context) (map[string]animedomain.SourceSettings, error) {
	rows, err := store.database.Reader.QueryContext(ctx, "SELECT source_id,enabled,hidden,group_name,sort_order,updated_at FROM anime_source_settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	settings := make(map[string]animedomain.SourceSettings)
	for rows.Next() {
		var sourceID string
		var enabled, hidden int
		var value animedomain.SourceSettings
		if err = rows.Scan(&sourceID, &enabled, &hidden, &value.Group, &value.SortOrder, &value.UpdatedAt); err != nil {
			return nil, err
		}
		value.Enabled = enabled == 1
		value.Hidden = hidden == 1
		value.SourceID = sourceID
		settings[sourceID] = value
	}
	return settings, rows.Err()
}

func (store *sqliteRepository) GetSourceSettings(ctx context.Context, sourceID string) (animedomain.SourceSettings, bool, error) {
	var value animedomain.SourceSettings
	var enabled, hidden int
	err := store.database.Reader.QueryRowContext(ctx,
		"SELECT enabled,hidden,group_name,sort_order,updated_at FROM anime_source_settings WHERE source_id=?", sourceID).
		Scan(&enabled, &hidden, &value.Group, &value.SortOrder, &value.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return animedomain.DefaultSourceSettings(), false, nil
	}
	if err != nil {
		return animedomain.SourceSettings{}, false, err
	}
	value.Enabled = enabled == 1
	value.Hidden = hidden == 1
	value.SourceID = sourceID
	return value, true, nil
}

func (store *sqliteRepository) SaveSourceSettings(ctx context.Context, settings animedomain.SourceSettings) error {
	_, err := store.database.Writer.ExecContext(ctx, `INSERT INTO anime_source_settings(source_id,enabled,hidden,group_name,sort_order,updated_at)
		VALUES(?,?,?,?,?,?)
		ON CONFLICT(source_id) DO UPDATE SET enabled=excluded.enabled,hidden=excluded.hidden,
		group_name=excluded.group_name,sort_order=excluded.sort_order,updated_at=excluded.updated_at`,
		settings.SourceID, boolInt(settings.Enabled), boolInt(settings.Hidden), settings.Group, settings.SortOrder, settings.UpdatedAt)
	return err
}

func (store *sqliteRepository) SetSourceGroups(ctx context.Context, sourceIDs []string, group, updatedAt string) error {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(sourceIDs)), ",")
	arguments := make([]any, 0, len(sourceIDs))
	for _, id := range sourceIDs {
		arguments = append(arguments, id)
	}
	var known int
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM anime_plugin_sources WHERE id IN ("+placeholders+")", arguments...).Scan(&known); err != nil {
		return err
	}
	if known != len(sourceIDs) {
		return animedomain.NewError(animedomain.ErrPluginNotFound, "动漫来源不存在", errors.New("批量分组包含未知来源"))
	}
	for _, id := range sourceIDs {
		if _, err = tx.ExecContext(ctx, `INSERT INTO anime_source_settings(source_id,enabled,hidden,group_name,sort_order,updated_at)
			VALUES(?,1,0,?,0,?)
			ON CONFLICT(source_id) DO UPDATE SET group_name=excluded.group_name,updated_at=excluded.updated_at`,
			id, group, updatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func (store *sqliteRepository) UpsertWork(ctx context.Context, work animedomain.Work) error {
	_, err := store.database.Writer.ExecContext(ctx, `INSERT INTO anime_works(source_id,work_key,work_url,title,poster_url,type,updated_at)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(source_id,work_key) DO UPDATE SET work_url=excluded.work_url,title=excluded.title,
		poster_url=excluded.poster_url,type=excluded.type,updated_at=excluded.updated_at`,
		work.SourceID, work.WorkKey, work.WorkURL, work.Title, nullableText(work.PosterURL), nullableText(work.Type), work.UpdatedAt)
	return err
}

func (store *sqliteRepository) GetWork(ctx context.Context, sourceID, workKey string) (animedomain.Work, error) {
	var work animedomain.Work
	var posterURL, workType sql.NullString
	err := store.database.Reader.QueryRowContext(ctx,
		"SELECT source_id,work_key,work_url,title,poster_url,type,updated_at FROM anime_works WHERE source_id=? AND work_key=?",
		sourceID, workKey).Scan(&work.SourceID, &work.WorkKey, &work.WorkURL, &work.Title, &posterURL, &workType, &work.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return animedomain.Work{}, animedomain.NewError(animedomain.ErrWorkNotFound, "", nil)
	}
	if err != nil {
		return animedomain.Work{}, err
	}
	work.PosterURL = posterURL.String
	work.Type = workType.String
	return work, nil
}

const favoriteViewColumns = `f.source_id,f.work_key,w.work_url,w.title,COALESCE(w.poster_url,''),COALESCE(w.type,''),f.source_name,
 COALESCE((SELECT COUNT(*) FROM anime_favorite_episodes e WHERE e.source_id=f.source_id AND e.work_key=f.work_key AND e.is_new=1),0),
 COALESCE(t.last_checked_at,''),COALESCE(t.last_error,''),COALESCE(t.latest_episode_key,''),COALESCE(t.latest_episode_title,''),f.created_at`

const favoriteViewFrom = ` FROM anime_favorites f JOIN anime_works w ON w.source_id=f.source_id AND w.work_key=f.work_key
 LEFT JOIN anime_favorite_tracks t ON t.source_id=f.source_id AND t.work_key=f.work_key`

func scanFavoriteView(scanner interface{ Scan(...any) error }) (animedomain.FavoriteView, error) {
	var view animedomain.FavoriteView
	var latestKey, latestTitle string
	if err := scanner.Scan(&view.SourceID, &view.WorkKey, &view.URL, &view.Title, &view.PosterURL, &view.Type, &view.SourceName,
		&view.NewEpisodes, &view.LastCheckedAt, &view.LastError, &latestKey, &latestTitle, &view.CreatedAt); err != nil {
		return animedomain.FavoriteView{}, err
	}
	if latestKey != "" {
		view.LatestEpisode = &animedomain.FavoriteLatestEpisode{Key: latestKey, Title: latestTitle}
	}
	return view, nil
}

func (store *sqliteRepository) GetFavoriteView(ctx context.Context, sourceID, workKey string) (animedomain.FavoriteView, error) {
	view, err := scanFavoriteView(store.database.Reader.QueryRowContext(ctx,
		"SELECT "+favoriteViewColumns+favoriteViewFrom+" WHERE f.source_id=? AND f.work_key=?", sourceID, workKey))
	if errors.Is(err, sql.ErrNoRows) {
		return animedomain.FavoriteView{}, animedomain.NewError(animedomain.ErrFavoriteNotFound, "", nil)
	}
	return view, err
}

func (store *sqliteRepository) ListFavorites(ctx context.Context) ([]animedomain.FavoriteView, error) {
	rows, err := store.database.Reader.QueryContext(ctx,
		"SELECT "+favoriteViewColumns+favoriteViewFrom+" ORDER BY f.created_at DESC,f.source_id,f.work_key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]animedomain.FavoriteView, 0)
	for rows.Next() {
		view, scanErr := scanFavoriteView(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, view)
	}
	return items, rows.Err()
}

func (store *sqliteRepository) AddFavorite(ctx context.Context, favorite animedomain.Favorite, track animedomain.FavoriteTrack, episodes []animedomain.FavoriteEpisode) (bool, error) {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO anime_favorites(source_id,work_key,source_name,created_at,updated_at)
		VALUES(?,?,?,?,?) ON CONFLICT(source_id,work_key) DO NOTHING`,
		favorite.SourceID, favorite.WorkKey, favorite.SourceName, favorite.CreatedAt, favorite.UpdatedAt)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if affected == 0 {
		return false, tx.Commit()
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO anime_favorite_tracks(source_id,work_key,baseline_done,last_checked_at,last_error,
		latest_episode_key,latest_episode_title,updated_at) VALUES(?,?,?,?,?,?,?,?)`,
		track.SourceID, track.WorkKey, boolInt(track.BaselineDone), nullableText(track.LastCheckedAt), nullableText(track.LastError),
		nullableText(track.LatestEpisodeKey), nullableText(track.LatestEpisodeTitle), track.UpdatedAt); err != nil {
		return false, err
	}
	for _, episode := range episodes {
		if _, err = tx.ExecContext(ctx, `INSERT INTO anime_favorite_episodes(source_id,work_key,episode_key,title,season,episode,ordinal,baseline,is_new,first_seen_at)
			VALUES(?,?,?,?,?,?,?,?,?,?)`,
			episode.SourceID, episode.WorkKey, episode.EpisodeKey, episode.Title, nullableInt(episode.Season), nullableInt(episode.Episode),
			episode.Ordinal, boolInt(episode.Baseline), boolInt(episode.IsNew), episode.FirstSeenAt); err != nil {
			return false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (store *sqliteRepository) RemoveFavorite(ctx context.Context, sourceID, workKey string) error {
	_, err := store.database.Writer.ExecContext(ctx, "DELETE FROM anime_favorites WHERE source_id=? AND work_key=?", sourceID, workKey)
	return err
}

func (store *sqliteRepository) MarkFavoriteSeen(ctx context.Context, sourceID, workKey string) error {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists int
	err = tx.QueryRowContext(ctx, "SELECT 1 FROM anime_favorites WHERE source_id=? AND work_key=?", sourceID, workKey).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return animedomain.NewError(animedomain.ErrFavoriteNotFound, "", nil)
	}
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE anime_favorite_episodes SET is_new=0 WHERE source_id=? AND work_key=?", sourceID, workKey); err != nil {
		return err
	}
	return tx.Commit()
}

func (store *sqliteRepository) ListFavoriteChecks(ctx context.Context) ([]animedomain.FavoriteCheck, error) {
	rows, err := store.database.Reader.QueryContext(ctx, `SELECT f.source_id,f.work_key,f.source_name,f.created_at,f.updated_at,
		w.work_url,w.title,COALESCE(w.poster_url,''),COALESCE(w.type,''),w.updated_at,
		COALESCE(t.baseline_done,0),COALESCE(t.last_checked_at,''),COALESCE(t.last_error,''),
		COALESCE(t.latest_episode_key,''),COALESCE(t.latest_episode_title,''),COALESCE(t.updated_at,'')
		FROM anime_favorites f JOIN anime_works w ON w.source_id=f.source_id AND w.work_key=f.work_key
		LEFT JOIN anime_favorite_tracks t ON t.source_id=f.source_id AND t.work_key=f.work_key
		ORDER BY CASE WHEN t.last_checked_at IS NULL OR t.last_checked_at='' THEN 0 ELSE 1 END,t.last_checked_at,f.created_at,f.source_id,f.work_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	checks := make([]animedomain.FavoriteCheck, 0)
	for rows.Next() {
		var check animedomain.FavoriteCheck
		var baselineDone int
		if err = rows.Scan(&check.Favorite.SourceID, &check.Favorite.WorkKey, &check.Favorite.SourceName, &check.Favorite.CreatedAt, &check.Favorite.UpdatedAt,
			&check.Work.WorkURL, &check.Work.Title, &check.Work.PosterURL, &check.Work.Type, &check.Work.UpdatedAt,
			&baselineDone, &check.Track.LastCheckedAt, &check.Track.LastError, &check.Track.LatestEpisodeKey, &check.Track.LatestEpisodeTitle, &check.Track.UpdatedAt); err != nil {
			return nil, err
		}
		check.Work.SourceID = check.Favorite.SourceID
		check.Work.WorkKey = check.Favorite.WorkKey
		check.Track.SourceID = check.Favorite.SourceID
		check.Track.WorkKey = check.Favorite.WorkKey
		check.Track.BaselineDone = baselineDone == 1
		checks = append(checks, check)
	}
	return checks, rows.Err()
}

func (store *sqliteRepository) ApplyFavoriteCheck(ctx context.Context, sourceID, workKey, checkedAt, latestKey, latestTitle string, episodes []animedomain.FavoriteEpisode) error {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var baselineDone int
	err = tx.QueryRowContext(ctx, `SELECT baseline_done FROM anime_favorite_tracks
		WHERE source_id=? AND work_key=? AND EXISTS(SELECT 1 FROM anime_favorites f WHERE f.source_id=? AND f.work_key=?)`,
		sourceID, workKey, sourceID, workKey).Scan(&baselineDone)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, episode := range episodes {
		if baselineDone == 0 {
			_, err = tx.ExecContext(ctx, `INSERT INTO anime_favorite_episodes(source_id,work_key,episode_key,title,season,episode,ordinal,baseline,is_new,first_seen_at)
				VALUES(?,?,?,?,?,?,?,1,0,?)
				ON CONFLICT(source_id,work_key,episode_key) DO UPDATE SET title=excluded.title,season=excluded.season,
				episode=excluded.episode,ordinal=excluded.ordinal,baseline=1,is_new=0`,
				sourceID, workKey, episode.EpisodeKey, episode.Title, nullableInt(episode.Season), nullableInt(episode.Episode),
				episode.Ordinal, checkedAt)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO anime_favorite_episodes(source_id,work_key,episode_key,title,season,episode,ordinal,baseline,is_new,first_seen_at)
				VALUES(?,?,?,?,?,?,?,0,1,?)
				ON CONFLICT(source_id,work_key,episode_key) DO UPDATE SET title=excluded.title,season=excluded.season,
				episode=excluded.episode,ordinal=excluded.ordinal`,
				sourceID, workKey, episode.EpisodeKey, episode.Title, nullableInt(episode.Season), nullableInt(episode.Episode),
				episode.Ordinal, checkedAt)
		}
		if err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE anime_favorite_tracks SET baseline_done=1,last_checked_at=?,last_error=NULL,
		latest_episode_key=?,latest_episode_title=?,updated_at=? WHERE source_id=? AND work_key=?`,
		checkedAt, nullableText(latestKey), nullableText(latestTitle), checkedAt, sourceID, workKey); err != nil {
		return err
	}
	return tx.Commit()
}

func (store *sqliteRepository) RecordFavoriteCheckFailure(ctx context.Context, sourceID, workKey, message, checkedAt string) error {
	_, err := store.database.Writer.ExecContext(ctx, `UPDATE anime_favorite_tracks SET last_checked_at=?,last_error=?,updated_at=?
		WHERE source_id=? AND work_key=? AND EXISTS(SELECT 1 FROM anime_favorites f WHERE f.source_id=? AND f.work_key=?)`,
		checkedAt, message, checkedAt, sourceID, workKey, sourceID, workKey)
	return err
}

func (store *sqliteRepository) ListUpdates(ctx context.Context, page, pageSize int) (animedomain.UpdatesPage, error) {
	result := animedomain.UpdatesPage{Items: []animedomain.UpdateItem{}, Page: page, PageSize: pageSize}
	if err := store.database.Reader.QueryRowContext(ctx, "SELECT COUNT(*) FROM anime_favorite_episodes WHERE is_new=1").Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := store.database.Reader.QueryContext(ctx, `SELECT e.source_id,e.work_key,w.work_url,w.title,COALESCE(w.poster_url,''),COALESCE(w.type,''),f.source_name,
		e.episode_key,e.title,e.season,e.episode,e.ordinal,e.first_seen_at
		FROM anime_favorite_episodes e JOIN anime_favorites f ON f.source_id=e.source_id AND f.work_key=e.work_key
		JOIN anime_works w ON w.source_id=e.source_id AND w.work_key=e.work_key
		WHERE e.is_new=1 ORDER BY e.first_seen_at DESC,e.source_id,e.work_key,e.episode_key LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var item animedomain.UpdateItem
		var season, episode sql.NullInt64
		if err = rows.Scan(&item.SourceID, &item.WorkKey, &item.URL, &item.Title, &item.PosterURL, &item.Type, &item.SourceName,
			&item.EpisodeKey, &item.EpisodeTitle, &season, &episode, &item.Ordinal, &item.FirstSeenAt); err != nil {
			return result, err
		}
		if season.Valid {
			value := int(season.Int64)
			item.Season = &value
		}
		if episode.Valid {
			value := int(episode.Int64)
			item.Episode = &value
		}
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}

func (store *sqliteRepository) ListProgress(ctx context.Context, sourceID, workKey string) ([]animedomain.ProgressItem, error) {
	rows, err := store.database.Reader.QueryContext(ctx, `SELECT episode_key,episode_title,episode_ordinal,position_ms,duration_ms,completed,updated_at
		FROM anime_watch_progress WHERE source_id=? AND work_key=? ORDER BY episode_ordinal,episode_key`, sourceID, workKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]animedomain.ProgressItem, 0)
	for rows.Next() {
		var item animedomain.ProgressItem
		var completed int
		if err = rows.Scan(&item.EpisodeKey, &item.EpisodeTitle, &item.EpisodeOrdinal, &item.PositionMs, &item.DurationMs, &completed, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.SourceID = sourceID
		item.WorkKey = workKey
		item.Completed = completed == 1
		items = append(items, item)
	}
	return items, rows.Err()
}

func (store *sqliteRepository) SaveProgress(ctx context.Context, item animedomain.ProgressItem) error {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO anime_watch_progress(source_id,work_key,episode_key,episode_title,episode_ordinal,position_ms,duration_ms,completed,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(source_id,work_key,episode_key) DO UPDATE SET episode_title=excluded.episode_title,episode_ordinal=excluded.episode_ordinal,
		position_ms=excluded.position_ms,duration_ms=excluded.duration_ms,completed=excluded.completed,updated_at=excluded.updated_at`,
		item.SourceID, item.WorkKey, item.EpisodeKey, item.EpisodeTitle, item.EpisodeOrdinal, item.PositionMs, item.DurationMs, boolInt(item.Completed), item.UpdatedAt); err != nil {
		return err
	}
	if item.Completed {
		if _, err = tx.ExecContext(ctx, "UPDATE anime_favorite_episodes SET is_new=0 WHERE source_id=? AND work_key=? AND episode_key=?",
			item.SourceID, item.WorkKey, item.EpisodeKey); err != nil {
			return err
		}
	}
	return tx.Commit()
}
