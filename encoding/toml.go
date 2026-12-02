package encoding

import (
	"github.com/pelletier/go-toml/v2"
)

type TomlUnmarshaler struct{}

func NewTomlUnmarshaler() *TomlUnmarshaler {
	return &TomlUnmarshaler{}
}

func (t *TomlUnmarshaler) Unmarshal(raw []byte, out *map[string]any) error {
	return toml.Unmarshal(raw, out)
}

func (t *TomlUnmarshaler) Marshal(v any) ([]byte, error) {
	return toml.Marshal(v)
}

