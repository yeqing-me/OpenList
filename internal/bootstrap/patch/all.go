package patch

import (
	"github.com/yeqing-me/OpenList/v4/internal/bootstrap/patch/v1_0_1"
	"github.com/yeqing-me/OpenList/v4/internal/bootstrap/patch/v3_24_0"
	"github.com/yeqing-me/OpenList/v4/internal/bootstrap/patch/v3_32_0"
	"github.com/yeqing-me/OpenList/v4/internal/bootstrap/patch/v3_41_0"
	"github.com/yeqing-me/OpenList/v4/internal/bootstrap/patch/v4_1_8"
	"github.com/yeqing-me/OpenList/v4/internal/bootstrap/patch/v4_1_9"
)

type VersionPatches struct {
	// Version means if the system is upgraded from Version or an earlier one
	// to the current version, all patches in Patches will be executed.
	Version string
	Patches []func()
}

var UpgradePatches = []VersionPatches{
	{
		Version: "v3.24.0",
		Patches: []func(){
			v3_24_0.HashPwdForOldVersion,
		},
	},
	{
		Version: "v3.32.0",
		Patches: []func(){
			v3_32_0.UpdateAuthnForOldVersion,
		},
	},
	{
		Version: "v3.41.0",
		Patches: []func(){
			v3_41_0.GrantAdminPermissions,
		},
	},
	{
		Version: "v4.1.8",
		Patches: []func(){
			v4_1_8.FixAliasConfig,
		},
	},
	{
		Version: "v4.1.9",
		Patches: []func(){
			v4_1_9.EnableWebDavProxy,
			v4_1_9.ResetSkipTlsVerify,
		},
	},
	{
		Version: "v1.0.1",
		Patches: []func(){
			v1_0_1.CleanupRemovedFeatures,
		},
	},
}
