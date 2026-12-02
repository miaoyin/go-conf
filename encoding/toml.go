package encoding

import (
	"github.com/miaoyin/go-conf"
	"github.com/pelletier/go-toml/v2"
)

type TomlUnmarshaler struct{}

var DefaultTomlUnmarshaler conf.Unmarshaler = NewTomlUnmarshaler()

func NewTomlUnmarshaler() *TomlUnmarshaler {
	return &TomlUnmarshaler{}
}

func (t *TomlUnmarshaler) Unmarshal(raw []byte, out any) error {
	return toml.Unmarshal(raw, out)
}

func (t *TomlUnmarshaler) Marshal(v any) ([]byte, error) {
	return toml.Marshal(v)
}

