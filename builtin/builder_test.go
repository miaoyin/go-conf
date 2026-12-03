package builtin

import (
    "context"
    "fmt"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
)

func TestBuilder_base(t *testing.T) {
    cf := NewDefaultConf("../tests/config.toml")
    //加载
    dataMap, err := cf.Load(context.Background(), nil)
    assert.NoError(t, err)
    fmt.Println(dataMap)

    //监控
    err = cf.Watch(context.Background(), nil, func(data map[string]any) {
        fmt.Println(data)
    })
    assert.NoError(t, err)

    time.Sleep(2*time.Minute)
}