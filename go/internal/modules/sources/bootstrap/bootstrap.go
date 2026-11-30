// Package bootstrap 组装书源应用服务与模块私有实现。
package bootstrap

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"

	"comicatlas.local/backend/internal/modules/sources/internal/adapters"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
	"comicatlas.local/backend/internal/modules/sources/internal/keiyoushi"
	"comicatlas.local/backend/internal/modules/sources/internal/mihon"
	"comicatlas.local/backend/internal/modules/sources/internal/rules"
)

// 规则是可热加载的数据；编译期嵌入的是随版本发布的默认规则。
//
//go:embed rules/*.json
var ruleFiles embed.FS

// MihonOptions 是扩展宿主相关依赖；Host 为空表示本进程未配置宿主，扩展管理不可用。
type MihonOptions struct {
	RepositoryURL string
	DataDirectory string
	Host          ports.MihonHost
	Store         ports.ExtensionStore
	Refs          ports.MihonRefStore
	Tasks         ports.MihonInstallTasks
	// Proxy 是书源网络请求使用的可选代理；为空表示直接连接。
	Proxy *url.URL
}

// Extensions 在配置了宿主时组装扩展管理服务；未配置时返回 nil，管理接口据此报告不可用。
func (options MihonOptions) Extensions(registry *application.Registry) (*application.Extensions, error) {
	if options.Host == nil {
		return nil, nil
	}
	if options.Store == nil || options.Refs == nil || options.Tasks == nil {
		return nil, errors.New("扩展宿主缺少存储或任务依赖")
	}
	catalog, err := keiyoushi.New(options.RepositoryURL, options.Proxy)
	if err != nil {
		return nil, err
	}
	fetcher, err := mihon.NewFetcher(options.DataDirectory, options.RepositoryURL, options.Proxy)
	if err != nil {
		return nil, err
	}
	factory := func(extension domain.MihonExtension, source domain.MihonInstalledSource) (application.Source, error) {
		return mihon.New(options.Host, options.Refs, extension, source), nil
	}
	return application.NewExtensions(registry, options.RepositoryURL, options.Store, options.Host, catalog, fetcher, options.Tasks, factory), nil
}

// New 加载持久化规则并注册书源实现；首次启动以内置规则种子化。
type Options struct {
	MihonOptions
	ImageMaxBytes int64
	ImageTimeout  time.Duration
}

func New(store ports.RuleStore, options Options) (*application.Service, *application.Rules, *application.Extensions, error) {
	registry := application.NewRegistry()
	compile := func(payload []byte) (application.Source, error) {
		rule, err := rules.Parse(payload)
		if err != nil {
			return nil, err
		}
		if !domain.IsRuleID(rule.ID) {
			return nil, fmt.Errorf("标识 %s 属于其他书源类型", rule.ID)
		}
		client, err := fetch.New(fetch.Options{
			Hosts: rule.Hosts, Proxy: options.Proxy,
			MaxImageBytes: options.ImageMaxBytes, StreamTimeout: options.ImageTimeout,
			MaxConcurrent: 8,
		})
		if err != nil {
			return nil, err
		}
		return adapters.NewRuleSource(rule, client)
	}
	stored, err := store.ListRules(context.Background())
	if err != nil {
		return nil, nil, nil, fmt.Errorf("读取书源规则失败: %w", err)
	}
	seeded, err := store.Seeded(context.Background())
	if err != nil {
		return nil, nil, nil, fmt.Errorf("读取默认规则播种状态失败: %w", err)
	}
	if len(stored) > 0 {
		for _, rule := range stored {
			source, compileErr := compile(rule.Payload)
			if compileErr != nil {
				return nil, nil, nil, fmt.Errorf("书源规则 %s 无效: %w", rule.SourceID, compileErr)
			}
			if registerErr := registry.Register(source); registerErr != nil {
				return nil, nil, nil, fmt.Errorf("书源 %s 注册失败: %w", rule.SourceID, registerErr)
			}
			if !rule.Enabled {
				if enableErr := registry.SetEnabled(rule.SourceID, false); enableErr != nil {
					return nil, nil, nil, enableErr
				}
			}
		}
	} else if !seeded {
		if err = seedDefaults(registry, store, compile); err != nil {
			return nil, nil, nil, err
		}
	}
	if !seeded {
		if err = store.MarkSeeded(context.Background(), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return nil, nil, nil, fmt.Errorf("记录默认规则播种状态失败: %w", err)
		}
	}
	if err = registerAdapters(registry, options); err != nil {
		return nil, nil, nil, err
	}
	for _, info := range registry.All() {
		if !domain.IsBuiltinID(info.ID) {
			continue
		}
		enabled, err := store.BuiltinEnabled(context.Background(), info.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		if err = registry.SetEnabled(info.ID, enabled); err != nil {
			return nil, nil, nil, err
		}
	}
	extensions, err := options.Extensions(registry)
	if err != nil {
		return nil, nil, nil, err
	}
	return application.NewService(registry), application.NewRules(registry, store, compile), extensions, nil
}

// registerAdapters 注册规则无法表达的编译期适配器；与规则源共用同一 ID 空间。
func registerAdapters(registry *application.Registry, options Options) error {
	client, err := fetch.New(fetch.Options{
		Hosts: []string{"komiic.com", "img.komiic.com"}, Proxy: options.Proxy,
		MaxImageBytes: options.ImageMaxBytes, StreamTimeout: options.ImageTimeout,
		MaxConcurrent: 8,
	})
	if err != nil {
		return err
	}
	source, err := adapters.NewKomiicSource(client)
	if err != nil {
		return err
	}
	if err = registry.Register(source); err != nil {
		return err
	}
	ehentai, err := adapters.NewEHentaiSource(options.Proxy, options.ImageMaxBytes, options.ImageTimeout)
	if err != nil {
		return err
	}
	return registry.Register(ehentai)
}

func seedDefaults(registry *application.Registry, store ports.RuleStore, compile application.RuleCompiler) error {
	entries, err := ruleFiles.ReadDir("rules")
	if err != nil {
		return fmt.Errorf("读取内置书源规则失败: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		payload, err := ruleFiles.ReadFile("rules/" + entry.Name())
		if err != nil {
			return fmt.Errorf("读取书源规则 %s 失败: %w", entry.Name(), err)
		}
		source, err := compile(payload)
		if err != nil {
			return fmt.Errorf("书源规则 %s 无效: %w", entry.Name(), err)
		}
		if err = registry.Register(source); err != nil {
			return fmt.Errorf("书源注册失败: %w", err)
		}
		info := source.Info()
		if err = store.SaveRules(context.Background(), []ports.StoredRule{{
			SourceID: info.ID, Version: info.Version, Payload: payload, Enabled: true, UpdatedAt: now,
		}}); err != nil {
			return fmt.Errorf("保存默认书源规则失败: %w", err)
		}
	}
	return nil
}
