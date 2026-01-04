package model

import (
	"context"
	"gorm.io/gorm"
)

// Region 区域信息表
type Region struct {
	ID         uint    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name       string  `gorm:"column:name;size:60" json:"name,omitempty"`
	StatisCode string  `gorm:"column:statis_code;size:12" json:"statis_code,omitempty"` // 国标编码（如 GB/T 2260）
	Code       string  `gorm:"column:code;size:6" json:"code,omitempty"`                // 区域编码（如 110000）
	FullName   string  `gorm:"column:full_name;size:400" json:"full_name,omitempty"`
	RegionType int8    `gorm:"column:region_type" json:"region_type,omitempty"` // 类型：1-省, 2-市, 3-区/县 等
	Sort       int8    `gorm:"column:sort;default:0" json:"sort,omitempty"`
	ParentID   *uint   `gorm:"column:parent_id" json:"parent_id,omitempty"`     // 使用指针支持 NULL
	IsDel      int8    `gorm:"column:is_del;default:0" json:"is_del,omitempty"` // 0-未删除, 1-已删除
	Lat        float32 `gorm:"column:lat" json:"lat,omitempty"`                 // 纬度
	Lng        float32 `gorm:"column:lng" json:"lng,omitempty"`                 // 经度
}

// TableName 指定表名（GORM 需要）
func (Region) TableName() string {
	return "region"
}

func GetRegion(db *gorm.DB, ctx context.Context, regionType int, parentId int) (regions []*Region, err error) {
	err = db.WithContext(ctx).
		Model(&Region{}).
		Where("region_type = ? AND parent_id = ?", regionType, parentId).
		Find(&regions).Error
	return regions, err
}
