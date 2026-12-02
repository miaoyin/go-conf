package encoding

import (
	"github.com/miaoyin/go-conf"
	"gopkg.in/yaml.v3"
)

type YamlUnmarshaler struct{}

var DefaultYamlUnmarshaler conf.Unmarshaler = NewYamlUnmarshaler()

func NewYamlUnmarshaler() *YamlUnmarshaler {
	return &YamlUnmarshaler{}
}

func (y *YamlUnmarshaler) Unmarshal(raw []byte, out any) error {
	return yaml.Unmarshal(raw, out)
}

func (y *YamlUnmarshaler) Marshal(v any) ([]byte, error) {
	return yaml.Marshal(v)
}
