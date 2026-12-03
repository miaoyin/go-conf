package etcd

import (
    "path/filepath"

    "github.com/miaoyin/go-conf"
    "github.com/miaoyin/go-conf/encoding"
    clientv3 "go.etcd.io/etcd/client/v3"
)

func NewEtcdLayer(name, key string, client *clientv3.Client) *conf.Layer {
    return &conf.Layer{
        Name: name,
        Source: NewEtcdSource(client, key),
        Unmarshaler: encoding.NewUnmarshaler(filepath.Ext(key)),
    }
}
