package renderer

import (
	"context"
	"os"
	"regexp"
	"strings"

	"github.com/miaoyin/go-conf"
)

// varRegex 限定变量格式${xxx}
var varRegex = regexp.MustCompile(`\$\{([a-zA-Z0-9_\-]+)\}`)


type dollarRenderer struct{}

func NewDollarRenderer() conf.Renderer{
	return &dollarRenderer{}
}

func (r *dollarRenderer) Render(_ context.Context, raw []byte, vars map[string]string) ([]byte, error){
	//转为小写
	lowerVars := make(map[string]string)
	for k, v := range vars {
		lowerVars[strings.ToLower(k)] = v
	}
	converted := varRegex.ReplaceAllStringFunc(string(raw), func(m string) string {
		sub := varRegex.FindStringSubmatch(m)
		if len(sub) < 2 {
			return m
		}
		rawKey := sub[1]
		normKey := strings.ToLower(rawKey)
		if v, ok := lowerVars[normKey]; ok{
			return v
		}

		//原始key
		if v := os.Getenv(rawKey); v != "" {
			return v
		}
		//大写
		if v := os.Getenv(strings.ToUpper(normKey)); v != "" {
			return v
		}
		//原样返回
		return m
	})
	return []byte(converted), nil
}
