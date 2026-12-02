package conf

import (
	"context"
	"fmt"
	"time"
)

// ConfigReader 读接口, 使用者
type ConfigReader interface {
    IsSet(key string) bool
    GetString(key string, def ...string) string
    GetInt(key string, def ...int) int
    GetBool(key string, def ...bool) bool
    GetFloat64(key string, def ...float64) float64
    AllSettings() map[string]any
    Unmarshal(key string, raw any) error
}

//----------------------------------------
//  热更新
//----------------------------------------

//Snapshot 配置更新快照
type Snapshot struct {
    Version      uint64
    TS           time.Time
    Reader       ConfigReader
}

//Refreshable 可刷新组件
//配置更新
type Refreshable interface {
    Refresh(snap *Snapshot) error
}


type Option func(c *Conf)

func WithLayer(l *Layer) Option {
	return func(c *Conf) {
		c.layers = append(c.layers, l)
	}
}

func WithWatcher(w Watcher) Option {
	return func(c *Conf) {
		c.watcher = w
	}
}

type Conf struct {
	merger  Merger
	renderer Renderer
	loader   Loader
	//可追加
	layers   []*Layer

	//可选
	watcher  Watcher
}

func New(merger Merger, renderer Renderer, opts ...Option) *Conf {
	c := &Conf{
		merger: merger,
		renderer: renderer,
	}
	for _, o := range opts {
		o(c)
	}

	// 构造内部loader
	c.loader = NewLoader(c.renderer, c.merger)
	return c
}

func (c *Conf) Load(ctx context.Context, vars map[string]string) (map[string]any, error) {
	return c.loader.Load(ctx, vars, c.layers)
}

func (c *Conf) Watch(ctx context.Context, vars map[string]any, onChange func(data map[string]any)) error {
	if c.watcher == nil {
		return fmt.Errorf("watcher not set")
	}

	//return c.watcher.Start(ctx, func() {
	//	newData, err := c.Load(ctx, vars)
	//	if err != nil {
	//		// 这里可以日志告警，旧配置保留，不替换
	//		return
	//	}
	//	onChange(newData)
	//})
	return nil
}