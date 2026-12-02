package watcher

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/miaoyin/go-conf"
)

//AutoWatcher 多个layer监听
type AutoWatcher struct {
	provider conf.LayerProvider
	fsWatcher *fsnotify.Watcher
	routeMap map[string]func()
	unsubList []func()
}

func NewAutoWatcher(provider conf.LayerProvider) conf.Watcher {
	return &AutoWatcher{
		provider: provider,
		routeMap: make(map[string]func()),
	}
}

func (a *AutoWatcher) Start(ctx context.Context, globalOnChange func()) error  {
	fsW, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	a.fsWatcher = fsW

	for _, layer := range a.provider.Layers() {
		src := layer.Source
		watcher, ok := src.(conf.SourceWatchable)
		if !ok {
			continue
		}
		res := watcher.WatchResource()

		switch res.Kind{
		case conf.ResourceKindFile:
			id := normalizePath(res.ID)
			if _, ok := a.routeMap[id];ok{
				continue
			}
			if err = a.fsWatcher.Add(id);err != nil {
				return err
			}
			a.routeMap[id] = globalOnChange
		case conf.ResourceKindEtcd:
			sub, ok := src.(conf.WatchSubscriber)
			if !ok {
				continue
			}
			unsub, err := sub.Subscribe(ctx, globalOnChange)
			if err != nil {
				return err
			}
			a.unsubList = append(a.unsubList, unsub)
		default:
			return fmt.Errorf("unsupported resource kind: %v", res.Kind)
		}
	}
	go a.loop(ctx)
	return nil
}

func (a *AutoWatcher) loop(ctx context.Context) {
	defer a.fsWatcher.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case evt, ok := <-a.fsWatcher.Events:
			if !ok {
				return
			}
			if evt.Has(fsnotify.Write) || evt.Has(fsnotify.Create) {
				evtName := normalizePath(evt.Name)
				cb, ok := a.routeMap[evtName]
				if !ok{
					continue
				}
				cb()
			}
		case _, ok := <-a.fsWatcher.Errors:
			if !ok {
				return
			}
		}
	}
}

func (a *AutoWatcher) Stop(ctx context.Context) error {
	if a.fsWatcher != nil {
		return a.fsWatcher.Close()
	}

	for _, unsub := range a.unsubList {
		unsub()
	}
	return nil
}

func normalizePath(path string) string {
	return filepath.ToSlash(filepath.Clean(path))
}
