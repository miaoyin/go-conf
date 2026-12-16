package configdoc

// Section 公共类型, 配置格式
type Section struct {
	Name  string // 配置命名空间，如 "db"
	Doc   string // 章节说明
	Proto any    // 配置结构体零值，如 db.Config{}
}

// Options 文档选项
type Options struct {
	Title    string //标题
	Markdown string // 输出路径，空表示不生成
	Sample   string // 样例路径
	Schema   string
}
