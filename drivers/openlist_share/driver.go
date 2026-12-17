package openlist_share

import (
	"context"
	"fmt"
	"net/http"
	stdpath "path"
	"strings"

	"github.com/yeqing-me/OpenList/v4/internal/driver"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/yeqing-me/OpenList/v4/pkg/utils"
	"github.com/yeqing-me/OpenList/v4/server/common"
	"github.com/go-resty/resty/v2"
)

type OpenListShare struct {
	model.Storage
	Addition
}

func (d *OpenListShare) Config() driver.Config {
	return config
}

func (d *OpenListShare) GetAddition() driver.Additional {
	return &d.Addition
}

func (d *OpenListShare) Init(ctx context.Context) error {
	d.Addition.Address = strings.TrimSuffix(d.Addition.Address, "/")
	return nil
}

func (d *OpenListShare) Drop(ctx context.Context) error {
	return nil
}

func (d *OpenListShare) List(ctx context.Context, dir model.Obj, args model.ListArgs) ([]model.Obj, error) {
	var resp common.Resp[FsListResp]
	_, _, err := d.request("/fs/list", http.MethodPost, func(req *resty.Request) {
		req.SetResult(&resp).SetBody(ListReq{
			PageReq: model.PageReq{
				Page:    1,
				PerPage: 0,
			},
			Path:     stdpath.Join(fmt.Sprintf("/@s/%s", d.ShareId), dir.GetPath()),
			Password: d.Pwd,
			Refresh:  false,
		})
	})
	if err != nil {
		return nil, err
	}
	var files []model.Obj
	for _, f := range resp.Data.Content {
		file := model.ObjThumb{
			Object: model.Object{
				Name:     f.Name,
				Path:     stdpath.Join(dir.GetPath(), f.Name),
				Modified: f.Modified,
				Ctime:    f.Created,
				Size:     f.Size,
				IsFolder: f.IsDir,
				HashInfo: utils.FromString(f.HashInfo),
			},
			Thumbnail: model.Thumbnail{Thumbnail: f.Thumb},
		}
		files = append(files, &file)
	}
	return files, nil
}

func (d *OpenListShare) Link(ctx context.Context, file model.Obj, args model.LinkArgs) (*model.Link, error) {
	path := utils.FixAndCleanPath(stdpath.Join(d.ShareId, file.GetPath()))
	u := fmt.Sprintf("%s/sd%s?pwd=%s", d.Address, path, d.Pwd)
	return &model.Link{URL: u}, nil
}

var _ driver.Driver = (*OpenListShare)(nil)
