package conf

import (
	"context"
	"fmt"
)

type Loader interface {
	Load(ctx context.Context, vars map[string]any, layerProvider LayerProvider) (map[string]any, error)
}

//------------------------------------------
//   默认加载器
//------------------------------------------

type defaultLoader struct {
	merger    Merger
	//可选
	renderer  Renderer
}

func NewLoader(mg Merger, rd Renderer) Loader {
	return &defaultLoader{
		renderer: rd,
		merger: mg,
	}
}

func (l *defaultLoader) Load(ctx context.Context, vars map[string]any, layerProvider LayerProvider) (map[string]any, error) {
	var result map[string]any
	for _, layer := range layerProvider.Layers() {
		//校验
		if err := layer.Validate(); err!=nil{
			return nil, err
		}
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
			return nil, fmt.Errorf("layer %s unmarshal failed: %w", layer.Name, err)
		}

		//4.合并
		result, err = l.merger.Merge(result, data)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}
