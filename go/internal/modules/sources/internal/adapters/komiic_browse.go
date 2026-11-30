package adapters

import (
	"context"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// Sections 返回 Komiic 的固定浏览栏目：热门与最新。
func (source *komiicSource) Sections(context.Context) ([]domain.BrowseSection, error) {
	return []domain.BrowseSection{
		{ID: "hot", Title: "热门", Order: 1},
		{ID: "latest", Title: "最新", Order: 2},
	}, nil
}

// Categories 返回 Komiic 分类及其分组与作品数。
func (source *komiicSource) Categories(ctx context.Context) ([]domain.BrowseCategory, error) {
	var data struct {
		Categories []komiicCategory `json:"allCategory"`
	}
	if err := source.query(ctx, "query{ allCategory { id name group comicCount } }", nil, &data); err != nil {
		return nil, err
	}
	categories := make([]domain.BrowseCategory, 0, len(data.Categories))
	for _, category := range data.Categories {
		categories = append(categories, domain.BrowseCategory{
			ID: category.ID, Title: category.Name, Group: category.Group, Count: category.ComicCount,
		})
	}
	return categories, nil
}

// Browse 按栏目或分类分页；返回条数等于页大小表示还有下一页。
func (source *komiicSource) Browse(ctx context.Context, query domain.BrowseQuery) (domain.MangaPage, error) {
	variables := map[string]any{
		"limit": query.PageSize, "offset": (query.Page - 1) * query.PageSize,
	}
	var comics []komiicComic
	switch {
	case query.CategoryID != "":
		variables["id"] = query.CategoryID
		var data struct {
			Comics []komiicComic `json:"comicByCategories"`
		}
		if err := source.query(ctx, "query($id:ID!,$limit:Int!,$offset:Int!){ comicByCategories(categoryId:[$id], pagination:{limit:$limit,offset:$offset,orderBy:DATE_UPDATED,asc:false}){ id title imageUrl } }", variables, &data); err != nil {
			return domain.MangaPage{}, err
		}
		comics = data.Comics
	case query.SectionID == "latest":
		var data struct {
			Comics []komiicComic `json:"recentUpdate"`
		}
		if err := source.query(ctx, "query($limit:Int!,$offset:Int!){ recentUpdate(pagination:{limit:$limit,offset:$offset,orderBy:DATE_UPDATED,asc:false}){ id title imageUrl } }", variables, &data); err != nil {
			return domain.MangaPage{}, err
		}
		comics = data.Comics
	default:
		var data struct {
			Comics []komiicComic `json:"hotComics"`
		}
		if err := source.query(ctx, "query($limit:Int!,$offset:Int!){ hotComics(pagination:{limit:$limit,offset:$offset,orderBy:VIEWS,asc:false}){ id title imageUrl } }", variables, &data); err != nil {
			return domain.MangaPage{}, err
		}
		comics = data.Comics
	}
	items := make([]domain.MangaSummary, 0, len(comics))
	for _, comic := range comics {
		items = append(items, domain.MangaSummary{WorkKey: comic.ID, Title: comic.Title, Cover: comic.ImageURL})
	}
	return domain.MangaPage{Items: items, HasNext: len(items) == query.PageSize}, nil
}
