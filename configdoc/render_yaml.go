package configdoc

import (
	"encoding"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//----------------------------------------
//  展示为yaml
//----------------------------------------

// RenderYAML 渲染yaml样例
// data 可以是 map[string]any、struct 或其指针，值（默认值/占位）由调用方准备；
// 构建 yaml.Node 树，由 yaml.v3 负责缩进、转义与格式，字段名/注释来自 yaml/desc/comment 标签
func RenderYAML(data any, title string) (string, error) {
	if data == nil {
		return "", fmt.Errorf("nil sample")
	}
	out, err := yaml.Marshal(yamlNode(reflect.ValueOf(data)))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## %s \n", title)
	b.Write(out)
	return b.String(), nil
}

func yamlNode(v reflect.Value) *yaml.Node {
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return yamlNull()
		}
		v = v.Elem()
	}
	if !v.IsValid() {
		return yamlNull()
	}
	if v.CanInterface() {
		if tm, ok := v.Interface().(encoding.TextMarshaler); ok {
			if b, err := tm.MarshalText(); err == nil {
				return yamlString(string(b))
			}
		}
	}

	switch v.Kind() {
	case reflect.Struct:
		n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		yamlStructNode(v, n)
		return n
	case reflect.String:
		return yamlString(v.String())
	case reflect.Bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v.Bool())}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(v.Int(), 10)}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatUint(v.Uint(), 10)}
	case reflect.Float32, reflect.Float64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: strconv.FormatFloat(v.Float(), 'g', -1, 64)}
	case reflect.Slice, reflect.Array:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		if v.Kind() == reflect.Slice && v.IsNil() {
			return n
		}
		for i := 0; i < v.Len(); i++ {
			n.Content = append(n.Content, yamlNode(v.Index(i)))
		}
		return n
	case reflect.Map:
		n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool {
			return formatValue(keys[i]) < formatValue(keys[j])
		})
		for _, k := range keys {
			key := yamlNode(k)
			if key.Kind == yaml.ScalarNode {
				key.Style = 0
			}
			n.Content = append(n.Content, key, yamlNode(v.MapIndex(k)))
		}
		return n
	}
	if v.CanInterface() {
		return yamlString(fmt.Sprint(v.Interface()))
	}
	return yamlNull()
}

// yamlStructNode 把结构体字段追加到 mapping 节点，匿名结构体直接展开
func yamlStructNode(v reflect.Value, n *yaml.Node) {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		fv := v.Field(i)
		if f.Anonymous && isNestedStruct(f.Type) {
			child := indirect(fv)
			if !child.IsValid() {
				base := f.Type
				for base.Kind() == reflect.Pointer {
					base = base.Elem()
				}
				child = reflect.New(base).Elem()
			}
			yamlStructNode(child, n)
			continue
		}
		name := fieldNameBy(f, yamlTags)
		if name == "" {
			continue
		}
		key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}
		key.HeadComment = fieldCommentWith(f, fieldDescBy(f, yamlTags))
		n.Content = append(n.Content, key, yamlNode(fv))
	}
}

func yamlString(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s, Style: yaml.DoubleQuotedStyle}
}

func yamlNull() *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
}
