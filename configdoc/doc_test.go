package configdoc

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/miaoyin/go-conf/types"
	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestDoc_base(t *testing.T) {
	tmp := struct {
		Addr string `cfg:"addr" default:"0.0.0.0:8080" desc:"http服务地址"`
	}{}
	var sections []Section
	sections = append(sections, Section{Name: "http", Doc: "http服务", Proto: tmp})
	opts := Options{
		Title:    "测试服务",
		Markdown: "config.md",
		Sample:   "config.example.yaml",
	}
	b := RenderMarkdown(sections, opts.Title)
	fmt.Println(b)
}

// TestReader_toml 生成toml
func TestReader_toml(t *testing.T) {
	type cfg struct {
		Addr string `cfg:"addr" toml:"addr" desc:"http服务地址" comment:"http服务地址"`
	}
	sample := map[string]any{"http": cfg{Addr: "0.0.0.0:8080"}}
	text, err := RenderTOML(sample, "测试服务")
	assert.NoError(t, err)
	fmt.Println(text)
}

// TestReader_tomlTags toml/comment 标签优先于 cfg/desc
func TestReader_tomlTags(t *testing.T) {
	type cfg struct {
		Addr string `cfg:"old_addr" toml:"addr" desc:"旧说明" comment:"http服务地址"`
	}
	sample := map[string]any{"http": cfg{Addr: "0.0.0.0:8080"}}
	text, err := RenderTOML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, text, `addr = '0.0.0.0:8080'`)
	assert.Contains(t, text, "# http服务地址")
	assert.NotContains(t, text, "old_addr")
	var tv map[string]any
	require.NoError(t, toml.Unmarshal([]byte(text), &tv))
}

// TestDoc_customTimeTypes 使用 types.Duration / types.Time
func TestDoc_customTimeTypes(t *testing.T) {
	type cfg struct {
		Timeout types.Duration `cfg:"timeout" toml:"timeout" default:"5s" desc:"超时" comment:"超时"`
		Idle    types.Duration `cfg:"idle" toml:"idle" default:"5s" desc:"空闲超时" comment:"空闲超时"`
		Start   types.Time     `cfg:"start" toml:"start" desc:"开始时间" comment:"开始时间"`
	}
	val := cfg{
		Timeout: types.DurationOf(3 * time.Second),
		Idle:    types.DurationOf(5 * time.Second),
		Start:   types.TimeOf(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
	}
	sections := []Section{{Name: "http", Doc: "http服务", Proto: val}}

	md := RenderMarkdown(sections, "测试服务")
	assert.Contains(t, md, "`http.timeout` | duration |")
	assert.Contains(t, md, "`http.start` | time |")

	sample := map[string]any{"http": val}
	y, err := RenderYAML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, y, `timeout: "3s"`)
	assert.Contains(t, y, `idle: "5s"`)
	assert.Contains(t, y, `start: "2026-01-02T03:04:05Z"`)
	var yv map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(y), &yv))

	tl, err := RenderTOML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, tl, "3s")
	assert.Contains(t, tl, "5s")
	assert.Contains(t, tl, "2026-01-02T03:04:05Z")
	var tv map[string]any
	require.NoError(t, toml.Unmarshal([]byte(tl), &tv))
}

func TestRenderSample_map(t *testing.T) {
	data := map[string]any{
		"app": map[string]any{
			"name": "demo",
			"port": 8080,
			"tags": []string{"a", "b"},
		},
	}
	tl, err := RenderTOML(data, "测试服务")
	require.NoError(t, err)
	var tv map[string]any
	require.NoError(t, toml.Unmarshal([]byte(tl), &tv))

	y, err := RenderYAML(data, "测试服务")
	require.NoError(t, err)
	var yv map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(y), &yv))
}

func TestDoc_embeddedStruct(t *testing.T) {
	type Base struct {
		Host string `cfg:"host" toml:"host" yaml:"host" desc:"主机"`
	}
	type Config struct {
		Base
		Port int `cfg:"port" toml:"port" yaml:"port" desc:"端口"`
	}
	val := Config{Base: Base{Host: "localhost"}, Port: 8080}

	md := RenderMarkdown([]Section{{Name: "app", Proto: val}}, "测试服务")
	assert.Contains(t, md, "`app.host`")
	assert.NotContains(t, md, "app.base")

	sample := map[string]any{"app": val}
	y, err := RenderYAML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, y, `host: "localhost"`)
	assert.NotContains(t, y, "base:")

	tl, err := RenderTOML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, tl, "host = 'localhost'")
	assert.NotContains(t, tl, "[app.base]")
}

func TestDoc_nilPointerField(t *testing.T) {
	type Sub struct {
		Name string `cfg:"name" desc:"名称"`
	}
	type Config struct {
		Sub *Sub `cfg:"sub"`
	}
	md := RenderMarkdown([]Section{{Name: "app", Proto: Config{}}}, "测试服务")
	assert.Contains(t, md, "`app.sub.name`")
}

func TestDoc_sliceOfStruct(t *testing.T) {
	type Item struct {
		Name string `cfg:"name" toml:"name" default:"foo" desc:"名称" comment:"名称"`
	}
	type Route struct {
		Path  string `cfg:"path" toml:"path" default:"/" desc:"路径" comment:"路径"`
		Items []Item `cfg:"items" toml:"items"`
	}
	type Config struct {
		Addr   string   `cfg:"addr" toml:"addr" default:"0.0.0.0:8080"`
		Routes []Route  `cfg:"routes" toml:"routes" desc:"路由列表" comment:"路由列表"`
		Ptrs   []*Route `cfg:"ptrs" toml:"ptrs"`
	}

	val := Config{
		Addr: "0.0.0.0:8080",
		Routes: []Route{
			{Path: "/a", Items: []Item{{Name: "x"}}},
			{Path: "/b"},
			{Path: "/c"},
		},
		Ptrs: []*Route{{Path: "/p"}},
	}
	sections := []Section{{Name: "http", Doc: "http服务", Proto: val}}
	sample := map[string]any{"http": val}

	md := RenderMarkdown(sections, "测试服务")
	assert.Contains(t, md, "`http.routes` | []struct |")
	assert.Contains(t, md, `"/a"`)
	assert.Contains(t, md, "`http.routes[].path` | string |")
	assert.Contains(t, md, "`http.routes[].items[].name` | string |")
	assert.Contains(t, md, "`http.ptrs[].path` | string |")

	y, err := RenderYAML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, y, "routes:")
	assert.Contains(t, y, "path: \"/p\"")
	var yv map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(y), &yv))
	http, ok := yv["http"].(map[string]any)
	require.True(t, ok)
	routes, ok := http["routes"].([]any)
	require.True(t, ok)
	require.Len(t, routes, 3)
	route, ok := routes[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "/a", route["path"])
	items, ok := route["items"].([]any)
	require.True(t, ok)
	require.Len(t, items, 1)
	assert.Equal(t, "x", items[0].(map[string]any)["name"])

	tl, err := RenderTOML(sample, "测试服务")
	require.NoError(t, err)
	assert.Contains(t, tl, "# 路由列表")
	assert.Contains(t, tl, "# 路径")
	assert.Equal(t, 3, strings.Count(tl, "[[http.routes]]"))
	assert.Contains(t, tl, "[[http.routes.items]]")
	assert.Contains(t, tl, "[[http.ptrs]]")
	var tv map[string]any
	require.NoError(t, toml.Unmarshal([]byte(tl), &tv))
}
