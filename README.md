# go-aitable

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org/doc/go1.22)

A unified Go SDK for AI table products, powered by Go Generics (1.22+), supporting WeCom Smart Table, Feishu Multi-Dimensional Table, and DingTalk AI Table with "one definition, multi-platform adaptation" design.

## Core Advantages

- **Unified CRUD**: Single implementation for all platforms, no platform-specific code duplication
- **Easy Extension**: Add new business models or platforms without modifying core logic

## Features

- **Generic-Driven Design**: All core interfaces built with Go generics (1.22+)
- **Multi-Provider Support**: 
  - WeCom Smart Table (basic operations implemented)
  - Feishu Multi-Dimensional Table (not implemented)
  - DingTalk AI Table (not implemented)
- **Unified CRUD Operations**: Generic RecordService for all business models
- **Direct Model Mapping**: Tag-based field mapping for business models
- **Extensible Design**: Interfaces for cache, logger, HTTP client, etc.
- **Concurrent Safe**: All core methods support concurrent calls
- **Debug Friendly**: Support debug mode with detailed logs

## WeCom Authorization

WeCom Smart Table application authorization needs to be completed in the WeCom Smart Table management background. Please refer to the [WeCom Smart Table Application Authorization Documentation](https://doc.weixin.qq.com/smartsheet/s3_AIwAIxRYAP0CNl0fWP2hTSV2zoDWH_a?scode=AGEAtQdGAEYb214YmtAIwAIxRYAP0) for configuration.

When calling WeCom-related interfaces, you need to use the enterprise ID (corpid) and application secret to obtain an access_token. For how to obtain corpid, please refer to [Terminology Explanation - corpid](https://developer.work.weixin.qq.com/document/path/90665#corpid). For how to obtain secret, please refer to [Terminology Explanation - secret](https://developer.work.weixin.qq.com/document/path/90665#secret).

Note: **Calling WeChat Work interfaces requires configuring trusted IPs in the WeChat Work backend, and only configured IPs can call WeChat Work interfaces.**

## Installation

```bash
go get github.com/stonehill-2345/go-aitable
```

## Project Structure

```
go-aitable/
├── aitable.go         # Main SDK entry point
├── core/              # Core interfaces and types
│   ├── option/        # Configuration options
│   ├── record_service.go # Generic CRUD interface
│   ├── table_service.go   # Generic table interface
│   └── types.go       # Core type definitions
├── pkg/               # Package utilities
│   ├── cache/         # Cache implementations
│   ├── errors/        # Error definitions
│   ├── logger/        # Logging utilities
│   └── utils/         # Common utilities
├── provider/          # Provider-specific implementations
│   ├── wecom/         # WeCom Smart Table implementation
│   ├── feishu/        # Feishu Multi-Dimensional Table implementation
│   └── dingtalk/      # DingTalk AI Table implementation
├── examples/          # Usage examples
├── test/              # Test files
├── README.md          # English README
├── README_zh.md       # Chinese README
├── go.mod             # Module definition
└── go.sum             # Dependency checksums
```

## Quick Start

### 1. Define Your Business Model

```go
import "time"

// Task is a business model representing a task in the AI table
type Task struct {
    RecordID    string    `json:"record_id" name:"记录ID" type:"text"`
    TaskName    string    `json:"task_name" name:"任务名称" type:"text"`
    Status      string    `json:"status" name:"状态" type:"option"`
    Priority    string    `json:"priority" name:"优先级" type:"option"`
    CreateTime  time.Time `json:"create_time" name:"创建时间" type:"date"`
    UpdateTime  time.Time `json:"update_time" name:"更新时间" type:"date"`
}

// Implement BusinessModel constraint (required for all business models)
func (t *Task) GetRecordID() string { return t.RecordID }
func (t *Task) SetRecordID(id string) { t.RecordID = id }
func (t *Task) IsBusinessModel() {} // Empty method for constraint only
```

### 2. Create Client and Use RecordService

```go
import (
    "context"
    "fmt"
    "github.com/stonehill-2345/go-aitable"
    "github.com/stonehill-2345/go-aitable/core/option"
)

func main() {
    ctx := context.Background()

    // Create WeCom client
    client, err := aitable.NewClient(
        ctx,
        option.WithPlatform(option.PlatformWeCom),
        option.WithWeComAuth("your-corp-id", "your-app-secret"),
    )
    if err != nil {
        panic(err)
    }

    // Get generic RecordService for Task model
    taskService, err := client.GetRecordService[*Task]()
    if err != nil {
        panic(err)
    }

    // Create a new task
    newTask := &Task{
        TaskName: "New Task",
        Status:   "InProgress",
        Priority: "High",
    }

    // Create record request
    createReq := &aitable.CreateRecordsRequest[*Task]{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Records: []*Task{newTask},
    }

    // Add record
    createResp, err := taskService.CreateRecords(ctx, createReq)
    if err != nil {
        panic(err)
    }

    fmt.Printf("Created records with IDs: %v\n", createResp.RecordIDs)

    // Update record
    newTask.RecordID = createResp.RecordIDs[0]
    newTask.TaskName = "Updated Task"
    newTask.Status = "Completed"

    updateReq := &aitable.UpdateRecordsRequest[*Task]{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Records: []*Task{newTask},
    }

    err = taskService.UpdateRecords(ctx, updateReq)
    if err != nil {
        panic(err)
    }
    fmt.Println("Updated record successfully")

    // Delete record
    deleteReq := &aitable.DeleteRecordsRequest{
        DocID:     "your-doc-id",
        SheetID:   "your-sheet-id",
        RecordIDs: []string{newTask.RecordID},
    }

    err = taskService.DeleteRecords(ctx, deleteReq)
    if err != nil {
        panic(err)
    }
    fmt.Println("Deleted record successfully")
}
```

## Business Model Tags

| Tag Name | Description                                       | Example                 |
| -------- | ------------------------------------------------- | ----------------------- |
| `name`   | Maps struct field to table column name            | `name:"Task Name"`      |
| `type`   | Defines field data type                           | `type:"text"`           |
| `sort`   | Defines sorting behavior                          | `sort:"idx1_desc_true"` |
| `sync`   | Controls whether the field should be synchronized | `sync:"true"`           |

## Supported Platforms

### WeCom Smart Table

```go
client, err := aitable.NewClient(
    ctx,
    option.WithPlatform(option.PlatformWeCom),
    option.WithWeComAuth("corp_id", "app_secret"),
)
```

### Feishu Multi-Dimensional Table

```go
// Todo
```

### DingTalk AI Table

```go
// Todo
```

## Configuration Options

| Option             | Description                  | Default               |
| ------------------ | ---------------------------- | --------------------- |
| `WithPlatform`     | Sets the platform type       | Required              |
| `WithWeComAuth`    | Sets WeCom authentication    | Required for WeCom    |
| `WithFeiShuAuth`   | Sets Feishu authentication   | Required for Feishu   |
| `WithDingTalkAuth` | Sets DingTalk authentication | Required for DingTalk |
| `WithDebug`        | Enables debug mode           | false                 |
| `WithTimeout`      | Sets HTTP timeout            | 15s                   |
| `WithHTTPClient`   | Sets custom HTTP client      | Default client        |
| `WithLogger`       | Sets custom logger           | Default logger        |
| `WithTokenCache`   | Sets custom token cache      | Memory cache          |

## Usage Examples

For more detailed examples, please check the [examples](examples/) directory, including:

- `wecom_aitable.go`: WeCom Smart Table usage example

## Minimum Go Version

Go 1.22+ required for full generic support

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Contact

If you have any questions or suggestions, please open an issue on GitHub.

## Changelog

### v0.1.0
- Initial release
- WeCom Smart Table support
- Basic table operations

## Roadmap

- [x] WeCom Smart Table generic support (basic features)
- [ ] Feishu Multi-Dimensional Table implementation
- [ ] DingTalk AI Table implementation
- [ ] Advanced table operations (formulas, lookup fields, etc.)
- [ ] Batch operation optimization
- [ ] More comprehensive documentation and examples
- [ ] Performance optimization and benchmarking
