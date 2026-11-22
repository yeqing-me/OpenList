package autoindex

import (
	"fmt"

	"git.ovh.im/yeqing/OpenList/v4/internal/model"
)

var (
	errEmptyEvaluateResult = fmt.Errorf("empty result")
)

type exactSizeObj struct{ model.Obj }
