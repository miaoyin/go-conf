package conf

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

type Option func(c *Conf)

//WithLayerProvider layer提供者
func WithLayerProvider(layerProvider LayerProvider) Option {
	return func(c *Conf) {
		c.layerProvider = layerProvider
	}
}

//WithWatcher 监控
func WithWatcher(w Watcher) Option {
	return func(c *Conf) {
		c.watcher = w
	}
}

//WithRenderer 渲染器
func WithRenderer(rd Renderer) Option {
	return func(c *Conf) {
		c.renderer = rd
	}
}

//WithWatchDebounceDelay 防抖
func WithWatchDebounceDelay(delay time.Duration) Option {
	return func(c *Conf) {
		c.watchDebounceDelay = delay
	}
}

type Conf struct {
	merger  Merger
	loader   Loader
	//可追加
	layerProvider LayerProvider

	//可选
	watcher  Watcher
	renderer Renderer
	watchDebounceDelay time.Duration

	//缓存
	data atomic.Value
}

func New(merger Merger, opts ...Option) *Conf {
	c := &Conf{
		merger: merger,
		watchDebounceDelay: time.Second*2,
	}
	for _, o := range opts {
		o(c)
	}
	c.loader = NewLoader(c.merger, c.renderer)
	return c
}

func (c *Conf) Load(ctx context.Context, vars map[string]any) (map[string]any, error) {
	out, err := c.loader.Load(ctx, vars, c.layerProvider)
	if err != nil {
		return nil, err
	}
	c.data.Store(out)
	return out, nil
}

func (c *Conf) Watch(ctx context.Context, vars map[string]any, onChange func(data map[string]any)) error {
	if c.watcher == nil {
		return fmt.Errorf("watcher not set")
	}

	//避免连续多个事件
	var timer *time.Timer
	return c.watcher.Start(ctx, func() {
		if timer != nil {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
		timer = time.AfterFunc(c.watchDebounceDelay, func() {
			newData, err := c.Load(ctx, vars)
			if err != nil {
				return
			}
			onChange(newData)
		})
	})
}

func (c *Conf) Snapshot() map[string]any {
	m, _ := c.data.Load().(map[string]any)
	return m
}
