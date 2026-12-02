package conf

import "time"

// ConfigReader 读接口, 使用者
type ConfigReader interface {
    IsSet(key string) bool
    GetString(key string, def ...string) string
    GetInt(key string, def ...int) int
    GetBool(key string, def ...bool) bool
    GetFloat64(key string, def ...float64) float64
    AllSettings() map[string]any
    Unmarshal(key string, raw any) error
}

//----------------------------------------
//  热更新
//----------------------------------------

//Snapshot 配置更新快照
type Snapshot struct {
    Version      uint64
    TS           time.Time
    Reader       ConfigReader
}

//Refreshable 可刷新组件
//配置更新
type Refreshable interface {
    Refresh(snap *Snapshot) error
}
