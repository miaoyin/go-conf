package configdoc

import (
	"flag"
	"fmt"
	"os"
)

//Main 命令入口, 接收命令行参数
// sections用于生成markdown
// sample生成配置文件
func Main(sections []Section, sample any) {
	fs := flag.NewFlagSet("configdoc", flag.ExitOnError)
	var opt Options
	fs.StringVar(&opt.Title, "title", "配置参考", "文档标题")
	fs.StringVar(&opt.Markdown, "markdown", "", "Markdown 输出路径")
	fs.StringVar(&opt.Sample, "sample", "", "示例 文件输出路径")
	_ = fs.Parse(os.Args[1:])

	if opt.Markdown == "" && opt.Sample == "" && opt.Schema == "" {
		fs.Usage()
		os.Exit(2)
	}

	//生成markdown
	if err := GenerateMarkdown(sections, opt.Title, opt.Markdown); err != nil {
		fmt.Fprintln(os.Stderr, "configdoc:", err)
		os.Exit(1)
	}

	//渲染为配置文件样例
	if err := GenerateSample(sample, opt.Title, opt.Sample);err!=nil{
		fmt.Fprintln(os.Stderr, "configdoc:", err)
		os.Exit(1)
	}
}
