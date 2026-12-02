package conf

import "context"

type Loader interface {
    LoadOne(ctx context.Context, key string) (map[string]any, error)
}
