package reader

import (
    "fmt"
    "sync/atomic"

    "github.com/miaoyin/go-conf"
)

var _ conf.ConfigReader = (*Holder)(nil)

type Holder struct {
    reader atomic.Value
}

func NewHolder(initReader conf.ConfigReader) *Holder {
    h := &Holder{}
    h.reader.Store(initReader)
    return h
}

//Swap 替换
func (h *Holder) Swap(newVal conf.ConfigReader) conf.ConfigReader {
    old := h.reader.Swap(newVal)
    v, _ :=old.(conf.ConfigReader)
    return v
}

func (h *Holder) Snap() conf.ConfigReader {
    v, _ := h.reader.Load().(conf.ConfigReader)
    return v
}


func (h *Holder) IsSet(key string) bool {
    snap := h.Snap()
    if snap == nil {
        return false
    }
    return snap.IsSet(key)
}

func (h *Holder) GetString(key string) string {
    snap := h.Snap()
    if snap == nil {
        return ""
    }
    return snap.GetString(key)
}

func (h *Holder) GetInt(key string) int {
    snap := h.Snap()
    if snap == nil {
        return 0
    }
    return snap.GetInt(key)
}

func (h *Holder) GetBool(key string) bool {
    snap := h.Snap()
    if snap == nil {
        return false
    }
    return snap.GetBool(key)
}

func (h *Holder) GetFloat64(key string) float64 {
    snap := h.Snap()
    if snap == nil {
        return 0
    }
    return snap.GetFloat64(key)
}

func (h *Holder) AllSettings() map[string]any {
    snap := h.Snap()
    if snap == nil {
        return nil
    }
    return snap.AllSettings()
}

func (h *Holder) Unmarshal(key string, v any) error {
    snap := h.Snap()
    if snap == nil {
        return fmt.Errorf("holder snap is nil")
    }
    return snap.Unmarshal(key, v)
}
