package wecom

import (
	"context"

	"github.com/stonehill-2345/go-aitable/api"
)

// TableServiceImpl 表格服务实现
type TableServiceImpl struct {
	client *Client
}

// NewTableService 创建表格服务实例
func NewTableService(client *Client) api.TableService {
	return &TableServiceImpl{
		client: client,
	}
}

// CreateTable 创建表格
func (s *TableServiceImpl) CreateTable(ctx context.Context, req *api.CreateTableRequest) (*api.CreateTableResponse, error) {
	// 构建请求
	wecomReq := &CreateDocRequest{
		DocType:    uint32(req.DocType),
		DocName:    req.DocName,
		AdminUsers: req.AdminUsers,
	}

	// 调用API创建文档
	resp, err := s.client.CreateDoc(ctx, wecomReq)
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
func (s *TableServiceImpl) GetSheets(ctx context.Context, req *api.GetSheetsRequest) (*api.GetSheetsResponse, error) {
	// 构建请求
	wecomReq := &GetSheetRequest{
		DocID:            req.DocID,
		SheetID:          req.SheetID,
		NeedAllTypeSheet: req.NeedAllTypeSheet,
	}

	// 调用API查询子表
	resp, err := s.client.GetSheet(ctx, wecomReq)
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
