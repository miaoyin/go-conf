package conf

import "context"

//Watcher 配置监听
// 1. 任何变化都是出发全量加载
// 2. 具体变化使用水平扩展
// 3. 自己计算diff,更加准确
type Watcher interface {
	Start(ctx context.Context, onChange func()) error
	Stop(ctx context.Context) error
}
