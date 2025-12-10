package model

import (
	"time"
)

// StandardRecord 标准记录模型，用于不同平台模型之间的转换桥梁
type StandardRecord struct {
	RecordID   string                 `json:"record_id"`   // 记录ID
	Values     map[string]interface{} `json:"values"`      // 字段值映射
	CreateTime time.Time              `json:"create_time"` // 创建时间
	UpdateTime time.Time              `json:"update_time"` // 更新时间
}

// GetRecordID 实现 BusinessModel 接口
func (s *StandardRecord) GetRecordID() string {
	return s.RecordID
}

// SetRecordID 实现 BusinessModel 接口
func (s *StandardRecord) SetRecordID(id string) {
	s.RecordID = id
}

// IsBusinessModel 实现 BusinessModel 接口
func (s *StandardRecord) IsBusinessModel() {}

// GetValues 获取字段值映射
func (s *StandardRecord) GetValues() map[string]interface{} {
	return s.Values
}
