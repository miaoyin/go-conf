package configdoc

import (
	"fmt"
	"os"
	"path/filepath"
)

//----------------------------------------
//  展示为markdown
//----------------------------------------

// GenerateMarkdown 生成 Markdown 文档和/或配置文件样例
// sections 仅用于 Markdown 文档，sample 用于配置文件样例（支持 map[string]any、struct 等）
func GenerateMarkdown(sections []Section, title, markdownFile string) error {
	if markdownFile == ""{
		return nil
	}
	//渲染为markdown
	if len(sections) == 0 {
		return fmt.Errorf("no sections registered")
	}
	b := RenderMarkdown(sections, title)
	if err := os.WriteFile(markdownFile, []byte(b), 0o644); err != nil {
		return err
	}
	return nil
}

//GenerateSample 生成样本文件
func GenerateSample(data any, title, sampleFile string) error{
	if sampleFile == ""{
		return nil
	}
	var b string
	var renderErr error
	switch filepath.Ext(sampleFile) {
	case ".yaml", ".yml":
		b, renderErr = RenderYAML(data, title)
	default:
		b, renderErr = RenderTOML(data, title)
	}
	if renderErr != nil {
		return renderErr
	}
	if err := os.WriteFile(sampleFile, []byte(b), 0o644); err != nil {
		return err
	}
	return nil
}
