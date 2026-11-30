package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/platform/persistence"
)

type ruleRepository struct{ database *persistence.Database }

func NewRules(database *persistence.Database) *ruleRepository {
	return &ruleRepository{database: database}
}

var _ ports.RuleStore = (*ruleRepository)(nil)

func (repository *ruleRepository) BuiltinEnabled(ctx context.Context, id string) (bool, error) {
	var enabled bool
	err := repository.database.Reader.QueryRowContext(ctx, "SELECT enabled FROM online_builtin_sources WHERE source_id=?", id).Scan(&enabled)
	return enabled, err
}

func (repository *ruleRepository) SetRuleEnabled(ctx context.Context, sourceID string, enabled bool) error {
	value := 0
	if enabled {
		value = 1
	}
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query := "UPDATE online_source_rules SET enabled=? WHERE source_id=?"
	if domain.IsBuiltinID(sourceID) {
		query = "UPDATE online_builtin_sources SET enabled=? WHERE source_id=?"
	}
	result, err := tx.ExecContext(ctx, query, value, sourceID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ports.ErrRuleNotFound
	}
	return tx.Commit()
}

// DeleteRule 在一个事务内删除规则原文与分组元数据。
func (repository *ruleRepository) DeleteRule(ctx context.Context, sourceID string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "DELETE FROM online_source_rules WHERE source_id=?", sourceID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ports.ErrRuleNotFound
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM online_source_meta WHERE source_id=?", sourceID); err != nil {
		return err
	}
	return tx.Commit()
}

// Seeded 报告默认规则是否已经播种过。
func (repository *ruleRepository) Seeded(ctx context.Context) (bool, error) {
	var seededAt string
	err := repository.database.Reader.QueryRowContext(ctx, "SELECT seeded_at FROM online_source_seed WHERE id=1").Scan(&seededAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// MarkSeeded 记录默认规则已播种；重复调用保留首次时间。
func (repository *ruleRepository) MarkSeeded(ctx context.Context, at string) error {
	_, err := repository.database.Writer.ExecContext(ctx,
		"INSERT INTO online_source_seed(id, seeded_at) VALUES(1, ?) ON CONFLICT(id) DO NOTHING", at)
	return err
}

func (repository *ruleRepository) ListRules(ctx context.Context) ([]ports.StoredRule, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT source_id,payload,version,enabled,updated_at FROM online_source_rules ORDER BY source_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rules := make([]ports.StoredRule, 0, 8)
	for rows.Next() {
		var rule ports.StoredRule
		var payload string
		var enabled int
		if err = rows.Scan(&rule.SourceID, &payload, &rule.Version, &enabled, &rule.UpdatedAt); err != nil {
			return nil, err
		}
		rule.Payload = []byte(payload)
		rule.Enabled = enabled == 1
		rules = append(rules, rule)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return rules, tx.Commit()
}

func (repository *ruleRepository) SaveRules(ctx context.Context, rules []ports.StoredRule, metas ...ports.OnlineSourceMeta) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, rule := range rules {
		enabled := 0
		if rule.Enabled {
			enabled = 1
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO online_source_rules(source_id,payload,version,enabled,updated_at) VALUES(?,?,?,?,?)
ON CONFLICT(source_id) DO UPDATE SET payload=excluded.payload,version=excluded.version,enabled=excluded.enabled,updated_at=excluded.updated_at`,
			rule.SourceID, string(rule.Payload), rule.Version, enabled, rule.UpdatedAt); err != nil {
			return err
		}
	}
	for _, meta := range metas {
		if _, err = tx.ExecContext(ctx, `INSERT INTO online_source_meta(source_id,group_name,sort_order,hidden,updated_at) VALUES(?,?,?,?,?)
ON CONFLICT(source_id) DO UPDATE SET group_name=excluded.group_name,sort_order=excluded.sort_order,hidden=excluded.hidden,updated_at=excluded.updated_at`,
			meta.SourceID, meta.Group, meta.SortOrder, meta.Hidden, meta.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (repository *ruleRepository) SaveMeta(ctx context.Context, meta ports.OnlineSourceMeta) error {
	return repository.SaveRules(ctx, nil, meta)
}

// SetGroup 一次事务更新整批来源分组，保留已有排序与隐藏状态。
func (repository *ruleRepository) SetGroup(ctx context.Context, sourceIDs []string, group, updatedAt string) error {
	tx, err := repository.database.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, sourceID := range sourceIDs {
		if _, err = tx.ExecContext(ctx, `INSERT INTO online_source_meta(source_id,group_name,sort_order,hidden,updated_at) VALUES(?,?,0,0,?)
ON CONFLICT(source_id) DO UPDATE SET group_name=excluded.group_name,updated_at=excluded.updated_at`,
			sourceID, group, updatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (repository *ruleRepository) ListMeta(ctx context.Context) ([]ports.OnlineSourceMeta, error) {
	tx, err := repository.database.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT source_id,group_name,sort_order,hidden,updated_at FROM online_source_meta ORDER BY sort_order,source_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	metas := make([]ports.OnlineSourceMeta, 0, 8)
	for rows.Next() {
		var meta ports.OnlineSourceMeta
		var hidden int
		if err = rows.Scan(&meta.SourceID, &meta.Group, &meta.SortOrder, &hidden, &meta.UpdatedAt); err != nil {
			return nil, err
		}
		meta.Hidden = hidden == 1
		metas = append(metas, meta)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return metas, tx.Commit()
}
