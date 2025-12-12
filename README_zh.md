# go-aitable

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org/doc/go1.22)

基于 Go 泛型（1.22+）的统一 AI 表格产品 SDK，支持企微智能表、飞书多维表格和钉钉 AI 表格，实现"一处定义，多平台适配"的设计理念。

## 核心优势

- **统一 CRUD**：一套实现支持所有平台，无需重复编写平台特定代码
- **易于扩展**：无需修改核心逻辑即可添加新的业务模型或平台

## 功能特性

- **泛型驱动设计**：所有核心接口均基于 Go 泛型（1.22+）构建
- **多平台支持**：
  - 企微智能表（已实现基础操作）
  - 飞书多维表格（未实现）
  - 钉钉 AI 表格（未实现）
- **统一 CRUD 操作**：所有业务模型共享同一个泛型 RecordService
- **直接模型映射**：基于标签的业务模型字段映射
- **可扩展设计**：支持自定义缓存、日志、HTTP 客户端等
- **并发安全**：所有核心方法支持并发调用
- **调试友好**：支持调试模式，提供详细日志

## 项目结构

```
go-aitable/
├── aitable.go         # 主 SDK 入口
├── core/              # 核心接口和类型定义
│   ├── api.go         # 平台适配器和注册表接口
│   ├── client.go      # 核心客户端实现
│   ├── error.go       # 统一错误定义
│   ├── option/        # 配置选项
│   ├── platform.go    # 平台常量和类型
│   ├── record_service.go # 泛型 CRUD 接口
│   ├── table_service.go   # 泛型表格接口
│   └── types.go       # 核心类型定义
├── adapter/           # 平台适配器实现
│   └── wecom/         # 企微智能表适配器
├── pkg/               # 公共工具包
│   ├── cache/         # 缓存实现
│   ├── errors/        # 错误定义
│   ├── logger/        # 日志工具
│   └── utils/         # 通用工具
├── provider/          # 已废弃，使用 adapter/ 替代
│   ├── wecom/         # 已废弃，使用 adapter/wecom/ 替代
│   ├── feishu/        # 飞书多维表格实现（已废弃）
│   └── dingtalk/      # 钉钉 AI 表格实现（已废弃）
├── factory/           # 已废弃，使用 core.PlatformRegistry 替代
├── examples/          # 使用示例
├── test/              # 测试文件
├── README.md          # 英文文档
├── README_zh.md       # 中文文档
├── .golangci.yml      # Lint 配置
├── go.mod             # 模块定义
└── go.sum             # 依赖校验
```

## 架构设计

### 核心设计原则

- **面向接口**：所有组件通过接口通信
- **适配器模式**：平台特定实现封装在适配器中
- **注册表模式**：通过中央注册表管理平台适配器
- **泛型驱动**：核心服务使用泛型确保类型安全和灵活性

### 组件关系

```
┌─────────────────────────────────────────────────────────────────┐
│                         用户应用程序                            │
└─────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                         aitable.Client                         │
└─────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                         core.Client                            │
└─────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                    core.PlatformRegistry                       │
└─────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                         core.PlatformAdapter                   │
└─────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                    adapter.wecom.WeComAdapter                  │
└─────────────────────────────────────────────────────────────────┘
                                   │
          ┌────────────────────────┴────────────────────────┐
          ▼                                                ▼
┌─────────────────────────┐                   ┌─────────────────────────┐
│ adapter.wecom.TableAdapter │                   │ adapter.wecom.RecordAdapter │
└─────────────────────────┘                   └─────────────────────────┘
```

### 关键组件

- **核心客户端**：主入口点，处理客户端创建和配置
- **平台注册表**：管理平台适配器，支持动态注册
- **平台适配器**：封装平台特定逻辑，实现核心接口
- **服务适配器**：每个平台的表格和记录服务实现

## 迁移指南

### 从 v0.1.0 到 v0.2.0

1. **包结构变化**：
   - 平台实现从 `provider/` 移动到 `adapter/`
   - 工厂模式替换为 `core.PlatformRegistry`
   - 移除了泛型类型别名（Go 限制）

2. **API 变化**：
   - `GetRecordServiceFromClient` 仍然存在，但内部使用适配器模式
   - `NewClient` 现在返回 `*aitable.Client` 而不是核心客户端
   - 必须显式指定泛型类型参数

3. **平台注册**：
   - 平台现在通过适配器初始化函数自动注册
   - 无需手动注册平台

4. **错误处理**：
   - 统一错误类型 `core.Error`，包含标准化错误码
   - 改进了错误消息和调试信息

5. **配置**：
   - 配置选项没有变化
   - 所有现有选项继续工作

## 快速开始

### 1. 定义业务模型

```go
import "time"

// Task 是表示 AI 表格中任务的业务模型
type Task struct {
    RecordID    string    `json:"record_id" name:"记录ID" type:"text"`
    TaskName    string    `json:"task_name" name:"任务名称" type:"text"`
    Status      string    `json:"status" name:"状态" type:"option"`
    Priority    string    `json:"priority" name:"优先级" type:"option"`
    CreateTime  time.Time `json:"create_time" name:"创建时间" type:"date"`
    UpdateTime  time.Time `json:"update_time" name:"更新时间" type:"date"`
}

// 实现 BusinessModel 约束（所有业务模型必须实现）
func (t *Task) GetRecordID() string { return t.RecordID }
func (t *Task) SetRecordID(id string) { t.RecordID = id }
func (t *Task) IsBusinessModel() {} // 仅用于约束的空方法
```

### 2. 创建客户端并使用 RecordService

```go
import (
    "context"
    "fmt"
    "github.com/stonehill-2345/go-aitable"
    "github.com/stonehill-2345/go-aitable/core/option"
)

func main() {
    ctx := context.Background()

    // 创建企微客户端
    client, err := aitable.NewClient(
        ctx,
        option.WithPlatform(option.PlatformWeCom),
        option.WithWeComAuth("your-corp-id", "your-app-secret"),
    )
    if err != nil {
        panic(err)
    }

    // 获取 Task 模型的泛型 RecordService
    taskService, err := aitable.GetRecordServiceFromClient[*Task](client)
    if err != nil {
        panic(err)
    }

    // 创建新任务
    newTask := &Task{
        TaskName: "新任务",
        Status:   "进行中",
        Priority: "高",
    }

    // 创建记录请求
    createReq := &aitable.CreateRecordsRequest[*Task]{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Records: []*Task{newTask},
    }

    // 添加记录
    createResp, err := taskService.CreateRecords(ctx, createReq)
    if err != nil {
        panic(err)
    }

    fmt.Printf("创建的记录 ID: %v\n", createResp.RecordIDs)

    // 更新记录
    newTask.RecordID = createResp.RecordIDs[0]
    newTask.TaskName = "更新后的任务"
    newTask.Status = "已完成"

    updateReq := &aitable.UpdateRecordsRequest[*Task]{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Records: []*Task{newTask},
    }

    err = taskService.UpdateRecords(ctx, updateReq)
    if err != nil {
        panic(err)
    }
    fmt.Println("更新记录成功")

    // 删除记录
    deleteReq := &aitable.DeleteRecordsRequest{
        DocID:     "your-doc-id",
        SheetID:   "your-sheet-id",
        RecordIDs: []string{newTask.RecordID},
    }

    err = taskService.DeleteRecords(ctx, deleteReq)
    if err != nil {
        panic(err)
    }
    fmt.Println("删除记录成功")
}
```

### 3. 使用泛型 Record Service 高级用法

```go
// 直接创建泛型 RecordService
taskService, err := aitable.GetGenericRecordService[*Task](
    ctx,
    option.WithPlatform(option.PlatformWeCom),
    option.WithWeComAuth("your-corp-id", "your-app-secret"),
)
```

## 业务模型标签

| 标签名称 | 描述                       | 示例                    |
| -------- | -------------------------- | ----------------------- |
| `name`   | 将结构体字段映射到表格列名 | `name:"任务名称"`       |
| `type`   | 定义字段数据类型           | `type:"text"`           |
| `sort`   | 定义排序行为               | `sort:"idx1_desc_true"` |
| `sync`   | 控制字段是否应该同步       | `sync:"true"`           |

## 支持的平台

### 企微智能表

```go
client, err := aitable.NewClient(
    ctx,
    option.WithPlatform(option.PlatformWeCom),
    option.WithWeComAuth("corp_id", "app_secret"),
)
```

### 飞书多维表格

```go
// 待实现
```

### 钉钉 AI 表格

```go
// 待实现
```

## 配置选项

| 选项            | 描述         | 默认值 |
| --------------- | ------------ | ------ |
| `WithPlatform`  | 设置平台类型 | 必填   |
| `WithWeComAuth` | 设置企微     |认证    | 企微必填    |
| `WithFeiShuAuth`   | 设置飞书认证   | 飞书必填   |
| `WithDingTalkAuth` | 设置钉钉认证 | 钉钉必填 |
| `WithDebug`        | 启用调试模式           | false                 |
| `WithTimeout`      | 设置 HTTP 超时         | 15s                   |
| `WithHTTPClient`   | 设置自定义 HTTP 客户端  | 默认客户端        |
| `WithLogger`       | 设置自定义日志        | 默认日志        |
| `WithTokenCache`   | 设置自定义令牌缓存     | 内存缓存          |

## 使用示例

更多详细示例，请查看 [examples](examples/) 目录，包括：

- `wecom_aitable.go`：企微智能表使用示例

## 最低 Go 版本

需要 Go 1.22+ 以支持完整泛型功能

## 许可证

MIT 许可证

## 贡献

欢迎贡献！请随时提交 Pull Request。

## 联系方式

如果您有任何问题或建议，请在 GitHub 上打开一个 issue。

## 变更日志

### v0.2.0
- 重构架构使用适配器模式
- 平台实现从 `provider/` 移动到 `adapter/`
- 用 `core.PlatformRegistry` 替代工厂模式
- 添加统一错误处理和标准化错误码
- 改进文档，添加架构和迁移指南
- 添加 lint 配置，提高代码质量
- 修复各种 bug 并提高性能

### v0.1.0
- 初始发布
- 支持企微智能表
- 基本表格操作

## 路线图

- [x] 企微智能表泛型支持（基本功能）
- [x] 重构为适配器模式
- [ ] 飞书多维表格实现
- [ ] 钉钉 AI 表格实现
- [ ] 高级表格操作（公式、查找字段等）
- [ ] 批量操作优化
- [ ] 更全面的文档和示例
- [ ] 性能优化和基准测试
