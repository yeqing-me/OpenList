package aliyundrive

import (
	"crypto/ecdsa"

	"git.ovh.im/yeqing/OpenList/v4/pkg/generic_sync"
)

type State struct {
	deviceID   string
	signature  string
	retry      int
	privateKey *ecdsa.PrivateKey
}

var global = generic_sync.MapOf[string, *State]{}
