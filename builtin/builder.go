package builtin

import (
    "github.com/miaoyin/go-conf"
    "github.com/miaoyin/go-conf/layer"
    "github.com/miaoyin/go-conf/merger"
    "github.com/miaoyin/go-conf/renderer"
    "github.com/miaoyin/go-conf/watcher"
)

//---------------------------------------
//   构造器
//---------------------------------------


//NewDefaultConf 默认创建
// 1. 根据文件后缀自动识别编码, 支持json,yaml,yml,toml
// 2. 支持变量替换${var}
// 3. 支持文件监控
func NewDefaultConf(paths ...string) *conf.Conf{
    layers :=make([]*conf.Layer, 0)
    for _, path := range paths {
        layers = append(layers, layer.NewFileLayer("", path))
    }
    layerSet := conf.NewLayerSet(layers...)
    cf := conf.New(
        merger.NewDefaultMerger(),
        conf.WithRenderer(renderer.NewDollarRenderer()),
        conf.WithLayerProvider(&layerSet),
        conf.WithWatcher(watcher.NewAutoWatcher(&layerSet)),
    )
    return cf
}