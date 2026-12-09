package conf

import "context"

//Unmarshaler 解析配置文件
type Unmarshaler interface {
    Unmarshal(raw []byte, out any) error
}

//Merger 配置合并
type Merger interface {
    Merge(base, overlay map[string]any) (map[string]any, error)
}

//Watcher 配置监听
// 1. 任何变化都是出发全量加载
// 2. 具体变化使用水平扩展
// 3. 自己计算diff,更加准确
type Watcher interface {
    Start(ctx context.Context, onChange func()) error
    Stop(ctx context.Context) error
}
