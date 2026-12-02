package watcher

import (
	"context"
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/miaoyin/go-conf"
)

//fileWatcher 文件监控样例
// 适合单个配置文件
type fileWatcher struct{
	path string
    fsw *fsnotify.Watcher
	cb   func()
}

func NewFileWatcher(path string) conf.Watcher {
    return &fileWatcher{path: path}
}

func (f *fileWatcher) Start(ctx context.Context, onChange func()) error{
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	f.fsw = fsw
	f.cb = onChange
	if err = fsw.Add(f.path); err != nil {
		_ = fsw.Close()
		return fmt.Errorf("watch add %s failed: %w", f.path, err)
	}

    go func() {
        defer fsw.Close()

		for{
			select {
			case <-ctx.Done():
				return
			case _, ok := <- fsw.Errors:
				if !ok {
					return
				}
			case evt, ok := <-fsw.Events:
				if !ok {
					return
				}
				if evt.Has(fsnotify.Write) || evt.Has(fsnotify.Create) || evt.Has(fsnotify.Rename) {
					f.cb()
				}
			}
		}
    }()
    return nil
}

func (f *fileWatcher) Stop(ctx context.Context) error {
	if f.fsw != nil {
		return f.fsw.Close()
	}
	return nil
}