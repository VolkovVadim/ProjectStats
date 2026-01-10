package utils

type IFilter interface {
	Process(path string, stats *ProjectStats) error
}

type FileCountFilter struct {
}

func NewFileCountFilter() FileCountFilter {
	return FileCountFilter{}
}

func (filter FileCountFilter) Process(path string, stats *ProjectStats) error {
	stats.Files += 1
	return nil
}

type DirCountFilter struct {
}

func NewDirCountFilter() DirCountFilter {
	return DirCountFilter{}
}

func (filter DirCountFilter) Process(path string, stats *ProjectStats) error {
	stats.Dirs += 1
	return nil
}
