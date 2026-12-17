package configdoc

import (
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/miaoyin/go-conf/types"
)

//----------------------------------------
//  展示为markdown
//----------------------------------------

func RenderMarkdown(sections []Section, title string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s \n", title)
	b.WriteString("## 配置参考\n\n> 自动生成，请勿手工修改。\n")
	for _, s := range sections {
		fmt.Fprintf(&b, "\n## `%s` —— %s\n\n", s.Name, s.Doc)

		var rows []Row
		collect(protoValue(s.Proto), []string{s.Name}, &rows) // 前缀用 section 名
		b.WriteString(renderTable(rows))
	}
	return b.String()
}

func renderTable(rows []Row) string {
	var b strings.Builder
	b.WriteString("| 配置项 | 类型 | 默认值 | 必填 | 说明 |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, r := range rows {
		def := "—"
		if r.HasDef {
			def = "`" + r.Default + "`"
		}
		req := ""
		if r.Required {
			req = "是"
		}
		desc := strings.ReplaceAll(r.Desc, "|", `\|`)
		if r.Secret {
			desc += "（敏感，建议环境变量注入）"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s |\n",
			r.Path, r.Type, def, req, desc)
	}
	return b.String()
}

var typesTimeType = reflect.TypeOf(types.Time{})

// isNestedStruct 实际是struct类型
func isNestedStruct(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Struct && t != typesTimeType
}

// indirect 剥离指针, 实际值
func indirect(v reflect.Value) reflect.Value {
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
	}
	return v
}

type Row struct {
	Path, Type, Default, Desc string
	HasDef, Required, Secret  bool
}

func collect(v reflect.Value, prefix []string, out *[]Row) {
	// v 可能是指针（含 nil 指针），解引用到实际结构体值；nil 时用零值初始化
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			v = reflect.New(v.Type().Elem()).Elem()
		} else {
			v = v.Elem()
		}
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		fv := v.Field(i)

		if f.Anonymous && isNestedStruct(f.Type) {
			// 匿名结构体直接展开，不带上字段名
			collect(fv, prefix, out)
			continue
		}

		name := fieldNameBy(f, markdownTags)
		if name == "" {
			continue
		}
		path := append(append([]string{}, prefix...), name)

		if isNestedStruct(f.Type) {
			collect(fv, path, out)
			continue
		}

		def := formatValue(indirect(fv))
		*out = append(*out, Row{
			Path:     strings.Join(path, "."),
			Type:     typeName(f.Type),
			Default:  def,
			HasDef:   def != "",
			Required: f.Tag.Get(TagRequired) == "true",
			Secret:   f.Tag.Get(TagSecret) == "true",
			Desc:     fieldDescBy(f, markdownTags),
		})

		if elem, ok := structSliceElem(f.Type); ok {
			// 数组元素的字段用 `name[].field` 表示
			elemPath := append(append([]string{}, path[:len(path)-1]...), name+"[]")
			collect(reflect.New(elem).Elem(), elemPath, out)
		}
	}
}

// structSliceElem 判断 t 是否为元素为结构体的 slice/array（含指针），返回结构体类型。
func structSliceElem(t reflect.Type) (reflect.Type, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Slice && t.Kind() != reflect.Array {
		return nil, false
	}
	elem := t.Elem()
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	if elem.Kind() != reflect.Struct || elem == typesTimeType {
		return nil, false
	}
	return elem, true
}

// typeName 字段类型
func typeName(t reflect.Type) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t {
	case reflect.TypeOf(types.Duration(0)):
		return "duration"
	case typesTimeType:
		return "time"
	}
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "int"
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.Slice, reflect.Array:
		if _, ok := structSliceElem(t); ok {
			return "[]struct"
		}
		return "[]" + typeName(t.Elem())
	case reflect.Map:
		return "map[" + typeName(t.Key()) + "]" + typeName(t.Elem())
	case reflect.Struct:
		return "struct"
	}
	return t.String()
}

func protoValue(v any) reflect.Value {
	if v == nil {
		panic("configdoc: nil Proto")
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			break
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		panic(fmt.Sprintf("configdoc: Proto must be a struct, got %s", rv))
	}
	return rv
}

func formatValue(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}
	if v.CanInterface() && !(v.Kind() == reflect.Pointer && v.IsNil()) {
		if tm, ok := v.Interface().(encoding.TextMarshaler); ok {
			if b, err := tm.MarshalText(); err == nil {
				return string(b)
			}
		}
	}
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Slice, reflect.Array, reflect.Map, reflect.Struct:
		if b, err := json.Marshal(v.Interface()); err == nil {
			return string(b)
		}
	}
	if v.CanInterface() {
		return fmt.Sprint(v.Interface())
	}
	return fmt.Sprintf("<%s>", v.Type())
}
