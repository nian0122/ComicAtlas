package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type extensionRepository struct {
	database *persistence.Database
}

// NewExtensions 创建扩展记录存储。
func NewExtensions(database *persistence.Database) ports.ExtensionStore {
	return &extensionRepository{database: database}
}

func (repository *extensionRepository) SaveExtension(ctx context.Context, extension domain.MihonExtension) error {
	return repository.write(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO mihon_extensions(package_name,version_name,version_code,extension_api,signer_fingerprint,apk_sha256,apk_path,installed_at)
			VALUES(?,?,?,?,?,?,?,?)
			ON CONFLICT(package_name) DO UPDATE SET version_name=excluded.version_name, version_code=excluded.version_code,
			extension_api=excluded.extension_api, signer_fingerprint=excluded.signer_fingerprint, apk_sha256=excluded.apk_sha256,
			apk_path=excluded.apk_path, installed_at=excluded.installed_at`,
			extension.PackageName, extension.VersionName, extension.VersionCode, extension.ExtensionAPI,
			extension.Fingerprint, extension.APKSHA256, extension.APKPath, extension.InstalledAt); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM mihon_sources WHERE package_name=?", extension.PackageName); err != nil {
			return err
		}
		for _, source := range extension.Sources {
			if _, err := tx.ExecContext(ctx, "INSERT INTO mihon_source_owners(source_id,package_name) VALUES(?,?) ON CONFLICT(source_id) DO NOTHING", source.SourceID, extension.PackageName); err != nil {
				return err
			}
			var owner string
			if err := tx.QueryRowContext(ctx, "SELECT package_name FROM mihon_source_owners WHERE source_id=?", source.SourceID).Scan(&owner); err != nil {
				return err
			}
			if owner != extension.PackageName {
				return domain.ErrCatalogMismatch
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO mihon_sources(source_id,package_name,name,language,enabled) VALUES(?,?,?,?,?)",
				source.SourceID, extension.PackageName, source.Name, source.Language, source.Enabled); err != nil {
				return err
			}
		}
		return nil
	})
}

func (repository *extensionRepository) write(ctx context.Context, action func(*sql.Tx) error) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = action(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (repository *extensionRepository) RemoveExtension(ctx context.Context, packageName string) error {
	return repository.write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM mihon_extensions WHERE package_name=?", packageName)
		return err
	})
}

func (repository *extensionRepository) ListExtensions(ctx context.Context) ([]domain.MihonExtension, error) {
	rows, err := repository.database.Reader.QueryContext(ctx, `SELECT package_name,version_name,version_code,extension_api,signer_fingerprint,apk_sha256,apk_path,installed_at FROM mihon_extensions ORDER BY package_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var extensions []domain.MihonExtension
	byName := map[string]int{}
	for rows.Next() {
		var extension domain.MihonExtension
		if err = rows.Scan(&extension.PackageName, &extension.VersionName, &extension.VersionCode, &extension.ExtensionAPI,
			&extension.Fingerprint, &extension.APKSHA256, &extension.APKPath, &extension.InstalledAt); err != nil {
			return nil, err
		}
		byName[extension.PackageName] = len(extensions)
		extensions = append(extensions, extension)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	sourceRows, err := repository.database.Reader.QueryContext(ctx, "SELECT package_name,source_id,name,language,enabled FROM mihon_sources ORDER BY package_name,source_id")
	if err != nil {
		return nil, err
	}
	defer sourceRows.Close()
	for sourceRows.Next() {
		var packageName, sourceID, name, language string
		var enabled bool
		if err = sourceRows.Scan(&packageName, &sourceID, &name, &language, &enabled); err != nil {
			return nil, err
		}
		index, ok := byName[packageName]
		if !ok {
			continue
		}
		extensions[index].Sources = append(extensions[index].Sources,
			domain.MihonInstalledSource{SourceID: sourceID, Name: name, Language: language, Enabled: enabled})
	}
	return extensions, sourceRows.Err()
}

func (repository *extensionRepository) SetSourceEnabled(ctx context.Context, sourceID string, enabled bool) error {
	return repository.write(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "UPDATE mihon_sources SET enabled=? WHERE source_id=?", enabled, sourceID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ports.ErrExtensionNotFound
		}
		return nil
	})
}

func (repository *extensionRepository) Repository(ctx context.Context) (string, bool, error) {
	var fingerprint string
	err := repository.database.Reader.QueryRowContext(ctx, "SELECT signing_key_fingerprint FROM mihon_repository LIMIT 1").Scan(&fingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return fingerprint, true, nil
}

func (repository *extensionRepository) SaveRepository(ctx context.Context, fingerprint string) error {
	return repository.write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO mihon_repository(repository_url,signing_key_fingerprint,updated_at) VALUES('keiyoushi',?,strftime('%Y-%m-%dT%H:%M:%f000Z','now')) ON CONFLICT(repository_url) DO UPDATE SET signing_key_fingerprint=excluded.signing_key_fingerprint, updated_at=excluded.updated_at", fingerprint)
		return err
	})
}
