package encoding

import (
	"fmt"
	"strings"

	"github.com/miaoyin/go-conf"
)

func NewUnmarshaler(ext string) (conf.Unmarshaler, error){
	ext = strings.TrimLeft(ext, ".")
	switch ext {
	case ".yaml", ".yml":
		return NewYamlUnmarshaler(), nil
	case "json":
		return NewJsonUnmarshaler(), nil
	case "toml":
		return NewTomlUnmarshaler(), nil
	default:
		return nil, fmt.Errorf("unknown extension: %s", ext)
	}
}
