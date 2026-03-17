package model

import (
	"github.com/cloudwego/biz-demo/gomall/common/datatypes"
	"time"
)

type OrderInbox struct {
	ID              int64           `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	MessageID       int64           `gorm:"column:message_id;type:varchar(64);not null;uniqueIndex:uk_message_id" json:"message_id"` // 生产者的消息ID
	ProducerService string          `gorm:"column:producer_service;type:varchar(64);not null" json:"producer_service"`               // 生产者服务名
	EventType       string          `gorm:"column:event_type;type:varchar(64);not null" json:"event_type"`                           // 事件类型
	Payload         datatypes.JSONB `gorm:"column:payload;type:json;not null" json:"payload"`                                        // 原始消息体（可选存）
	Status          int8            `gorm:"column:status;type:tinyint;not null;default:0" json:"status"`                             // 0=已处理（目前只需一种状态）
	CreatedAt       time.Time       `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (OrderInbox) TableName() string {
	return "order_inbox"
}
