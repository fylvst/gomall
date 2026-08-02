package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/user/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/user/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
)

type RegionService struct {
	ctx context.Context
}

type regionCacheEntry struct {
	regions []*user.Region
	expire  time.Time
}

var (
	regionCache   = map[string]regionCacheEntry{}
	regionCacheMu sync.RWMutex
	regionCacheTTL = 10 * time.Minute
)

func NewRegionService(ctx context.Context) *RegionService {
	return &RegionService{ctx: ctx}
}

func (s RegionService) Run(req *user.GetRegionReq) (*user.GetRegionResp, error) {
	if req == nil {
		return nil, fmt.Errorf("request is nil")
	}

	cacheKey := fmt.Sprintf("%d:%d", req.RegionType, req.ParentId)
	if cached := getRegionCache(cacheKey); cached != nil {
		return &user.GetRegionResp{Regions: cached}, nil
	}

	regions, err := model.GetRegion(mysql.DB, s.ctx, int(req.RegionType), int(req.ParentId))
	if err != nil {
		return nil, err
	}
	res := make([]*user.Region, 0, len(regions))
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
	setRegionCache(cacheKey, res)
	return &user.GetRegionResp{
		Regions: res,
	}, nil
}

func getRegionCache(key string) []*user.Region {
	regionCacheMu.RLock()
	entry, ok := regionCache[key]
	regionCacheMu.RUnlock()
	if !ok || time.Now().After(entry.expire) {
		if ok {
			regionCacheMu.Lock()
			delete(regionCache, key)
			regionCacheMu.Unlock()
		}
		return nil
	}
	return entry.regions
}

func setRegionCache(key string, regions []*user.Region) {
	regionCacheMu.Lock()
	regionCache[key] = regionCacheEntry{
		regions: regions,
		expire:  time.Now().Add(regionCacheTTL),
	}
	regionCacheMu.Unlock()
}
