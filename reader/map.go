package reader

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/knadh/koanf/maps"
	"github.com/miaoyin/go-conf"
)

type MapReader struct {
	data map[string]any
}

var _ conf.ConfigReader = (*MapReader)(nil)

func NewMapReader(data map[string]any) *MapReader {
	return &MapReader{
		data: maps.Copy(data),
	}
}

func (mr *MapReader) getVal(key string) any{
	return maps.Search(mr.data, strings.Split(key, "."))
}

func (mr *MapReader) IsSet(key string) bool {
	v := mr.getVal(key)
	return v!=nil
}

func (mr *MapReader) GetString(key string) string {
	v := mr.getVal(key)
	if v==nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

func (mr *MapReader) GetInt(key string) int {
	v := mr.getVal(key)
	if v ==nil {
		return 0
	}
	switch tv := v.(type) {
	case int:
		return tv
	case int64:
		return int(tv)
	case float64:
		return int(tv)
	}
	return 0
}

func (mr *MapReader) GetBool(key string) bool {
	v := mr.getVal(key)
	if v==nil {
		return false
	}
	b, ok := v.(bool)
	if !ok {
		return false
	}
	return b
}

func (mr *MapReader) GetFloat64(key string) float64 {
	v := mr.getVal(key)
	if v==nil{
		return 0
	}
	switch tv := v.(type) {
	case float64:
		return tv
	case int:
		return float64(tv)
	case int64:
		return float64(tv)
	}
	return 0
}

func (mr *MapReader) AllSettings() map[string]any {
	return maps.Copy(mr.data)
}

func (mr *MapReader) Unmarshal(key string, raw any) error {
	var sub any
	if key == "" {
		sub = mr.data
	} else {
		sub = mr.getVal(key)
		if sub==nil {
			return fmt.Errorf("config key %q not found", key)
		}
	}
	b, err := json.Marshal(sub)
	if err != nil {
		return fmt.Errorf("marshal sub config: %w", err)
	}
	if err := json.Unmarshal(b, raw); err != nil {
		return fmt.Errorf("unmarshal to target: %w", err)
	}
	return nil
}
