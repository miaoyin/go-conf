package encoding

import (
	"gopkg.in/yaml.v3"
)

type YamlUnmarshaler struct{}

func NewYamlUnmarshaler() *YamlUnmarshaler {
	return &YamlUnmarshaler{}
}

func (y *YamlUnmarshaler) Unmarshal(raw []byte, out *map[string]any) error {
	return yaml.Unmarshal(raw, out)
}

func (y *YamlUnmarshaler) Marshal(v any) ([]byte, error) {
	return yaml.Marshal(v)
}
