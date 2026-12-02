package conf

type Layer struct {
	Name      string
	Source    Source
	Unmarshaler Unmarshaler
}
