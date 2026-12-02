package layer

import (
	"github.com/miaoyin/go-conf"
	"github.com/miaoyin/go-conf/encoding"
)

func NewYamlLayer(name string, src conf.Source) *conf.Layer {
	return &conf.Layer{
		Name:        name,
		Source:      src,
		Unmarshaler: encoding.NewYamlUnmarshaler(),
	}
}

func NewJsonLayer(name string, src conf.Source) *conf.Layer {
	return &conf.Layer{
		Name:     name,
		Source:   src,
		Unmarshaler:  encoding.NewJsonUnmarshaler(),
	}
}

func NewTomlLayer(name string, src conf.Source) *conf.Layer {
	return &conf.Layer{
		Name:     name,
		Source:   src,
		Unmarshaler:  encoding.NewTomlUnmarshaler(),
	}
}
