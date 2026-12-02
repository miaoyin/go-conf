package conf

import "context"

type Renderer interface {
	Render(ctx context.Context, raw []byte, vars map[string]string) ([]byte, error)
}
