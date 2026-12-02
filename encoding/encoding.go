package encoding

import (
	"strings"

	"github.com/miaoyin/go-conf"
)

func NewUnmarshaler(ext string) conf.Unmarshaler{
	ext = strings.TrimLeft(ext, ".")
	switch ext {
	case ".yaml", ".yml":
		return NewYamlUnmarshaler()
	case "json":
		return NewJsonUnmarshaler()
	case "toml":
		return NewTomlUnmarshaler()
	default:
		return NewUnknownUnmarshaler()
	}
}
