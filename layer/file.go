package layer

import (
	"path/filepath"

	"github.com/miaoyin/go-conf"
	"github.com/miaoyin/go-conf/encoding"
	"github.com/miaoyin/go-conf/source"
)

func NewFileLayer(name, path string) *conf.Layer {
	return &conf.Layer{
		Name: name,
		Source: source.NewFileSource(path),
		Unmarshaler: encoding.NewUnmarshaler(filepath.Ext(path)),
	}
}
