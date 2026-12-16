package main

//go:generate go run xxxx/cmd/configgen -markdown ../../docs/config.md -sample ../../config/config.example.toml --title xxxx

import (
	"github.com/miaoyin/go-conf/configdoc"
)

type Config struct {
	Addr string `cfg:"addr" toml:"addr" yaml:"addr" desc:"http服务地址 ip:addr" comment:"http服务地址 ip:addr"`
}

func NewDefaultConfig() Config {
	return Config{
		Addr: "0.0.0.0:8080",
	}
}

func main() {
	var sections []configdoc.Section
	sections = append(sections, configdoc.Section{
		Name:  "http",
		Doc:   "http服务",
		Proto: NewDefaultConfig(),
	})
	configdoc.Main(toDocSections(sections), map[string]any{"http": NewDefaultConfig()})
}

func toDocSections(in []configdoc.Section) []configdoc.Section {
	out := make([]configdoc.Section, len(in))
	for i, s := range in {
		out[i] = configdoc.Section{Name: s.Name, Doc: s.Doc, Proto: s.Proto}
	}
	return out
}
