package renderer

import (
    "os"
    "regexp"
    "strings"

    "github.com/miaoyin/go-conf"
)

//-------------------------------------------------
//   工具函数
//-------------------------------------------------

// varRegex 限定变量格式${xxx}
var varRegex = regexp.MustCompile(`\$\{([a-zA-Z0-9_\-]+)\}`)


func Render(content string, rd conf.Renderer) string{
    return varRegex.ReplaceAllStringFunc(content, func(m string) string {
        sub := varRegex.FindStringSubmatch(m)
        if len(sub) < 2 {
            return m
        }
        rawKey := sub[1]
        normKey := strings.ToLower(rawKey)
        if v := rd.GetString(normKey); v != "" {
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
}