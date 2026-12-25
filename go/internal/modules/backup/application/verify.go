package application

import (
	"context"
	"path/filepath"

	"comicatlas.local/backend/internal/modules/backup/application/ports"
	"comicatlas.local/backend/internal/modules/backup/domain"
)

func (service *Service) Verify(ctx context.Context, name string) (manifest domain.Manifest, result error) {
	source, err := service.files.Open(ctx, name)
	if err != nil {
		return manifest, err
	}
	defer closeResult(&result, source.Close)
	manifest, err = source.Manifest(ctx)
	if err != nil {
		return manifest, err
	}
	object, err := source.Measure(ctx, domain.CatalogPath)
	if err != nil {
		return manifest, err
	}
	if object != manifest.Catalog {
		return manifest, domain.ErrInvalid
	}
	index, err := service.catalogs.Open(ctx, filepath.Join(source.Root(), domain.CatalogPath))
	if err != nil {
		return manifest, err
	}
	defer closeResult(&result, index.Close)
	summary, err := index.Summary(ctx)
	if err != nil {
		return manifest, err
	}
	if summary != manifest.Summary {
		return manifest, domain.ErrInvalid
	}
	if err := index.Each(ctx, func(entry domain.Entry) error { return source.Check(ctx, entry) }); err != nil {
		return manifest, err
	}
	return manifest, service.verifyTail(ctx, source, index, manifest, source.Root())
}

// verifyTail 在读取或复制内容后回读数据库、目录索引与清单，确认来源在操作期间没有变化。
func (service *Service) verifyTail(
	ctx context.Context,
	source ports.Bundle,
	index ports.CatalogReader,
	manifest domain.Manifest,
	databaseRoot string,
) error {
	info, err := service.databases.Inspect(ctx, filepath.Join(databaseRoot, filepath.FromSlash(domain.DatabasePath)))
	if err != nil {
		return err
	}
	if info != manifest.Database {
		return domain.ErrInvalid
	}
	if err := source.CheckExtra(ctx, index); err != nil {
		return err
	}
	object, err := source.Measure(ctx, domain.CatalogPath)
	if err != nil {
		return err
	}
	if object != manifest.Catalog {
		return domain.ErrInvalid
	}
	again, err := source.Manifest(ctx)
	if err != nil {
		return err
	}
	if again != manifest {
		return domain.ErrInvalid
	}
	return nil
}
