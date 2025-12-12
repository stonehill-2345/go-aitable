package wecom

import (
	"context"

	"github.com/stonehill-2345/go-aitable/core"
)

// TableServiceImpl 表格服务实现
type TableServiceImpl struct {
	client *Client
}

// NewTableService 创建表格服务实例
func NewTableService(client *Client) core.TableService {
	return &TableServiceImpl{
		client: client,
	}
}

// CreateTable 创建表格
func (s *TableServiceImpl) CreateTable(ctx context.Context, req *core.CreateTableRequest) (*core.CreateTableResponse, error) {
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

	tableInfo := &core.TableInfo{
		DocID: resp.DocID,
		URL:   resp.URL,
	}

	return &core.CreateTableResponse{
		TableInfo: tableInfo,
	}, nil
}

// GetSheets 查询子表
func (s *TableServiceImpl) GetSheets(ctx context.Context, req *core.GetSheetsRequest) (*core.GetSheetsResponse, error) {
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

	// 转换为core.SheetInfo列表
	apiSheetInfos := make([]core.SheetInfo, len(resp.SheetList))
	for i, sheetInfo := range resp.SheetList {
		apiSheetInfos[i] = core.SheetInfo{
			SheetID:   sheetInfo.SheetID,
			Title:     sheetInfo.Title,
			IsVisible: sheetInfo.IsVisible,
			Type:      sheetInfo.Type,
		}
	}

	return &core.GetSheetsResponse{
		Sheets: apiSheetInfos,
	}, nil
}
