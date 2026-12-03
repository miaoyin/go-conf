package etcd

import (
    "context"
    "fmt"
    "testing"
    "time"

    "github.com/miaoyin/go-conf"
    "github.com/miaoyin/go-conf/merger"
    "github.com/miaoyin/go-conf/renderer"
    "github.com/miaoyin/go-conf/watcher"
    "github.com/stretchr/testify/assert"
    clientv3 "go.etcd.io/etcd/client/v3"
)

func TestEtcd_conf(t *testing.T) {
    endpoints := []string{
        "127.0.0.1:2379",
    }
    client, err := clientv3.NewFromURLs(endpoints)
    assert.NoError(t, err)

    layerSet := conf.NewLayerSet(
        NewEtcdLayer("", "/app/config/config.toml", client),
    )
    cf := conf.New(
        merger.NewDefaultMerger(),
        conf.WithRenderer(renderer.NewDollarRenderer()),
        conf.WithLayerProvider(&layerSet),
        conf.WithWatcher(watcher.NewAutoWatcher(&layerSet)),
    )
    dataMap, err := cf.Load(context.Background(), nil)
    assert.NoError(t, err)
    fmt.Println(dataMap)

    err = cf.Watch(context.Background(), nil, func(data map[string]any) {
        fmt.Println(data)
    })
    assert.NoError(t, err)
    time.Sleep(1 * time.Minute)
}