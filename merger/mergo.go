package merger

import (
    "dario.cat/mergo"
    "github.com/miaoyin/go-conf"
)

type defaultMerger struct{}

func NewDefaultMerger() conf.Merger{
    return &defaultMerger{}
}

func (d *defaultMerger) Merge(base, overlay map[string]any) (map[string]any, error) {
    opts := []func(*mergo.Config){
        mergo.WithOverride,
    }
    final := make(map[string]any)
    //并入base
    if err := mergo.Merge(&final, base, opts...);err != nil {
        return nil, err
    }
    //并入overlay
    if err := mergo.Merge(&final, overlay, opts...);err != nil {
        return nil, err
    }
    return final, nil
}