package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	librarydomain "comicatlas.local/backend/internal/modules/library/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

// AppendPlanWriter 在完成事务内创建作品，或向已有作品追加章节与媒体。
// 作品已存在时只追加结构，不覆盖已有标题、分类与标签。
func (service *sqliteRepository) AppendPlanWriter(plan librarydomain.Plan) persistence.WriteAction {
	return func(ctx context.Context, tx *sql.Tx) error { return service.appendTx(ctx, tx, plan) }
}

func (service *sqliteRepository) appendTx(ctx context.Context, tx *sql.Tx, plan librarydomain.Plan) error {
	if err := librarydomain.ValidateImportedProgress(plan); err != nil {
		return err
	}
	var existing int
	err := tx.QueryRowContext(ctx, "SELECT 1 FROM active_comics WHERE id=?", plan.Comic.ID).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) {
		return service.InsertTx(ctx, tx, plan)
	}
	if err != nil {
		return err
	}
	for _, node := range plan.Catalogs {
		if _, err = tx.ExecContext(ctx, "INSERT INTO catalogs VALUES(?,?,?,?,?)", node.ID, plan.Comic.ID, node.ParentID, node.Title, node.SortOrder); err != nil {
			return err
		}
	}
	var order int
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(global_order),0) FROM active_chapters WHERE comic_id=?", plan.Comic.ID).Scan(&order); err != nil {
		return err
	}
	for _, chapter := range plan.Chapters {
		order++
		if _, err = tx.ExecContext(ctx, "INSERT INTO chapters(id,comic_id,catalog_id,title,global_order,sort_order) VALUES(?,?,?,?,?,?)", chapter.ID, plan.Comic.ID, chapter.CatalogID, chapter.Title, order, order); err != nil {
			return err
		}
	}
	for _, item := range plan.Media {
		var video any
		if item.Video != nil {
			data, err := json.Marshal(item.Video)
			if err != nil {
				return err
			}
			video = string(data)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO media(id,chapter_id,page_number,file_name,relative_path,media_type,content_type,size,width,height,video_metadata,modified_ns) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", item.ID, item.ChapterID, item.PageNumber, item.FileName, item.RelativePath, item.MediaType, item.ContentType, item.Size, item.Width, item.Height, video, item.Modified); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE comics SET structure_version=structure_version+1 WHERE id=?", plan.Comic.ID)
	return err
}
