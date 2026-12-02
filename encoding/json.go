package encoding

import (
	"encoding/json"

	"github.com/miaoyin/go-conf"
)

type JsonUnmarshaler struct{}

var DefaultJsonUnmarshaler conf.Unmarshaler = NewJsonUnmarshaler()

func NewJsonUnmarshaler() *JsonUnmarshaler { return &JsonUnmarshaler{} }

func (j *JsonUnmarshaler) Unmarshal(raw []byte, out any) error {
	return json.Unmarshal(raw, out)
}

func (j *JsonUnmarshaler) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
