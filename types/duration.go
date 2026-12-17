package types

import (
	"time"
)

// Duration 包装 time.Duration，在 TOML/YAML/JSON 等配置中以 "5s" 这样的字符串表示。
type Duration time.Duration

func (d Duration) String() string {
	return time.Duration(d).String()
}

func (d Duration) MarshalText() ([]byte, error) {
	return []byte(time.Duration(d).String()), nil
}

func (d *Duration) UnmarshalText(b []byte) error {
	v, err := time.ParseDuration(string(b))
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

// DurationOf 将 time.Duration 转为 types.Duration
func DurationOf(d time.Duration) Duration {
	return Duration(d)
}

// Std 转回标准库 time.Duration
func (d Duration) Std() time.Duration {
	return time.Duration(d)
}
