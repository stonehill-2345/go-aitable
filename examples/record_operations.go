package example

import (
	"context"
	"fmt"
	"log"

	"github.com/stonehill-2345/go-aitable"
	"github.com/stonehill-2345/go-aitable/api"
	"github.com/stonehill-2345/go-aitable/core/option"
)

// Task 任务结构体
type Task struct {
	RecordID   string `json:"record_id" name:"记录ID" type:"text"`
	TaskName   string `json:"task_name" name:"任务名称" type:"text"`
	Status     string `json:"status" name:"状态" type:"option"`
	Priority   string `json:"priority" name:"优先级" type:"option"`
	CreateTime string `json:"create_time" name:"创建时间" type:"date"`
	UpdateTime string `json:"update_time" name:"更新时间" type:"date"`
}

// 实现BusinessModel约束
func (t *Task) GetRecordID() string   { return t.RecordID }
func (t *Task) SetRecordID(id string) { t.RecordID = id }
func (t *Task) IsBusinessModel()      {}

// RecordOperationsExample 记录操作示例
func RecordOperationsExample() {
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

	// 2. 获取泛型记录服务
	fmt.Println("\n=== 获取泛型记录服务 ===")
	taskService, err := aitable.GetRecordService[*Task](client)
	if err != nil {
		log.Fatalf("获取记录服务失败: %v", err)
	}

	// 3. 查询记录示例
	fmt.Println("\n=== 查询记录示例 ===")
	getReq := &api.GetRecordsRequest{
		DocID:   "your-doc-id",
		SheetID: "your-sheet-id",
	}
	getResp, err := taskService.GetRecords(ctx, getReq)
	if err != nil {
		log.Fatalf("查询记录失败: %v", err)
	}
	fmt.Printf("查询到 %d 条记录, 总计 %d 条\n", len(getResp.Records), getResp.Total)

	// 4. 创建记录示例
	fmt.Println("\n=== 创建记录示例 ===")
	newTask := &Task{
		TaskName: "测试任务",
		Status:   "进行中",
		Priority: "高",
	}
	createReq := &api.CreateRecordsRequest[*Task]{
		DocID:   "your-doc-id",
		SheetID: "your-sheet-id",
		Records: []*Task{newTask},
	}
	createResp, err := taskService.CreateRecords(ctx, createReq)
	if err != nil {
		log.Fatalf("创建记录失败: %v", err)
	}
	fmt.Printf("新增了 %d 条记录, RecordIDs: %v\n", len(createResp.RecordIDs), createResp.RecordIDs)

	// 5. 更新记录示例
	fmt.Println("\n=== 更新记录示例 ===")
	if len(createResp.RecordIDs) > 0 {
		newTask.SetRecordID(createResp.RecordIDs[0])
		newTask.Status = "已完成"
		updateReq := &api.UpdateRecordsRequest[*Task]{
			DocID:   "your-doc-id",
			SheetID: "your-sheet-id",
			Records: []*Task{newTask},
		}
		err = taskService.UpdateRecords(ctx, updateReq)
		if err != nil {
			log.Fatalf("更新记录失败: %v", err)
		}
		fmt.Println("更新记录成功")

		// 6. 删除记录示例
		fmt.Println("\n=== 删除记录示例 ===")
		deleteReq := &api.DeleteRecordsRequest[*Task]{
			DocID:   "your-doc-id",
			SheetID: "your-sheet-id",
			Records: []*Task{newTask},
		}
		err = taskService.DeleteRecords(ctx, deleteReq)
		if err != nil {
			log.Fatalf("删除记录失败: %v", err)
		}
		fmt.Printf("删除了 1 条记录\n")
	}
}
