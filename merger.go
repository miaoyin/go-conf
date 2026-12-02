package conf

type Merger interface {
    Merge(base, overlay map[string]any) (map[string]any, error)
}
