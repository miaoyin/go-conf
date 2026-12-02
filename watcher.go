package conf

import "context"

//Watcher 配置监听
type Watcher interface {
    WatchOne(ctx context.Context, layerName, key string) <-chan ResourceEvent
}

type ResourceEvent struct {
    SourceLayer  string // base / remote / runtime
    ResourceID   string // 文件路径 / etcd key / badger key
    Data         []byte
    Error        error
}