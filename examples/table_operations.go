package example

import (
	"context"
	"fmt"
	"log"

	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/api"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// TableOperationsExample 表格操作示例
func TableOperationsExample() {
	ctx := context.Background()

	// 1. 创建泛型客户端
	fmt.Println("=== 创建泛型客户端 ===")
	client, err := aitable.NewClient[option.WeComConfig](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("your-corp-id", "your-app-secret"),
	)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 2. 获取表格服务
	fmt.Println("\n=== 获取表格服务 ===")
	tableService, err := aitable.GetTableService(client)
	if err != nil {
		log.Fatalf("获取表格服务失败: %v", err)
	}

	// 3. 创建智能表格示例
	fmt.Println("\n=== 创建智能表格示例 ===")
	createReq := &api.CreateTableRequest{
		DocName:    "【测试】海外-账号备案智能表",
		DocType:    10,
		AdminUsers: []string{"zhangsan", "lisi", "wangwu"},
	}
	createResp, err := tableService.CreateTable(ctx, createReq)
	if err != nil {
		log.Fatalf("创建表格失败: %v", err)
	}
	fmt.Printf("创建表格成功: DocID=%s, URL=%s\n", createResp.TableInfo.DocID, createResp.TableInfo.URL)

	// 4. 查询子表示例
	fmt.Println("\n=== 查询子表示例 ===")
	getSheetsReq := &api.GetSheetsRequest{
		DocID:            createResp.TableInfo.DocID,
		SheetID:          "",
		NeedAllTypeSheet: true,
	}
	getSheetsResp, err := tableService.GetSheets(ctx, getSheetsReq)
	if err != nil {
		log.Fatalf("查询子表失败: %v", err)
	}
	fmt.Printf("查询到 %d 个子表\n", len(getSheetsResp.Sheets))
	for i, sheet := range getSheetsResp.Sheets {
		fmt.Printf("子表 %d: ID=%s, 名称=%s, 类型=%s, 是否可见=%t\n", i+1, sheet.SheetID, sheet.Title, sheet.Type, sheet.IsVisible)
	}
}
