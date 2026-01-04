package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/user/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/user/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
)

type RegionService struct {
	ctx context.Context
}

func NewRegionService(ctx context.Context) *RegionService {
	return &RegionService{ctx: ctx}
}

func (s RegionService) Run(req *user.GetRegionReq) (*user.GetRegionResp, error) {
	regions, err := model.GetRegion(mysql.DB, s.ctx, int(req.RegionType), int(req.ParentId))
	if err != nil {
		return nil, err
	}
	res := []*user.Region{}
	for _, region := range regions {
		res = append(res, &user.Region{
			Id:         uint32(region.ID),
			Name:       region.Name,
			StatisCode: region.StatisCode,
			Code:       region.Code,
			FullName:   region.FullName,
			RegionType: int32(region.RegionType),
			Sort:       int32(region.Sort),
			ParentId:   uint32(*region.ParentID),
		})
	}
	return &user.GetRegionResp{
		Regions: res,
	}, nil
}
