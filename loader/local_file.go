package loader

import (
    "bytes"
    "context"
    "io"
    "io/fs"
    "os"
    "path"

    "github.com/miaoyin/go-conf"
    "github.com/miaoyin/go-conf/encoding"
    "github.com/miaoyin/go-conf/renderer"
)

type fileLoader struct {
    fileSys   fs.FS
    renderer  conf.Renderer
}

func NewFileLoader(fileSys fs.FS, rd conf.Renderer) conf.Loader {
    if fileSys ==nil{
        fileSys = &AbsFS{}
    }
    return &fileLoader{fileSys: fileSys, renderer: rd}
}

func (l *fileLoader) LoadOne(_ context.Context, filePath string) (map[string]any, error) {
    // 1.打开文件
    filePath = renderer.Render(filePath, l.renderer)
    f, err := l.fileSys.Open(filePath)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    // 2.读入buf
    var buf bytes.Buffer
    _, err = io.Copy(&buf, f)
    if err != nil {
        return nil, err
    }
    raw := buf.Bytes()
    rawText := renderer.Render(string(raw), l.renderer)

    // 3.转为map
    var rawMap map[string]any
    err = encoding.Unmarshal(path.Ext(filePath), []byte(rawText), &rawMap)
    if err != nil {
        return nil, err
    }
    return rawMap, nil
}

// AbsFS 支持绝对路径
type AbsFS struct{}

func (a AbsFS) Open(name string) (fs.File, error) {
    return os.Open(name)
}
