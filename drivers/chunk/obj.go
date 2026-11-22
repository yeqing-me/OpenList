package chunk

import "git.ovh.im/yeqing/OpenList/v4/internal/model"

type chunkObject struct {
	model.Object
	chunkSizes []int64
}
