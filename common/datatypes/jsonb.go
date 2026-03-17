package datatypes

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONB 是一个自定义类型，用于在数据库中以 JSON 格式存储任意结构体，
// 并支持与 Go 结构体之间的自动序列化/反序列化。
type JSONB struct {
	Data interface{}
}

// 实现 driver.Valuer 接口，用于写入数据库
func (j JSONB) Value() (driver.Value, error) {
	if j.Data == nil {
		return nil, nil
	}
	return json.Marshal(j.Data)
}

// sql.Scanner 接口，用于从数据库读取
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		j.Data = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into JSONB", value)
	}
	return json.Unmarshal(bytes, &j.Data)
}
