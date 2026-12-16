
## 功能

* 读取配置文件
* 支持编码格式 json,toml,yaml, 自定义(Unmarshaler)
* 支持变量替换${var}, 支持自定义(Renderer)
* 支持不同的数据源, 本地文件, etcd, 支持自定义(Source)
* 支持不同合并策略, 自定义(Merger)
* 支持配置监控, 本地文件,etcd,自定义(Watcher)
* 提供常用Reader接口, 包括MapReader实现
* configdoc支持配置文件生成


引用
```shell
go get github.com/miaoyin/go-conf
```


用法
```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/miaoyin/go-conf/builtin"
)

func main(){
    //1.创建
    cf := builtin.NewDefaultConf("../../tests/config.toml")
    //2.加载
    dataMap, err := cf.Load(context.Background(), nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(dataMap)

    //3.监控(可选), 防斗默认2秒
    err = cf.Watch(context.Background(), nil, func(data map[string]any) {
        fmt.Println(data)
    })
    if err != nil {
        log.Fatal(err)
    }

    time.Sleep(2*time.Minute)
}
```