package sqlite

import (
	"context"
	"database/sql"
	"errors"

	animeports "comicatlas.local/backend/internal/modules/anime/application/ports"
	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type sqliteRepository struct {
	database *persistence.Database
}

// New 创建动漫配置与插件的 SQLite 存储。
func New(database *persistence.Database) *sqliteRepository {
	return &sqliteRepository{database: database}
}

var _ animeports.AnimeStore = (*sqliteRepository)(nil)

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (store *sqliteRepository) UpsertRepository(ctx context.Context, repository animedomain.Repository) error {
	_, err := store.database.Writer.ExecContext(ctx, `INSERT INTO anime_repositories(id,url,name,icon_url,added_at) VALUES(?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET url=excluded.url,name=excluded.name,icon_url=excluded.icon_url,added_at=excluded.added_at`,
		repository.ID, repository.URL, repository.Name, nullableText(repository.IconURL), repository.AddedAt)
	return err
}

func (store *sqliteRepository) RemoveRepository(ctx context.Context, id string) error {
	_, err := store.database.Writer.ExecContext(ctx, "DELETE FROM anime_repositories WHERE id=?", id)
	return err
}

func (store *sqliteRepository) ListRepositories(ctx context.Context) ([]animedomain.Repository, error) {
	rows, err := store.database.Reader.QueryContext(ctx, "SELECT id,url,name,icon_url,added_at FROM anime_repositories ORDER BY added_at,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	repositories := make([]animedomain.Repository, 0)
	for rows.Next() {
		var repository animedomain.Repository
		var iconURL sql.NullString
		if err = rows.Scan(&repository.ID, &repository.URL, &repository.Name, &iconURL, &repository.AddedAt); err != nil {
			return nil, err
		}
		repository.IconURL = iconURL.String
		repositories = append(repositories, repository)
	}
	return repositories, rows.Err()
}

const pluginColumns = "id,repository_id,name,version,language,package_sha256,package_path,icon_url,installed_at,updated_at"

func scanPlugin(scanner interface{ Scan(...any) error }) (animedomain.Plugin, error) {
	var plugin animedomain.Plugin
	var repositoryID, version, language, iconURL sql.NullString
	err := scanner.Scan(&plugin.ID, &repositoryID, &plugin.Name, &version, &language, &plugin.PackageSHA256, &plugin.PackagePath, &iconURL, &plugin.InstalledAt, &plugin.UpdatedAt)
	if err != nil {
		return animedomain.Plugin{}, err
	}
	plugin.RepositoryID = repositoryID.String
	plugin.Version = version.String
	plugin.Language = language.String
	plugin.IconURL = iconURL.String
	return plugin, nil
}

func (store *sqliteRepository) SavePlugin(ctx context.Context, plugin animedomain.Plugin) error {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO anime_plugins(id,repository_id,name,version,language,package_sha256,package_path,icon_url,installed_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET repository_id=excluded.repository_id,name=excluded.name,version=excluded.version,
		language=excluded.language,package_sha256=excluded.package_sha256,package_path=excluded.package_path,
		icon_url=excluded.icon_url,installed_at=excluded.installed_at,updated_at=excluded.updated_at`,
		plugin.ID, nullableText(plugin.RepositoryID), plugin.Name, nullableText(plugin.Version), nullableText(plugin.Language),
		plugin.PackageSHA256, plugin.PackagePath, nullableText(plugin.IconURL), plugin.InstalledAt, plugin.UpdatedAt); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM anime_plugin_sources WHERE plugin_id=?", plugin.ID); err != nil {
		return err
	}
	for _, source := range plugin.Sources {
		if _, err = tx.ExecContext(ctx, "INSERT INTO anime_plugin_sources(id,plugin_id,provider_key,name,language,icon_url) VALUES(?,?,?,?,?,?)",
			source.ID, plugin.ID, source.ProviderKey, source.Name, nullableText(source.Language), nullableText(source.IconURL)); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM anime_source_settings WHERE source_id NOT IN (SELECT id FROM anime_plugin_sources)"); err != nil {
		return err
	}
	return tx.Commit()
}

func (store *sqliteRepository) RemovePlugin(ctx context.Context, id string) error {
	tx, err := store.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "DELETE FROM anime_source_settings WHERE source_id IN (SELECT id FROM anime_plugin_sources WHERE plugin_id=?)", id); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM anime_plugins WHERE id=?", id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return animedomain.ErrPluginNotFound
	}
	return tx.Commit()
}

func (store *sqliteRepository) GetPlugin(ctx context.Context, id string) (animedomain.Plugin, error) {
	plugin, err := scanPlugin(store.database.Reader.QueryRowContext(ctx, "SELECT "+pluginColumns+" FROM anime_plugins WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return animedomain.Plugin{}, animedomain.ErrPluginNotFound
	}
	if err != nil {
		return animedomain.Plugin{}, err
	}
	rows, err := store.database.Reader.QueryContext(ctx, "SELECT id,provider_key,name,language,icon_url FROM anime_plugin_sources WHERE plugin_id=? ORDER BY provider_key,id", id)
	if err != nil {
		return animedomain.Plugin{}, err
	}
	defer rows.Close()
	for rows.Next() {
		plugin.Sources, err = scanSource(rows, id, plugin.Sources)
		if err != nil {
			return animedomain.Plugin{}, err
		}
	}
	return plugin, rows.Err()
}

func scanSource(rows *sql.Rows, pluginID string, sources []animedomain.Source) ([]animedomain.Source, error) {
	var source animedomain.Source
	var language, iconURL sql.NullString
	if err := rows.Scan(&source.ID, &source.ProviderKey, &source.Name, &language, &iconURL); err != nil {
		return nil, err
	}
	source.PluginID = pluginID
	source.Language = language.String
	source.IconURL = iconURL.String
	return append(sources, source), nil
}

func (store *sqliteRepository) ListPlugins(ctx context.Context) ([]animedomain.Plugin, error) {
	rows, err := store.database.Reader.QueryContext(ctx, "SELECT "+pluginColumns+" FROM anime_plugins ORDER BY name,id")
	if err != nil {
		return nil, err
	}
	plugins := make([]animedomain.Plugin, 0)
	for rows.Next() {
		plugin, scanErr := scanPlugin(rows)
		if scanErr != nil {
			rows.Close()
			return nil, scanErr
		}
		plugins = append(plugins, plugin)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	byID := make(map[string]int, len(plugins))
	for index := range plugins {
		byID[plugins[index].ID] = index
	}
	sourceRows, err := store.database.Reader.QueryContext(ctx, "SELECT plugin_id,id,provider_key,name,language,icon_url FROM anime_plugin_sources ORDER BY plugin_id,provider_key,id")
	if err != nil {
		return nil, err
	}
	defer sourceRows.Close()
	for sourceRows.Next() {
		var pluginID string
		var source animedomain.Source
		var language, iconURL sql.NullString
		if err = sourceRows.Scan(&pluginID, &source.ID, &source.ProviderKey, &source.Name, &language, &iconURL); err != nil {
			return nil, err
		}
		index, exists := byID[pluginID]
		if !exists {
			continue
		}
		source.PluginID = pluginID
		source.Language = language.String
		source.IconURL = iconURL.String
		plugins[index].Sources = append(plugins[index].Sources, source)
	}
	return plugins, sourceRows.Err()
}
