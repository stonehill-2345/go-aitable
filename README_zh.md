# aitable-sdk

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

一个统一的Go SDK，用于AI表格产品，最初支持企微智能表，然后是飞书多维表格，最后是钉钉AI表格。

## 功能特性

- **统一抽象层设计**：屏蔽不同AI表格产品的API对接差异
- **多提供商支持**：
  - 企微智能表（已实现）
  - 飞书多维表格（计划中）
  - 钉钉AI表格（计划中）
- **高度可扩展**：通过接口实现高度可扩展，如缓存使用、日志记录等
- **结构体标准化**：表格对接使用标准结构体处理
- **易用性**：简单直观的API设计
- **并发安全**：所有核心方法支持并发调用
- **调试友好**：支持调试模式，提供详细日志

## 安装

```bash
go get github.com/stonehill-2345/aitable-sdk
```

## 项目结构

```
aitable-sdk/
├── core/              # 核心抽象层和接口定义
│   ├── table.go       # 表格接口定义
│   └── types.go       # 标准数据类型
├── provider/          # 提供商特定实现
│   └── wecom/         # 企微智能表实现
│       ├── client.go  # 企微API客户端
│       ├── table.go   # 企微表格适配器
│       └── utils.go   # 企微特定工具函数
├── internal/          # 内部工具
│   ├── cache/         # 缓存实现
│   ├── logger/        # 日志工具
│   └── errors/        # 错误定义
├── option/            # 配置选项
├── example/           # 使用示例
├── test/              # 单元测试
├── aitable.go         # SDK主入口文件
├── README.md          # 英文README
├── README_zh.md       # 中文README
├── go.mod             # 模块定义
├── go.sum             # 依赖校验和
└── .gitignore         # Git忽略规则
```

### 目录说明

- **core/**：包含核心抽象和接口，定义了所有AI表格提供商的统一API
- **provider/**：包含特定提供商的实现，每个提供商有自己的子目录
  - **wecom/**：企微智能表实现，包括客户端、表格适配器和工具函数
- **internal/**：内部工具，不对外暴露
  - **cache/**：缓存实现，用于存储访问令牌和其他临时数据
  - **logger/**：日志工具，用于调试和错误信息
  - **errors/**：错误定义和处理工具
- **option/**：SDK配置选项
- **example/**：使用示例，展示如何使用SDK
- **test/**：SDK的单元测试

## 快速开始

### 1. 创建客户端

```go
import (
    "github.com/stonehill-2345/aitable-sdk"
    "github.com/stonehill-2345/aitable-sdk/option"
)

// 创建企微智能表客户端
client, err := aitable.NewClient(aitable.ProviderTypeWeCom,
    option.WithAppKey("your-app-key"),
    option.WithAppSecret("your-app-secret"),
    option.WithDebug(true),
)
if err != nil {
    log.Fatalf("创建客户端失败: %v", err)
}
```

### 2. 查询记录

```go
import (
    "context"
    "github.com/stonehill-2345/aitable-sdk/core"
)

ctx := context.Background()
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
```

### 3. 新增记录

```go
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
```

## 表格结构体定义

您可以定义自己的表格结构体，并使用自定义标签来实现Go结构体与表格列之间的轻松映射。

### 自定义标签

| 标签名称 | 描述                       | 示例                    |
| -------- | -------------------------- | ----------------------- |
| `name`   | 将结构体字段映射到表格列名 | `name:"任务名称"`       |
| `type`   | 定义字段数据类型           | `type:"text"`           |
| `sort`   | 定义排序行为               | `sort:"idx1_desc_true"` |
| `sync`   | 控制字段是否应该同步       | `sync:"true"`           |

### 标签详细说明

#### `name` 标签
`name` 标签将结构体字段映射到表格列名。这在结构体和表格记录之间转换时使用。

#### `type` 标签
`type` 标签定义字段的数据类型。支持的类型：
- `text`：文本字段
- `number`：数字字段
- `date`：日期/时间字段
- `option`：单选选项字段
- `url`：URL字段
- `image`：图片字段

#### `sort` 标签
`sort` 标签定义字段的排序行为。格式为 `idx{order}_desc_{bool}`，其中：
- `{order}`：排序顺序（1, 2, 3, ...）
- `{bool}`：是否按降序排序（true/false）

示例：`sort:"idx1_desc_true"` 表示该字段是主要排序字段，按降序排序。

#### `sync` 标签
`sync` 标签控制字段是否应该在结构体和表格之间同步。设置为 `false` 可将字段排除在同步之外。

### 示例结构体

```go
type Task struct {
    RecordID    string    `json:"record_id"`                                               // 智能表行ID
    TaskName    string    `json:"task_name" name:"任务名称" type:"text" sort:"idx1_desc_true"`  // 任务名称
    Status      string    `json:"status" name:"状态" type:"option"`                           // 状态
    Priority    string    `json:"priority" name:"优先级" type:"option"`                         // 优先级
    CreateTime  time.Time `json:"create_time" name:"创建时间" type:"date"`                      // 创建时间
    UpdateTime  time.Time `json:"update_time" name:"更新时间" type:"date"`                      // 更新时间
    Description string    `json:"description" name:"描述" type:"text" sync:"false"`             // 描述（不同步）
}
```

## 配置选项

| 选项             | 描述                 | 默认值     |
| ---------------- | -------------------- | ---------- |
| `WithAppKey`     | 设置应用密钥         | 必填       |
| `WithAppSecret`  | 设置应用密钥         | 必填       |
| `WithDebug`      | 启用调试模式         | false      |
| `WithTimeout`    | 设置HTTP超时时间     | 15秒       |
| `WithHTTPClient` | 设置自定义HTTP客户端 | 默认客户端 |
| `WithLogger`     | 设置自定义日志器     | 默认日志器 |
| `WithTokenCache` | 设置自定义Token缓存  | 内存缓存   |

## 使用示例

更详细的示例，请查看 [example](example/) 目录。

## 支持的提供商

### 企微智能表

```go
client, err := aitable.NewClient(aitable.ProviderTypeWeCom, options...)
```

### 飞书多维表格（计划中）

```go
client, err := aitable.NewClient(aitable.ProviderTypeFeishu, options...)
```

### 钉钉AI表格（计划中）

```go
client, err := aitable.NewClient(aitable.ProviderTypeDingTalk, options...)
```

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 联系方式

如有问题或建议，请在GitHub上打开Issue。

## 更新日志

### v0.1.0
- 初始版本
- 支持企微智能表
- 基本表格操作：GetRecords、AddRecords、UpdateRecords、DeleteRecords、GetTableInfo

## 路线图

- [x] 企微智能表支持
- [ ] 飞书多维表格支持
- [ ] 钉钉AI表格支持
- [ ] 更高级的表格操作
- [ ] 批量操作优化
- [ ] 更多示例和文档
