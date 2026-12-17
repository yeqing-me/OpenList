package zip

import (
	"regexp"

	"github.com/yeqing-me/OpenList/v4/internal/archive/tool"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/yeqing-me/OpenList/v4/internal/stream"
)

type Zip struct {
	traditionalSecondPartRegExp *regexp.Regexp
}

func (z *Zip) AcceptedExtensions() []string {
	return []string{".livp"}
}

func (z *Zip) AcceptedMultipartExtensions() map[string]tool.MultipartExtension {
	return map[string]tool.MultipartExtension{
		".zip":     {PartFileFormat: regexp.MustCompile(`^.*\.z(\d+)$`), SecondPartIndex: 1},
		".zip.001": {PartFileFormat: regexp.MustCompile(`^.*\.zip\.(\d+)$`), SecondPartIndex: 2},
	}
}

func (z *Zip) Decompress(ss []*stream.SeekableStream, outputPath string, args model.ArchiveInnerArgs, up model.UpdateProgress) error {
	zipReader, err := z.getReader(ss)
	if err != nil {
		return err
	}
	return tool.DecompressFromFolderTraversal(&WrapReader{Reader: zipReader}, outputPath, args, up)
}

var _ tool.Tool = (*Zip)(nil)

func init() {
	tool.RegisterTool(&Zip{
		traditionalSecondPartRegExp: regexp.MustCompile(`^.*\.z0*1$`),
	})
}
