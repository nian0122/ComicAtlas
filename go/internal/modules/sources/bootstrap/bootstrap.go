// Package bootstrap 组装书源应用服务与模块私有实现。
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"comicatlas.local/backend/internal/modules/sources/application"
	"comicatlas.local/backend/internal/modules/sources/application/ports"
	"comicatlas.local/backend/internal/modules/sources/domain"

	"comicatlas.local/backend/internal/modules/sources/internal/adapters"
	"comicatlas.local/backend/internal/modules/sources/internal/extensionstore"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
	"comicatlas.local/backend/internal/modules/sources/internal/mihon"
	"comicatlas.local/backend/internal/modules/sources/internal/rules"
)

// MihonOptions 是扩展宿主相关依赖；Host 为空表示本进程未配置宿主，扩展管理不可用。
type MihonOptions struct {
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
	catalog := extensionstore.New(options.Proxy)
	fetcher, err := mihon.NewFetcher(options.DataDirectory, options.Proxy)
	if err != nil {
		return nil, err
	}
	factory := func(extension domain.MihonExtension, source domain.MihonInstalledSource) (application.Source, error) {
		return mihon.New(options.Host, options.Refs, extension, source), nil
	}
	return application.NewExtensions(registry, options.Store, options.Host, catalog, fetcher, options.Tasks, factory), nil
}

// New 加载持久化规则并注册书源实现；JSON 规则完全由用户导入和管理。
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
	ehentai, err := adapters.NewEHentaiSource(options.Proxy, options.ImageMaxBytes, options.ImageTimeout)
	if err != nil {
		return err
	}
	return registry.Register(ehentai)
}
