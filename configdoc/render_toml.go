package configdoc

import (
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

//----------------------------------------
//  展示为toml
//----------------------------------------

// RenderTOML 渲染toml样例
// data 可以是 map[string]any、struct 或其指针，值（默认值/占位）由调用方准备；
// 字段名/注释来自 toml/comment 标签
func RenderTOML(data any, title string) (string, error) {
	if data == nil {
		return "", fmt.Errorf("nil sample")
	}
	out, err := toml.Marshal(data)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s（自动生成，请勿手工修改）\n\n", title)
	b.Write(out)
	return b.String(), nil
}
