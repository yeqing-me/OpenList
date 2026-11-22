package op_test

import (
	"testing"

	_ "git.ovh.im/yeqing/OpenList/v4/drivers"
	"git.ovh.im/yeqing/OpenList/v4/internal/op"
)

func TestDriverItemsMap(t *testing.T) {
	itemsMap := op.GetDriverInfoMap()
	if len(itemsMap) != 0 {
		t.Logf("driverInfoMap: %v", itemsMap)
	} else {
		t.Errorf("expected driverInfoMap not empty, but got empty")
	}
}
