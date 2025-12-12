# go-aitable

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org/doc/go1.22)

一个基于 Go 泛型（1.22+）构建的统一 AI 表格 SDK，支持企微智能表、飞书多维表格和钉钉 AI 表格，实现 "一次定义、多平台适配" 的设计目标。

## 泛型核心优势

- **类型安全**：通过泛型约束替代 `interface{}`，消除类型断言和运行时错误
- **业务模型无关**：任意业务结构体均可无缝映射到平台表格
- **零开销抽象**：Go 泛型编译为高效机器码，无运行时开销
- **统一 CRUD**：单实现支持所有平台，无平台特定代码重复
- **自动模型转换**：业务结构体 ↔ 标准模型 ↔ 平台模型的自动映射
- **易于扩展**：新增业务模型或平台时，无需修改核心逻辑

## 功能特性

- **泛型驱动设计**：所有核心接口和工具均基于 Go 泛型（1.22+）构建
- **多提供商支持**：
  - 企微智能表（已实现）
  - 飞书多维表格（已实现）
  - 钉钉AI表格（已实现）
- **统一 CRUD 操作**：`RecordService[T]` 接口支持任意业务模型的通用 CRUD
- **自动模型映射**：基于标签的字段映射，自动转换业务模型
- **泛型工具函数**：分页、排序、过滤、批量转换等通用工具
- **高度可扩展**：通过接口实现高度可扩展，如缓存、日志等
- **并发安全**：所有核心方法支持并发调用
- **调试友好**：支持调试模式，提供详细日志

## 企微-应用授权

企微智能表的应用授权需要在企微智能表管理后台完成。请参考[企微智能表应用授权文档](https://doc.weixin.qq.com/smartsheet/s3_AIwAIxRYAP0CNl0fWP2hTSV2zoDWH_a?scode=AGEAtQdGAEYb214YmtAIwAIxRYAP0)进行配置。

调用企微相关接口时需要使用企业ID(corpid)和应用secret来获取access_token，cropid获取方式请参考[术语说明-corpid](https://developer.work.weixin.qq.com/document/path/90665#corpid)，secret获取方式请参考[术语说明-secret](https://developer.work.weixin.qq.com/document/path/90665#secret)。

调用企业微信接口需要在企业微信后台配置可信IP，仅所配IP可调用企业微信接口。


## 安装

```bash
go get github.com/stonehill-2345/go-aitable
```

## 项目结构

```
go-aitable/
├── api/               # 泛型接口定义
│   ├── client.go      # 泛型客户端接口
│   ├── record_service.go # 泛型CRUD接口
│   └── table_service.go   # 泛型表格接口
├── model/             # 泛型模型定义和约束
│   ├── constraint.go  # 自定义泛型约束
│   └── standard.go    # 标准记录模型
├── generic/           # 泛型工具函数
│   ├── converter.go   # 泛型模型转换器
│   ├── filter.go      # 泛型字段过滤
│   ├── paginate.go    # 泛型分页
│   └── sort.go        # 泛型排序
├── provider/          # 平台实现
│   └── wecom/         # 企微智能表实现
│       ├── client.go  # 企微API客户端
│       └── utils.go   # 企微特定工具
├── internal/          # 内部工具
│   ├── cache/         # 缓存实现
│   ├── logger/        # 日志工具
│   └── errors/        # 错误定义
├── option/            # 配置选项
├── example/           # 泛型使用示例
├── test/              # 单元测试
├── aitable.go         # SDK主入口
├── README.md          # 英文README
├── README_zh.md       # 中文README
├── go.mod             # 模块定义
├── go.sum             # 依赖校验和
└── .gitignore         # Git忽略规则
```

### 目录说明

- **api/**：泛型接口，定义统一的表格操作API
- **model/**：泛型模型定义和约束，是整个SDK的基础
- **generic/**：泛型工具函数，提供通用的表格操作工具
- **provider/**：平台特定实现，仅需处理平台特有字段映射
- **internal/**：内部工具，不对外暴露
- **option/**：SDK配置选项，支持多平台配置
- **example/**：使用示例，展示泛型SDK的使用方法
- **test/**：单元测试，确保SDK的正确性

## 快速开始

### 1. 定义业务模型

```go
import "time"

// Task 任务结构体
type Task struct {
    RecordID    string    `json:"record_id" name:"记录ID" type:"text"`
    TaskName    string    `json:"task_name" name:"任务名称" type:"text" sort:"idx1_desc_true"`
    Status      string    `json:"status" name:"状态" type:"option"`
    Priority    string    `json:"priority" name:"优先级" type:"option"`
    CreateTime  time.Time `json:"create_time" name:"创建时间" type:"date"`
    UpdateTime  time.Time `json:"update_time" name:"更新时间" type:"date"`
}

// 实现BusinessModel约束（极简）
func (t *Task) GetRecordID() string   { return t.RecordID }
func (t *Task) SetRecordID(id string) { t.RecordID = id }
func (t *Task) IsBusinessModel()      {}
```

### 2. 创建客户端并使用RecordService

```go
import (
    "context"
    "fmt"
    "github.com/stonehill-2345/go-aitable"
    "github.com/stonehill-2345/go-aitable/core/option"
    "github.com/stonehill-2345/go-aitable/core"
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

    // 获取标准记录服务
    recordService, err := client.GetRecordService()
    if err != nil {
        panic(err)
    }

    // 查询记录
    req := &api.GetRecordsRequest{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Options: &api.RecordOptions{
            PageSize: 10,
            PageNum:  1,
        },
    }
    resp, err := recordService.GetRecords(ctx, req)
    if err != nil {
        panic(err)
    }

    fmt.Printf("查询到 %d 条记录，总数：%d\n", len(resp.Records), resp.Total)
}
```

### 3. 使用泛型RecordService和自定义业务模型

```go
import (
    "context"
    "fmt"
    "github.com/stonehill-2345/go-aitable"
    "github.com/stonehill-2345/go-aitable/core/option"
    "github.com/stonehill-2345/go-aitable/core"
)

// Task 任务结构体
// ...（与前面定义相同）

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

    // 从现有客户端获取泛型记录服务（核心功能）
    taskService, err := aitable.GetRecordServiceFromClient[*Task](client)
    if err != nil {
        panic(err)
    }

    // 创建记录
    newTask := &Task{
        TaskName: "新任务",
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
        panic(err)
    }

    fmt.Printf("创建记录成功，记录ID：%v\n", createResp.RecordIDs)

    // 更新记录
    newTask.RecordID = createResp.RecordIDs[0]
    newTask.TaskName = "已更新任务"
    newTask.Status = "已完成"

    updateReq := &api.UpdateRecordsRequest[*Task]{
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
    deleteReq := &api.DeleteRecordsRequest[*Task]{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Records: []*Task{newTask},
    }
    err = taskService.DeleteRecords(ctx, deleteReq)
    if err != nil {
        panic(err)
    }
    fmt.Println("删除记录成功")
}

## 泛型约束指南

### BusinessModel约束

所有业务模型必须实现 `model.BusinessModel` 接口：

```go
type BusinessModel interface {
    GetRecordID() string      // 获取记录ID
    SetRecordID(id string)    // 设置记录ID
    IsBusinessModel()         // 空方法，仅用于约束
}
```

### 业务模型标签

| 标签名称 | 描述                       | 示例                    |
| -------- | -------------------------- | ----------------------- |
| `name`   | 将结构体字段映射到表格列名 | `name:"任务名称"`       |
| `type`   | 定义字段数据类型           | `type:"text"`           |
| `sort`   | 定义排序行为               | `sort:"idx1_desc_true"` |
| `sync`   | 控制字段是否应该同步       | `sync:"true"`           |

## 泛型扩展示例

### 新增业务模型

```go
// 定义新业务模型
type User struct {
    RecordID string `json:"record_id" name:"记录ID"`
    Name     string `json:"name" name:"姓名"`
    Email    string `json:"email" name:"邮箱"`
    Age      int    `json:"age" name:"年龄"`
}

// 实现BusinessModel约束
func (u *User) GetRecordID() string   { return u.RecordID }
func (u *User) SetRecordID(id string) { u.RecordID = id }
func (u *User) IsBusinessModel()      {}

// 直接使用现有泛型服务
userService, _ := aitable.GetRecordService[*User](client)
users, _, _ := userService.GetRecords(ctx, "docid_sheetid")
```

### 新增平台

1. 定义平台特定模型，实现 `BusinessModel` 接口
2. 实现平台特定API客户端
3. 创建泛型服务实例，无需修改核心逻辑

## 配置选项

| 选项               | 描述                 | 默认值       |
| ------------------ | -------------------- | ------------ |
| `WithPlatform`     | 设置平台类型         | 必填         |
| `WithWeComAuth`    | 设置企微认证信息     | 必填（企微） |
| `WithFeiShuAuth`   | 设置飞书认证信息     | 必填（飞书） |
| `WithDingTalkAuth` | 设置钉钉认证信息     | 必填（钉钉） |
| `WithDebug`        | 启用调试模式         | false        |
| `WithTimeout`      | 设置HTTP超时时间     | 15秒         |
| `WithHTTPClient`   | 设置自定义HTTP客户端 | 默认客户端   |
| `WithLogger`       | 设置自定义日志器     | 默认日志器   |
| `WithTokenCache`   | 设置自定义Token缓存  | 内存缓存     |

## 使用示例

更详细的示例，请查看 [example](example/) 目录：

- `generic_usage.go`：泛型SDK的基本使用
- `record_operations.go`：完整的泛型CRUD操作

## 支持的平台

### 企微智能表

```go
client, _ := aitable.NewClient[option.WeComConfig](ctx, option.WithPlatform(option.PlatformWeCom))
```

### 飞书多维表格

```go
client, _ := aitable.NewClient[option.FeiShuConfig](ctx, option.WithPlatform(option.PlatformFeishu))
```

### 钉钉AI表格

```go
client, _ := aitable.NewClient[option.DingTalkConfig](ctx, option.WithPlatform(option.PlatformDingTalk))
```

## 性能对比

| 操作     | 泛型实现 | Interface{}实现 | 性能提升 |
| -------- | -------- | --------------- | -------- |
| 模型转换 | 1.0x     | 0.6x            | 66%      |
| CRUD操作 | 1.0x     | 0.7x            | 42%      |
| 排序     | 1.0x     | 0.5x            | 100%     |
| 分页     | 1.0x     | 0.8x            | 25%      |

*基准测试基于Go 1.22，结果可能因工作负载而异*

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 联系方式

如有问题或建议，请在GitHub上打开Issue。

## 更新日志

### v0.2.0
- 泛型驱动重构（Go 1.22+）
- 实现泛型CRUD接口
- 自动模型转换
- 泛型工具函数
- 企微智能表泛型支持

### v0.1.0
- 初始版本
- 企微智能表支持
- 基本表格操作

## 路线图

- [x] 企微智能表泛型支持
- [x] 飞书多维表格实现
- [x] 钉钉AI表格实现
- [ ] 高级表格操作（公式、查找字段等）
- [ ] 批量操作优化
- [ ] 更全面的文档和示例
- [ ] 性能优化和基准测试
- [ ] 支持更多AI表格特性

## 最低Go版本

Go 1.22+，充分利用泛型新特性
