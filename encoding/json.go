package encoding

import (
	"encoding/json"
)

type JsonUnmarshaler struct{}

func NewJsonUnmarshaler() *JsonUnmarshaler { return &JsonUnmarshaler{} }

func (j *JsonUnmarshaler) Unmarshal(raw []byte, out *map[string]any) error {
	return json.Unmarshal(raw, out)
}

func (j *JsonUnmarshaler) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
