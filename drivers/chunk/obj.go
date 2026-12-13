package chunk

import "github.com/yeqing-me/OpenList/v4/internal/model"

type chunkObject struct {
	model.Object
	chunkSizes []int64
}
