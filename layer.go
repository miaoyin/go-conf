package conf

import "fmt"

type Layer struct {
	Name      string
	//数据源, 扩展能力放到Source层
	Source    Source
	Unmarshaler Unmarshaler
}

//Validate 校验
func (l *Layer) Validate() error {
	if l.Source==nil{
		return fmt.Errorf("layer %s source is nil", l)
	}
	if l.Unmarshaler==nil{
		return fmt.Errorf("layer %s unmarshaler is nil", l)
	}
	return nil
}

//LayerProvider 避免多次持有layers
type LayerProvider interface {
	Layers() []*Layer
}

type LayerSet []*Layer

func NewLayerSet(layers ...*Layer) LayerSet {
	return layers
}

func (ls *LayerSet) Layers() []*Layer{
	src := *ls
	dst := make([]*Layer, len(src))
	copy(dst, src)
	return dst
}
