package configdoc

import (
	"reflect"
	"strings"
)

const (
	TagName     = "cfg"      //字段名
	TagDefault  = "default"  //默认值
	TagDesc     = "desc"     //描述
	TagRequired = "required" //必须
	TagSecret   = "secret"   //秘密字段
)

// tagSpec 描述
// 其它tag default / required / secret 是与格式无关的通用 tag，保持原名、不需要 spec
type tagSpec struct {
	name []string // 字段名 tag，按优先级
	desc []string // 描述 tag
}

var (
	// markdown：文档场景，兼容各种 tag
	markdownTags = tagSpec{
		name: []string{"cfg", "toml", "yaml", "json"},
		desc: []string{"desc", "comment"},
	}

	// toml 样例：和 go-toml 解码一致
	tomlTags = tagSpec{
		name: []string{"toml", "cfg"}, // cfg 兜底，兼容只写 cfg 的结构体
		desc: []string{"comment", "desc"},
	}

	// yaml 样例：和 yaml.v3 解码一致
	yamlTags = tagSpec{
		name: []string{"yaml", "cfg"},
		desc: []string{"desc", "comment"}, // yaml 无注释 tag 约定，desc 优先
	}
)

// tagValue 获取tag
//
//	支持多个名称
func tagValue(tag reflect.StructTag, keys ...string) (string, bool) {
	for _, k := range keys {
		if v, ok := tag.Lookup(k); ok && v != "" {
			return v, true
		}
	}
	return "", false
}

// fieldName 字段名
func fieldNameBy(f reflect.StructField, spec tagSpec) string {
	if name, _ := tagValue(f.Tag, spec.name...); name != "" {
		name, _, _ = strings.Cut(name, ",") // 去掉 toml/yaml 的 ",omitempty"
		if name == "-" {                    // "-" 表示忽略字段
			return ""
		}
		return name
	}
	return strings.ToLower(f.Name)
}

func fieldDescBy(f reflect.StructField, spec tagSpec) string {
	desc, _ := tagValue(f.Tag, spec.desc...)
	return desc
}

// fieldComment 字段注释
// 格式: desc ([必填],[敏感])
func fieldComment(f reflect.StructField) string {
	return fieldCommentWith(f, f.Tag.Get(TagDesc))
}

// fieldCommentWith 以给定 desc 生成字段注释，并附加必填/敏感标记
func fieldCommentWith(f reflect.StructField, desc string) string {
	var notes []string
	if f.Tag.Get(TagRequired) == "true" {
		notes = append(notes, "必填")
	}
	if f.Tag.Get(TagSecret) == "true" {
		notes = append(notes, "敏感")
	}
	if len(notes) > 0 {
		if desc != "" {
			desc += " "
		}
		desc += "（" + strings.Join(notes, "，") + "）"
	}
	return desc
}
