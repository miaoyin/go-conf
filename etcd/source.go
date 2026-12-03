package etcd

import (
    "context"
    "errors"

    "github.com/miaoyin/go-conf"
    clientv3 "go.etcd.io/etcd/client/v3"
)

var ErrKeyNotFound = errors.New("key not found")

var _ conf.Source = (*Source)(nil)
var _ conf.SourceWatchable = (*Source)(nil)
var _ conf.WatchSubscriber = (*Source)(nil)

type SourceOption func(*Source)

//WithAllowMissing 允许不存在
func WithAllowMissing(allowMissing bool) SourceOption {
    return func(s *Source) {
        s.allowMissing = allowMissing
    }
}

type Source struct {
    key    string
    client *clientv3.Client
    allowMissing  bool
}

func NewEtcdSource(client *clientv3.Client, key string, opts ...SourceOption) *Source {
    s := &Source{client: client, key: key}
    for _, opt := range opts {
        opt(s)
    }
    return s
}

func (s *Source) ResourceID() string{
    return s.key
}

func (s *Source) Read(ctx context.Context) ([]byte, error) {
    val, err := s.read(ctx)
    if err != nil {
        //允许错误
        if s.allowMissing{
            return []byte{}, nil
        }
        return nil, err
    }
    return val, nil
}

func (s *Source) read(ctx context.Context) ([]byte, error) {
    resp, err := s.client.Get(ctx, s.key)
    if err != nil {
        return nil, err
    }
    if len(resp.Kvs) > 0 {
        return resp.Kvs[0].Value, nil
    }
    return nil, ErrKeyNotFound
}

func (s *Source) WatchResource() conf.WatchResource {
	return conf.WatchResource{
		Kind: conf.ResourceKindEtcd,
		ID:   s.key,
	}
}

func (s *Source) Subscribe(ctx context.Context, onChange func()) (unsubscribe func(), err error){
    watchCtx, watchCancel := context.WithCancel(context.Background())
    wc := s.client.Watch(watchCtx, s.key)
    go func() {
        for resp := range wc {
            if resp.Err() != nil {
                return
            }
            onChange()
        }
    }()
    return func() { watchCancel()}, nil
}
