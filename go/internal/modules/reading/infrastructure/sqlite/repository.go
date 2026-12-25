package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
	readingports "comicatlas.local/backend/internal/modules/reading/application/ports"
	readingdomain "comicatlas.local/backend/internal/modules/reading/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type sqliteRepository struct{ database *persistence.Database }

func New(database *persistence.Database) *sqliteRepository {
	return &sqliteRepository{database: database}
}

var _ readingports.Repository = (*sqliteRepository)(nil)

func targetTables(kind string) (target, reaction string, err error) {
	switch kind {
	case "comic":
		return "active_comics", "comic_reactions", nil
	case "chapter":
		return "active_chapters", "chapter_reactions", nil
	case "media":
		return "active_media", "media_reactions", nil
	default:
		return "", "", librarydomain.ErrValidation
	}
}

func reaction(ctx context.Context, tx *sql.Tx, kind, id string) (readingdomain.Reaction, error) {
	result := readingdomain.Reaction{TargetType: kind, TargetID: id, Value: "none"}
	target, _, err := targetTables(kind)
	if err != nil {
		return result, err
	}
	var found string
	if err = tx.QueryRowContext(ctx, "SELECT id FROM "+target+" WHERE id=?", id).Scan(&found); errors.Is(err, sql.ErrNoRows) {
		return result, librarydomain.ErrNotFound
	} else if err != nil {
		return result, err
	}
	return storedReaction(ctx, tx, kind, id)
}

func storedReaction(ctx context.Context, tx *sql.Tx, kind, id string) (readingdomain.Reaction, error) {
	result := readingdomain.Reaction{TargetType: kind, TargetID: id, Value: "none"}
	_, table, err := targetTables(kind)
	if err != nil {
		return result, err
	}
	err = tx.QueryRowContext(ctx, "SELECT reaction,updated_at FROM "+table+" WHERE target_id=?", id).Scan(&result.Value, &result.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return result, err
}

func writeReaction(ctx context.Context, tx *sql.Tx, change readingdomain.ReactionChange, now string) error {
	_, table, err := targetTables(change.TargetType)
	if err != nil {
		return err
	}
	if change.Value == "none" {
		_, err = tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE target_id=?", change.TargetID)
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO "+table+" VALUES(?,?,?) ON CONFLICT(target_id) DO UPDATE SET reaction=excluded.reaction,updated_at=excluded.updated_at WHERE reaction<>excluded.reaction", change.TargetID, change.Value, now)
	}
	return err
}

func (service *sqliteRepository) Reaction(ctx context.Context, kind, id string) (readingdomain.Reaction, error) {
	tx, err := service.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return readingdomain.Reaction{}, err
	}
	defer tx.Rollback()
	result, err := reaction(ctx, tx, kind, id)
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func (service *sqliteRepository) SetReactions(ctx context.Context, changes []readingdomain.ReactionChange) ([]readingdomain.Reaction, error) {
	tx, err := service.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result := make([]readingdomain.Reaction, 0, len(changes))
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	for _, change := range changes {
		if _, err = reaction(ctx, tx, change.TargetType, change.TargetID); err != nil {
			return nil, err
		}
		err = writeReaction(ctx, tx, change, now)
		if err != nil {
			return nil, err
		}
		saved, err := reaction(ctx, tx, change.TargetType, change.TargetID)
		if err != nil {
			return nil, err
		}
		result = append(result, saved)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}

// CROSS JOIN 固定从稀疏评价开始查主键，避免活动视图让优化器改成扫描整库媒体。
func reactionSource(kind string) string {
	queries := []string{}
	if kind == "" || kind == "comic" {
		queries = append(queries, `SELECT 'comic' AS target_type,r.target_id,r.reaction,r.updated_at,c.id AS comic_id,c.title AS comic_title,NULL AS chapter_id,NULL AS page_number,c.title AS title,NULL AS media_type FROM comic_reactions r CROSS JOIN active_comics c ON c.id=r.target_id`)
	}
	if kind == "" || kind == "chapter" {
		queries = append(queries, `SELECT 'chapter' AS target_type,r.target_id,r.reaction,r.updated_at,c.id AS comic_id,c.title AS comic_title,ch.id AS chapter_id,NULL AS page_number,ch.title AS title,NULL AS media_type FROM chapter_reactions r CROSS JOIN active_chapters ch ON ch.id=r.target_id CROSS JOIN active_comics c ON c.id=ch.comic_id`)
	}
	if kind == "" || kind == "media" {
		queries = append(queries, `SELECT 'media' AS target_type,r.target_id,r.reaction,r.updated_at,c.id AS comic_id,c.title AS comic_title,ch.id AS chapter_id,m.page_number,m.file_name AS title,m.media_type FROM media_reactions r CROSS JOIN active_media m ON m.id=r.target_id CROSS JOIN active_chapters ch ON ch.id=m.chapter_id CROSS JOIN active_comics c ON c.id=ch.comic_id`)
	}
	return "(" + strings.Join(queries, " UNION ALL ") + ") r"
}

func reactionPageQuery(kind, order string) string {
	// 左联接含多层 JOIN 的媒体视图会展开整表，锚点改为同一查询内的有索引标量读取。
	return `SELECT r.target_type,r.target_id,r.reaction,r.updated_at,r.comic_id,r.comic_title,r.chapter_id,r.page_number,r.title,r.media_type,
	 (SELECT anchor.chapter_id FROM active_media anchor WHERE anchor.id=p.media_id),
	 (SELECT anchor.page_number FROM active_media anchor WHERE anchor.id=p.media_id)
	 FROM ` + reactionSource(kind) + ` LEFT JOIN reading_progress p ON p.comic_id=r.comic_id
	 WHERE (?='' OR r.reaction=?) ORDER BY r.updated_at ` + order + `,r.target_type,r.target_id LIMIT ? OFFSET ?`
}

const historySource = ` FROM reading_progress p CROSS JOIN active_media m ON m.id=p.media_id CROSS JOIN active_chapters ch ON ch.id=m.chapter_id CROSS JOIN active_comics c ON c.id=ch.comic_id AND c.id=p.comic_id`

const historyLocalSelect = `SELECT 'local' AS kind,c.id AS comic_id,c.title AS title,'' AS cover_url,ch.id AS chapter_id,ch.title AS chapter_title,m.page_number AS page_number,m.id AS media_id,p.updated_at AS updated_at,
 NOT EXISTS(SELECT 1 FROM active_chapters later WHERE later.comic_id=c.id AND later.global_order>ch.global_order) AS last_chapter,
 NOT EXISTS(SELECT 1 FROM active_media later WHERE later.chapter_id=ch.id AND later.page_number>m.page_number) AS last_page,
 '' AS source_id,'' AS work_key,'' AS chapter_key,'' AS work_url,'' AS episode_key,0 AS position_ms,0 AS duration_ms,0 AS completed` + historySource

const historyOnlineSelect = `SELECT 'online' AS kind,'' AS comic_id,r.title AS title,r.cover AS cover_url,'' AS chapter_id,r.chapter_title AS chapter_title,r.page_number AS page_number,'' AS media_id,r.updated_at AS updated_at,
 0 AS last_chapter,0 AS last_page,r.source_id AS source_id,r.work_key AS work_key,r.chapter_key AS chapter_key,
 '' AS work_url,'' AS episode_key,0 AS position_ms,0 AS duration_ms,0 AS completed
 FROM online_reading_recent r
 WHERE r.title<>'' AND NOT EXISTS (
  SELECT 1 FROM online_work_map w JOIN active_comics c ON c.id=w.comic_id
  WHERE w.source_id=r.source_id AND w.work_key=r.work_key
 )`

const historyAnimeSelect = `SELECT 'anime' AS kind,'' AS comic_id,w.title AS title,COALESCE(w.poster_url,'') AS cover_url,'' AS chapter_id,p.episode_title AS chapter_title,0 AS page_number,'' AS media_id,p.updated_at AS updated_at,
 0 AS last_chapter,0 AS last_page,p.source_id AS source_id,p.work_key AS work_key,'' AS chapter_key,
 w.work_url AS work_url,p.episode_key AS episode_key,p.position_ms AS position_ms,p.duration_ms AS duration_ms,p.completed AS completed
 FROM anime_watch_progress p JOIN anime_works w ON w.source_id=p.source_id AND w.work_key=p.work_key
 WHERE NOT EXISTS (
  SELECT 1 FROM anime_watch_progress newer
  WHERE newer.source_id=p.source_id AND newer.work_key=p.work_key
  AND (newer.updated_at>p.updated_at OR (newer.updated_at=p.updated_at AND newer.episode_key>p.episode_key))
 )`

func historyUnion() string {
	return "(" + historyLocalSelect + " UNION ALL " + historyOnlineSelect + " UNION ALL " + historyAnimeSelect + ")"
}

func historyCountQuery() string {
	return "SELECT COUNT(*) FROM " + historyUnion() + " h WHERE (?='' OR h.kind=?)"
}

func historyPageQuery() string {
	return "SELECT h.kind,h.comic_id,h.title,h.cover_url,h.chapter_id,h.chapter_title,h.page_number,h.media_id,h.updated_at,h.last_chapter,h.last_page,h.source_id,h.work_key,h.chapter_key,h.work_url,h.episode_key,h.position_ms,h.duration_ms,h.completed FROM " +
		historyUnion() + " h WHERE (?='' OR h.kind=?) ORDER BY h.updated_at DESC,h.kind,h.comic_id,h.source_id,h.work_key LIMIT ? OFFSET ?"
}

func (service *sqliteRepository) Reactions(ctx context.Context, kind, value string, page, size int, oldest bool) (readingdomain.ReactionPage, error) {
	result := readingdomain.ReactionPage{Items: []readingdomain.Favorite{}, Page: page, PageSize: size}
	tx, err := service.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	from := " FROM " + reactionSource(kind)
	where := " WHERE (?='' OR r.reaction=?)"
	arguments := []any{value, value}
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*)"+from+where, arguments...).Scan(&result.Total); err != nil {
		return result, err
	}
	order := "DESC"
	if oldest {
		order = "ASC"
	}
	rows, err := tx.QueryContext(ctx, reactionPageQuery(kind, order), append(arguments, size, (page-1)*size)...)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var item readingdomain.Favorite
		if err = rows.Scan(&item.TargetType, &item.TargetID, &item.Value, &item.UpdatedAt, &item.ComicID, &item.ComicTitle, &item.ChapterID, &item.PageNumber, &item.Title, &item.MediaType, &item.LastReadChapterID, &item.LastReadPageNumber); err != nil {
			rows.Close()
			return result, err
		}
		if item.TargetType == "media" {
			url := "/api/v1/media/" + item.TargetID + "/content"
			item.ContentURL = &url
		}
		result.Items = append(result.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func (service *sqliteRepository) History(ctx context.Context, kind string, page, size int) (readingdomain.HistoryPage, error) {
	result := readingdomain.HistoryPage{Items: []readingdomain.HistoryEntry{}, Page: page, PageSize: size}
	tx, err := service.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, historyCountQuery(), kind, kind).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := tx.QueryContext(ctx, historyPageQuery(), kind, kind, size, (page-1)*size)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var item readingdomain.HistoryEntry
		var lastChapter, lastPage int
		var workURL, episodeKey string
		var positionMs, durationMs int64
		var completed int
		if err = rows.Scan(&item.Kind, &item.ComicID, &item.Title, &item.CoverURL, &item.ChapterID, &item.ChapterTitle, &item.PageNumber, &item.MediaID, &item.UpdatedAt, &lastChapter, &lastPage, &item.SourceID, &item.WorkKey, &item.ChapterKey, &workURL, &episodeKey, &positionMs, &durationMs, &completed); err != nil {
			rows.Close()
			return result, err
		}
		if item.Kind == "local" {
			item.ContentURL = "/api/v1/media/" + item.MediaID + "/content"
			item.Completed = readingdomain.ReadingCompleted(lastChapter == 1, lastPage == 1)
		}
		if item.Kind == "anime" {
			item.WorkURL = workURL
			item.EpisodeKey = episodeKey
			position, duration := positionMs, durationMs
			item.PositionMs, item.DurationMs = &position, &duration
			item.Completed = completed == 1
		}
		result.Items = append(result.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func onlineProgress(ctx context.Context, tx *sql.Tx, sourceID, workKey, chapterKey string) (readingdomain.OnlineProgress, error) {
	result := readingdomain.OnlineProgress{SourceID: sourceID, WorkKey: workKey, ChapterKey: chapterKey}
	err := tx.QueryRowContext(ctx, "SELECT page_number,updated_at FROM online_reading_progress WHERE source_id=? AND work_key=? AND chapter_key=?", sourceID, workKey, chapterKey).
		Scan(&result.PageNumber, &result.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return result, librarydomain.ErrNotFound
	}
	return result, err
}

func (service *sqliteRepository) OnlineProgress(ctx context.Context, sourceID, workKey, chapterKey string) (readingdomain.OnlineProgress, error) {
	tx, err := service.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return readingdomain.OnlineProgress{}, err
	}
	defer tx.Rollback()
	progress, err := onlineProgress(ctx, tx, sourceID, workKey, chapterKey)
	if err != nil {
		return progress, err
	}
	return progress, tx.Commit()
}

const onlineRecentUpsert = `INSERT INTO online_reading_recent(source_id,work_key,title,cover,chapter_key,chapter_title,page_number,updated_at)
 VALUES(?,?,?,?,?,?,?,?)
 ON CONFLICT(source_id,work_key) DO UPDATE SET
  title=COALESCE(NULLIF(excluded.title,''),online_reading_recent.title),
  cover=COALESCE(NULLIF(excluded.cover,''),online_reading_recent.cover),
  chapter_key=excluded.chapter_key,
  chapter_title=COALESCE(NULLIF(excluded.chapter_title,''),online_reading_recent.chapter_title),
  page_number=excluded.page_number,
  updated_at=excluded.updated_at`

func (service *sqliteRepository) SaveOnlineProgress(ctx context.Context, sourceID, workKey, chapterKey string, page int, snapshot readingdomain.OnlineProgressSnapshot) (readingdomain.OnlineProgress, error) {
	tx, err := service.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return readingdomain.OnlineProgress{}, err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	if _, err = tx.ExecContext(ctx, "INSERT INTO online_reading_progress(source_id,work_key,chapter_key,page_number,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(source_id,work_key,chapter_key) DO UPDATE SET page_number=excluded.page_number,updated_at=excluded.updated_at", sourceID, workKey, chapterKey, page, now); err != nil {
		return readingdomain.OnlineProgress{}, err
	}
	if _, err = tx.ExecContext(ctx, onlineRecentUpsert, sourceID, workKey, snapshot.Title, snapshot.Cover, chapterKey, snapshot.ChapterTitle, page, now); err != nil {
		return readingdomain.OnlineProgress{}, err
	}
	progress, err := onlineProgress(ctx, tx, sourceID, workKey, chapterKey)
	if err != nil {
		return progress, err
	}
	return progress, tx.Commit()
}
