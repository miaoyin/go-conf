package conf

import (
	"context"
	"os"
	"strings"
)

// Renderer 渲染器
// 支持环境变量两种方式
//  1.vars中包含
//  2.实现者中读取
type Renderer interface {
	Render(ctx context.Context, raw []byte, vars map[string]any) ([]byte, error)
}

//----------------------------------------
//  帮助函数
//----------------------------------------

//StringVars 类型转换
func StringVars(m map[string]string) map[string]any {
	res := make(map[string]any, len(m))
	for k, v := range m {
		res[k] = v
	}
	return res
}

//EnvVars 获取所有环境变量
func EnvVars() map[string]any {
	m := make(map[string]any)
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			m[parts[0]] = parts[1]
		}
	}
	return m
}

//EnvWhiteList 环境变量,白名单
func EnvWhiteList(keys ...string) map[string]any {
	m := make(map[string]any, len(keys))
	for _, k := range keys {
		if v, ok := os.LookupEnv(k); ok {
			m[k] = v
		}
	}
	return m
}

//EnvPrefix 带前缀的变量
func EnvPrefix(prefix string) map[string]any {
	m := make(map[string]any)
	for _, e := range os.Environ() {
		if prefix!="" && !strings.HasPrefix(e, prefix) {
			continue
		}
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			m[parts[0]] = parts[1]
		}
	}
	return m
}
