package example

import (
	"context"
	"fmt"
	"log"

	"github.com/stonehill-2345/aitable-sdk"
	"github.com/stonehill-2345/aitable-sdk/core"
	"github.com/stonehill-2345/aitable-sdk/option"
)

// RecordOperationsExample 记录操作示例
func RecordOperationsExample() {
	// 创建企微智能表客户端
	client, err := aitable.NewClient(aitable.ProviderTypeWeCom,
		option.WithAppKey("your-app-key"),
		option.WithAppSecret("your-app-secret"),
		option.WithDebug(true),
	)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	ctx := context.Background()

	// 1. 查询记录示例
	fmt.Println("=== 查询记录示例 ===")
	getReq := &core.GetRecordsRequest{
		DocID:   "your-doc-id",
		SheetID: "your-sheet-id",
		ViewID:  "your-view-id",
		Offset:  0,
		Limit:   10,
		Sort: []core.Sort{
			{
				FieldName: "创建时间",
				Desc:      true,
			},
		},
		Filter: []core.Filter{
			{
				FieldName: "状态",
				Operator:  core.FilterOpEq,
				Value:     "进行中",
			},
		},
	}

	getResp, err := client.GetRecords(ctx, getReq)
	if err != nil {
		log.Fatalf("查询记录失败: %v", err)
	}
	fmt.Printf("查询到 %d 条记录\n", len(getResp.Records))

	// 2. 新增记录示例
	fmt.Println("\n=== 新增记录示例 ===")
	addReq := &core.AddRecordsRequest{
		DocID:   "your-doc-id",
		SheetID: "your-sheet-id",
		Records: []core.Record{
			{
				Values: map[string]interface{}{
					"任务名称": "测试任务",
					"状态":     "进行中",
					"优先级":   "高",
				},
			},
		},
	}

	addResp, err := client.AddRecords(ctx, addReq)
	if err != nil {
		log.Fatalf("新增记录失败: %v", err)
	}
	fmt.Printf("新增了 %d 条记录\n", len(addResp.Records))

	// 3. 更新记录示例
	fmt.Println("\n=== 更新记录示例 ===")
	if len(addResp.Records) > 0 {
		updateReq := &core.UpdateRecordsRequest{
			DocID:   "your-doc-id",
			SheetID: "your-sheet-id",
			Records: []core.Record{
				{
					RecordID: addResp.Records[0].RecordID,
					Values: map[string]interface{}{
						"状态": "已完成",
					},
				},
			},
		}

		updateResp, err := client.UpdateRecords(ctx, updateReq)
		if err != nil {
			log.Fatalf("更新记录失败: %v", err)
		}
		if updateResp.Success {
			fmt.Println("更新记录成功")
		}

		// 4. 删除记录示例
		fmt.Println("\n=== 删除记录示例 ===")
		deleteReq := &core.DeleteRecordsRequest{
			DocID:     "your-doc-id",
			SheetID:   "your-sheet-id",
			RecordIDs: []string{addResp.Records[0].RecordID},
		}

		deleteResp, err := client.DeleteRecords(ctx, deleteReq)
		if err != nil {
			log.Fatalf("删除记录失败: %v", err)
		}
		if deleteResp.Success {
			fmt.Printf("删除了 %d 条记录\n", deleteResp.Deleted)
		}
	}

	// 5. 获取表格信息示例
	fmt.Println("\n=== 获取表格信息示例 ===")
	tableInfoReq := &core.GetTableInfoRequest{
		DocID:   "your-doc-id",
		SheetID: "your-sheet-id",
	}

	tableInfo, err := client.GetTableInfo(ctx, tableInfoReq)
	if err != nil {
		log.Fatalf("获取表格信息失败: %v", err)
	}
	fmt.Printf("表格名称: %s\n", tableInfo.SheetName)
	fmt.Printf("表格创建时间: %v\n", tableInfo.CreateTime)
}
