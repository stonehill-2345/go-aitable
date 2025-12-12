package adapter

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core/api"
	"github.com/stonehill-2345/go-aitable/platforms/wecom"
)

// TableAdapter 企微表格服务适配器
type TableAdapter struct {
	client *wecom.Client
}

// NewTableAdapter 创建企微表格服务适配器
func NewTableAdapter(client *wecom.Client) api.TableService {
	return &TableAdapter{
		client: client,
	}
}

// CreateTable 创建表格
func (a *TableAdapter) CreateTable(ctx context.Context, req *api.CreateTableRequest) (*api.CreateTableResponse, error) {
	// 构建请求
	wecomReq := &wecom.CreateDocRequest{
		DocType:    uint32(req.DocType),
		DocName:    req.DocName,
		AdminUsers: req.AdminUsers,
	}

	// 调用API创建文档
	resp, err := a.client.CreateDoc(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	tableInfo := &api.TableInfo{
		DocID: resp.DocID,
		URL:   resp.URL,
	}

	return &api.CreateTableResponse{
		TableInfo: tableInfo,
	}, nil
}

// GetSheets 查询子表
func (a *TableAdapter) GetSheets(ctx context.Context, req *api.GetSheetsRequest) (*api.GetSheetsResponse, error) {
	// 构建请求
	wecomReq := &wecom.GetSheetRequest{
		DocID:            req.DocID,
		SheetID:          req.SheetID,
		NeedAllTypeSheet: req.NeedAllTypeSheet,
	}

	// 调用API查询子表
	resp, err := a.client.GetSheet(ctx, wecomReq)
	if err != nil {
		return nil, err
	}

	// 转换为api.SheetInfo列表
	apiSheetInfos := make([]api.SheetInfo, len(resp.SheetList))
	for i, sheetInfo := range resp.SheetList {
		apiSheetInfos[i] = api.SheetInfo{
			SheetID:   sheetInfo.SheetID,
			Title:     sheetInfo.Title,
			IsVisible: sheetInfo.IsVisible,
			Type:      sheetInfo.Type,
		}
	}

	return &api.GetSheetsResponse{
		Sheets: apiSheetInfos,
	}, nil
}
