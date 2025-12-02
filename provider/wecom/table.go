package wecom

import (
	"context"
	"fmt"
	"time"

	"github.com/stonehill-2345/aitable-sdk/core"
)

// TableAdapter 企微智能表适配器，实现 core.Table 接口
type TableAdapter struct {
	client *Client
}

// NewTableAdapter 创建企微智能表适配器
func NewTableAdapter(client *Client) *TableAdapter {
	return &TableAdapter{
		client: client,
	}
}

// GetRecords 查询记录，实现 core.Table 接口
func (a *TableAdapter) GetRecords(ctx context.Context, req *core.GetRecordsRequest) (*core.GetRecordsResponse, error) {
	// 转换为企微智能表请求
	wecomReq := &GetRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		ViewID:  req.ViewID,
		Offset:  req.Offset,
		Limit:   req.Limit,
		Sort:    make([]Sort, len(req.Sort)),
	}

	// 转换排序条件
	for i, sort := range req.Sort {
		wecomReq.Sort[i] = Sort{
			FieldTitle: sort.FieldName,
			Desc:       sort.Desc,
		}
	}

	// 调用企微智能表客户端
	wecomResp, err := a.client.GetRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为通用响应
	resp := &core.GetRecordsResponse{
		Total:   int64(wecomResp.Total),
		HasMore: wecomResp.HasMore,
		Next:    wecomResp.Next,
		Records: make([]core.Record, len(wecomResp.Records)),
	}

	// 转换记录
	for i, record := range wecomResp.Records {
		// 解析时间
		createTime, _ := time.Parse(time.RFC3339, record.CreateTime)
		updateTime, _ := time.Parse(time.RFC3339, record.UpdateTime)

		// 转换值
		values := make(map[string]interface{})
		for fieldName, cellValues := range record.Values {
			if len(cellValues) > 0 {
				// 简单处理，只取第一个值
				values[fieldName] = cellValues[0].Text
			}
		}

		resp.Records[i] = core.Record{
			RecordID:    record.RecordID,
			CreateTime:  createTime,
			UpdateTime:  updateTime,
			Values:      values,
			CreatorName: record.CreatorName,
			UpdaterName: record.UpdaterName,
		}
	}

	return resp, nil
}

// AddRecords 新增记录，实现 core.Table 接口
func (a *TableAdapter) AddRecords(ctx context.Context, req *core.AddRecordsRequest) (*core.AddRecordsResponse, error) {
	// 转换为企微智能表请求
	wecomReq := &AddRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: make([]struct {
			Values map[string][]CellTextValue `json:"values"`
		}, len(req.Records)),
	}

	// 转换记录
	for i, record := range req.Records {
		values := make(map[string][]CellTextValue)
		for fieldName, value := range record.Values {
			// 简单处理，转换为文本值
			textValue := fmt.Sprintf("%v", value)
			values[fieldName] = []CellTextValue{
				{
					Type: "text",
					Text: textValue,
				},
			}
		}
		wecomReq.Records[i].Values = values
	}

	// 调用企微智能表客户端
	wecomResp, err := a.client.AddRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为通用响应
	resp := &core.AddRecordsResponse{
		Success: wecomResp.ErrCode == 0,
		Records: make([]core.Record, len(wecomResp.Records)),
	}

	// 转换记录
	for i, record := range wecomResp.Records {
		resp.Records[i] = core.Record{
			RecordID: record.RecordID,
		}
	}

	return resp, nil
}

// UpdateRecords 更新记录，实现 core.Table 接口
func (a *TableAdapter) UpdateRecords(ctx context.Context, req *core.UpdateRecordsRequest) (*core.UpdateRecordsResponse, error) {
	// 转换为企微智能表请求
	wecomReq := &UpdateRecordsRequest{
		DocID:   req.DocID,
		SheetID: req.SheetID,
		Records: make([]struct {
			RecordID string                     `json:"record_id"`
			Values   map[string][]CellTextValue `json:"values"`
		}, len(req.Records)),
	}

	// 转换记录
	for i, record := range req.Records {
		values := make(map[string][]CellTextValue)
		for fieldName, value := range record.Values {
			// 简单处理，转换为文本值
			textValue := fmt.Sprintf("%v", value)
			values[fieldName] = []CellTextValue{
				{
					Type: "text",
					Text: textValue,
				},
			}
		}
		wecomReq.Records[i] = struct {
			RecordID string                     `json:"record_id"`
			Values   map[string][]CellTextValue `json:"values"`
		}{
			RecordID: record.RecordID,
			Values:   values,
		}
	}

	// 调用企微智能表客户端
	wecomResp, err := a.client.UpdateRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为通用响应
	resp := &core.UpdateRecordsResponse{
		Success: wecomResp.ErrCode == 0,
		Records: req.Records, // 直接返回请求的记录，因为企微响应不包含完整记录
	}

	return resp, nil
}

// DeleteRecords 删除记录，实现 core.Table 接口
func (a *TableAdapter) DeleteRecords(ctx context.Context, req *core.DeleteRecordsRequest) (*core.DeleteRecordsResponse, error) {
	// 转换为企微智能表请求
	wecomReq := &DeleteRecordsRequest{
		DocID:     req.DocID,
		SheetID:   req.SheetID,
		RecordIDs: req.RecordIDs,
	}

	// 调用企微智能表客户端
	wecomResp, err := a.client.DeleteRecords(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为通用响应
	resp := &core.DeleteRecordsResponse{
		Success: wecomResp.ErrCode == 0,
		Deleted: len(req.RecordIDs), // 企微响应不返回删除数量，使用请求数量
	}

	return resp, nil
}

// GetTableInfo 获取表格信息，实现 core.Table 接口
func (a *TableAdapter) GetTableInfo(ctx context.Context, req *core.GetTableInfoRequest) (*core.TableInfo, error) {
	// 企微智能表没有直接获取表格信息的API，这里简化实现
	// 实际实现需要调用多个API获取完整信息
	wecomResp, err := a.client.GetDocBaseInfo(ctx, req.DocID)
	if err != nil {
		return nil, err
	}

	// 转换为通用响应
	createTime := time.Unix(wecomResp.DocBaseInfo.CreateTime, 0)
	updateTime := time.Unix(wecomResp.DocBaseInfo.ModifyTime, 0)

	resp := &core.TableInfo{
		DocID:      req.DocID,
		SheetID:    req.SheetID,
		SheetName:  wecomResp.DocBaseInfo.DocName,
		CreateTime: createTime,
		UpdateTime: updateTime,
		Fields:     []core.Field{}, // 简化实现，实际需要调用API获取
	}

	return resp, nil
}
