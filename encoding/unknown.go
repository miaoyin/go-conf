package encoding

import (
    "errors"

    "github.com/miaoyin/go-conf"
)

var ErrUnknownUnmarshaler = errors.New("unknown unmarshaler")

type UnknownUnmarshaler struct {}

var DefaultUnknownUnmarshaler conf.Unmarshaler = NewUnknownUnmarshaler()

func NewUnknownUnmarshaler() *TomlUnmarshaler {
    return &TomlUnmarshaler{}
}

func (t *UnknownUnmarshaler) Unmarshal(raw []byte, out any) error {
    return ErrUnknownUnmarshaler
}

func (t *UnknownUnmarshaler) Marshal(v any) ([]byte, error) {
    return nil, ErrUnknownUnmarshaler
}
