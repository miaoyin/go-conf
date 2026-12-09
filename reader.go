package conf

import (
	"errors"
	"time"
)

// ConfigReader 读接口, 使用者
type ConfigReader interface {
	IsSet(key string) bool
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
	GetAny(key string) interface{}
	AllSettings() map[string]any
	Unmarshal(key string, v any) error
}

type ReaderFactory func(m map[string]any) ConfigReader


//----------------------------------------
//  热更新
//----------------------------------------

var ErrRefreshIgnored = errors.New("refresh ignored")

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

//----------------------------------------
//  帮助函数
//----------------------------------------

func IsRefreshable(c any) bool {
	_, ok := c.(Refreshable)
	return ok
}

func SafeRefresh(snap *Snapshot, c any) error {
	if rf, ok := c.(Refreshable); ok {
		return rf.Refresh(snap)
	}
	return nil
}
