package conf

import (
    "context"
    "os"
)

//Source 数据源
// 不要加key, 否则就是driver
type Source interface {
    Read(ctx context.Context) ([]byte, error)
}

type FileSource struct {
    Path string
}

func NewFileSource(path string) Source {
    return &FileSource{}
}

func (f *FileSource) Read(ctx context.Context) ([]byte, error) {
    return os.ReadFile(f.Path)
}