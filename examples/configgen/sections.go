package main

import (
	"autumn-kit/configreg"
	httpinserver "autumn-lgen/internal/adapters/httpin/server"
)

func allSections() []configreg.Section {
	var sections []configreg.Section
	sections = append(sections, configreg.Section{
		Name:  "http",
		Doc:   "http服务",
		Proto: httpinserver.NewDefaultConfig(),
	})
	return sections
}
