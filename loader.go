package conf

import (
	"context"
	"fmt"
)

type Loader interface {
	Load(ctx context.Context, vars map[string]string, layers []*Layer) (map[string]any, error)
}

//------------------------------------------
//   默认加载器
//------------------------------------------

type defaultLoader struct {
	renderer  Renderer
	merger    Merger
}

func NewLoader(rd Renderer, mg Merger) Loader {
	return &defaultLoader{
		renderer: rd,
		merger: mg,
	}
}

func (l *defaultLoader) Load(ctx context.Context, vars map[string]string, layers []*Layer) (map[string]any, error) {
	var result map[string]any
	for _, layer := range layers {
		//1. 读取
		raw, err := layer.Source.Read(ctx)
		if err != nil {
			return nil, err
		}
		//2. 渲染
		if l.renderer != nil {
			raw, err = l.renderer.Render(ctx, raw, vars)
			if err != nil {
				return nil, err
			}
		}

		//3. 解码
		var data map[string]any
		if err = layer.Unmarshaler.Unmarshal(raw, &data); err != nil {
			return nil, fmt.Errorf("layer[%s] decode failed: %w", layer.Name, err)
		}

		//4.合并
		result, err = l.merger.Merge(result, data)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}
