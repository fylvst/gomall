package model

import (
	"github.com/cloudwego/biz-demo/gomall/common/datatypes"
	"time"
)

// ProductOutbox 表示发件箱中的事件记录
type ProductOutbox struct {
	ID          int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	AggregateID int64           `gorm:"column:aggregate_id;not null" json:"aggregate_id"` // 对应 product_id
	EventType   string          `gorm:"column:event_type;not null" json:"event_type"`     // 如 "PRODUCT_CREATED"
	Payload     datatypes.JSONB `gorm:"column:payload;type:json" json:"payload"`          // 存储事件的 JSON 数据
	CreatedAt   time.Time       `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (ProductOutbox) TableName() string {
	return "product_outbox"
}
