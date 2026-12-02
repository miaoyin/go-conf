package conf

type Unmarshaler interface {
	Unmarshal(raw []byte, out *map[string]any) error
}
