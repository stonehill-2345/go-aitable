package example

import (
	"context"
	"fmt"
	"log"

	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/option"
)

// TableOperationsExample 表格操作示例
func TableOperationsExample() {
	ctx := context.Background()

	// 1. 创建泛型客户端
	fmt.Println("=== 创建泛型客户端 ===")
	client, err := aitable.NewClient[option.WeComConfig](ctx,
		option.WithPlatform(option.PlatformWeCom),
		option.WithWeComAuth("your-corp-id", "your-app-key", "your-app-secret"),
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
	createResp, err := tableService.CreateTable(ctx, "【测试】海外-账号备案智能表", 10, []string{"zhangsan", "lisi", "wangwu"})
	if err != nil {
		log.Fatalf("创建表格失败: %v", err)
	}
	fmt.Printf("创建表格成功: DocID=%s, URL=%s\n", createResp.DocID, createResp.URL)

	// 4. 查询子表示例
	fmt.Println("\n=== 查询子表示例 ===")
	sheets, err := tableService.GetSheets(ctx, createResp.DocID, "", true)
	if err != nil {
		log.Fatalf("查询子表失败: %v", err)
	}
	fmt.Printf("查询到 %d 个子表\n", len(sheets))
	for i, sheet := range sheets {
		fmt.Printf("子表 %d: ID=%s, 名称=%s, 类型=%s, 是否可见=%t\n", i+1, sheet.SheetID, sheet.Title, sheet.Type, sheet.IsVisible)
	}
}
