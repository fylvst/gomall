package model

import (
	"github.com/cloudwego/biz-demo/gomall/common/datatypes"
	"time"
)

const (
	PENDING    = int8(0)
	PROCESSING = int8(1)
	SUCCESS    = int8(2)
	FAILED     = int8(3)
)

// OrderOutbox 对应数据库中的 message_outbox 表
type OrderOutbox struct {
	ID         int64           `gorm:"column:id;primaryKey;autoIncrement" json:"id"`                                                        // 自增主键
	MessageID  int64           `gorm:"column:message_id;type:varchar(64);not null;uniqueIndex:uk_message_id" json:"message_id"`             // 全局唯一消息ID
	BizType    string          `gorm:"column:biz_type;type:varchar(32);not null" json:"biz_type"`                                           // 业务类型
	BizKey     string          `gorm:"column:biz_key;type:varchar(64);not null;index:idx_biz_key" json:"biz_key"`                           // 业务唯一键
	Topic      string          `gorm:"column:topic;type:varchar(128);not null" json:"topic"`                                                // MQ Topic
	Tag        *string         `gorm:"column:tag;type:varchar(64)" json:"tag"`                                                              // MQ Tag（可选）
	Payload    datatypes.JSONB `gorm:"column:payload;type:json;not null" json:"payload"`                                                    // 消息体
	Status     int8            `gorm:"column:status;type:tinyint;not null;index:idx_status_retry,priority:1" json:"status"`                 // 0=待发送 1=发送中 2=已处理
	RetryCount int32           `gorm:"column:retry_count;type:int;not null;default:0;index:idx_status_retry,priority:2" json:"retry_count"` // 重试次数
	CreatedAt  time.Time       `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt  time.Time       `gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName 指定 GORM 使用的表名
func (OrderOutbox) TableName() string {
	return "order_outbox"
}
