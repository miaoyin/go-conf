package conf

type Unmarshaler interface {
	Unmarshal(raw []byte, out any) error
}
