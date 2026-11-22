package bootstrap

import (
	"context"

	"git.ovh.im/yeqing/OpenList/v4/internal/conf"
	"git.ovh.im/yeqing/OpenList/v4/internal/db"
	"git.ovh.im/yeqing/OpenList/v4/internal/model"
	"git.ovh.im/yeqing/OpenList/v4/internal/op"
	"git.ovh.im/yeqing/OpenList/v4/pkg/utils"
)

func LoadStorages() {
	storages, err := db.GetEnabledStorages()
	if err != nil {
		utils.Log.Fatalf("failed get enabled storages: %+v", err)
	}
	go func(storages []model.Storage) {
		for i := range storages {
			err := op.LoadStorage(context.Background(), storages[i])
			if err != nil {
				utils.Log.Errorf("failed get enabled storages: %+v", err)
			} else {
				utils.Log.Infof("success load storage: [%s], driver: [%s], order: [%d]",
					storages[i].MountPath, storages[i].Driver, storages[i].Order)
			}
		}
		conf.SendStoragesLoadedSignal()
	}(storages)
}
