package conf

type Renderer interface {
    GetString(key string) string
}

type WrapRenderFunc func(key string) string

func (f WrapRenderFunc) GetString(key string) string {
    return f(key)
}
