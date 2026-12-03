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