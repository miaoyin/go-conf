package conf

import (
	"context"
)

//Source 数据源
// 不要加key, 否则就是driver
type Source interface {
    Read(ctx context.Context) ([]byte, error)
}

//---------------------------------------
//  是否支持监控
//---------------------------------------

type ResourceKind string

const (
	ResourceKindFile   ResourceKind = "file"
	ResourceKindEtcd   ResourceKind = "etcd"
)

type WatchResource struct {
	Kind ResourceKind
	ID   string // file=path，etcd=/conf/app
}

//SourceWatchable 表示支持Watch
// 仅仅返回资源信息, 不做任何事情, 适合文件Watch
type SourceWatchable interface {
	WatchResource() WatchResource
}

//WatchSubscriber 订阅接口
// 订阅etcd
type WatchSubscriber interface {
	Subscribe(ctx context.Context, onChange func()) (unsubscribe func(), err error)
}
