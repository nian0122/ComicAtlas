package application

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"comicatlas.local/backend/internal/modules/backup/domain"
)

func (service *Service) Restore(ctx context.Context, request domain.RestoreRequest) (receipt domain.RestoreReceipt, result error) {
	if strings.TrimSpace(request.Source) == "" || strings.TrimSpace(request.Destination) == "" {
		return receipt, domain.ErrValidation
	}
	work, roots, err := service.files.Begin(ctx, request.Destination, []string{request.Source})
	if err != nil {
		return receipt, err
	}
	defer closeResult(&result, work.Close)
	manifest, err := service.Verify(ctx, roots[0])
	if err != nil {
		return receipt, err
	}
	source, err := service.files.Open(ctx, roots[0])
	if err != nil {
		return receipt, err
	}
	defer closeResult(&result, source.Close)
	index, err := service.catalogs.Open(ctx, filepath.Join(source.Root(), domain.CatalogPath))
	if err != nil {
		return receipt, err
	}
	defer closeResult(&result, index.Close)
	if err := index.Each(ctx, func(entry domain.Entry) error { return work.ImportEntry(ctx, source.Root(), entry) }); err != nil {
		return receipt, err
	}
	if err := service.verifyTail(ctx, source, index, manifest, work.Root()); err != nil {
		return receipt, err
	}
	receipt = domain.RestoreReceipt{Format: "comicatlas-restore", Version: domain.Version, BackupID: manifest.ID, RestoredAt: time.Now().UTC().Format(time.RFC3339Nano), Database: manifest.Database, Summary: manifest.Summary}
	if err := work.WriteReceipt(ctx, receipt); err != nil {
		return domain.RestoreReceipt{}, err
	}
	if err := work.Publish(ctx); err != nil {
		return receipt, err
	}
	return receipt, nil
}
