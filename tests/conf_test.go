package tests

import (
    "context"
    "fmt"
    "testing"
    "time"

    "github.com/miaoyin/go-conf"
    "github.com/miaoyin/go-conf/layer"
    "github.com/miaoyin/go-conf/merger"
    "github.com/miaoyin/go-conf/renderer"
    "github.com/miaoyin/go-conf/watcher"
    "github.com/stretchr/testify/assert"
)

func TestConf_base(t *testing.T) {
    layers :=[]*conf.Layer{
        layer.NewFileLayer("123", "./config.toml"),
    }
    layerSet := conf.LayerSet(layers)
    cf := conf.New(
        merger.NewDefaultMerger(),
        conf.WithRenderer(renderer.NewDollarRenderer()),
        conf.WithLayerProvider(&layerSet),
        conf.WithWatcher(watcher.NewAutoWatcher(&layerSet)),
    )
    //读取
    data, err := cf.Load(context.Background(), nil)
    assert.NoError(t, err)
    fmt.Println(data)

    //监控
    err = cf.Watch(context.Background(), nil, func(v map[string]interface{}) {
        fmt.Println("onchange:", v)
    })
    assert.NoError(t, err)

    time.Sleep(2*time.Minute)
}