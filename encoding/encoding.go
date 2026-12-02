package encoding

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// viper: support map, not support list
// encoding: support map, list

// Unmarshal 解析
// ext后缀
func Unmarshal(ext string, src []byte, v any) error {
	ext = strings.TrimLeft(ext, ".")
	switch ext {
	case "yaml", "yml":
		return yaml.Unmarshal(src, v)
	case "json":
		return json.Unmarshal(src, v)
	case "toml":
		return toml.Unmarshal(src, v)
	default:
		return fmt.Errorf("unknown extension: %s", ext)
	}
}

func Marshal(ext string, v any) ([]byte, error) {
	ext = strings.TrimLeft(ext, ".")
	switch ext {
	case "yaml", "yml":
		return yaml.Marshal(v)
	case "json":
		return json.Marshal(v)
	case "toml":
		return toml.Marshal(v)
	default:
		return nil, fmt.Errorf("unknown extension: %s", ext)
	}
}

func MarshalIndent(ext string, v any) ([]byte, error) {
	ext = strings.TrimLeft(ext, ".")
	switch ext {
	case "yaml", "yml":
		return yaml.Marshal(v)
	case "json":
		return json.MarshalIndent(v, "", "    ")
	case "toml":
		return toml.Marshal(v)
	default:
		return nil, fmt.Errorf("unknown extension: %s", ext)
	}
}
