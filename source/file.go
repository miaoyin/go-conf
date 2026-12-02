package source

import (
	"context"
	"os"

	"github.com/miaoyin/go-conf"
)

//----------------------------------------------
//   文件源
//----------------------------------------------

type FileSource struct {
	path string
}

func NewFileSource(path string) *FileSource{
	return &FileSource{path: path}
}

func (f *FileSource) ResourceID() string{
	return f.path
}

func (f *FileSource) Read(ctx context.Context) ([]byte, error) {
	return os.ReadFile(f.path)
}

func (f *FileSource) WatchResource() conf.WatchResource{
	return conf.WatchResource{
		Kind: conf.ResourceKindFile,
		ID: f.path,
	}
}
