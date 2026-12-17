package types

import (
	"time"
)

// Time 包装 time.Time，以 RFC3339Nano 字符串表示时间。
// 注意：TOML 中会作为字符串输出，而非原生 datetime，如需原生 datetime 请直接使用 time.Time。
type Time time.Time

func (t Time) String() string {
	return time.Time(t).Format(time.RFC3339Nano)
}

func (t Time) MarshalText() ([]byte, error) {
	return []byte(time.Time(t).Format(time.RFC3339Nano)), nil
}

func (t *Time) UnmarshalText(b []byte) error {
	v, err := time.Parse(time.RFC3339Nano, string(b))
	if err != nil {
		return err
	}
	*t = Time(v)
	return nil
}

// TimeOf 将 time.Time 转为 types.Time
func TimeOf(t time.Time) Time {
	return Time(t)
}

// Std 转回标准库 time.Time
func (t Time) Std() time.Time {
	return time.Time(t)
}
