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

## Project Structure

```
go-aitable/
├── aitable.go         # Main SDK entry point
├── core/              # Core interfaces and types
│   ├── api.go         # Platform adapter and registry interfaces
│   ├── client.go      # Core client implementation
│   ├── error.go       # Unified error definitions
│   ├── option/        # Configuration options
│   ├── platform.go    # Platform constants and types
│   ├── record_service.go # Generic CRUD interface
│   ├── table_service.go   # Generic table interface
│   └── types.go       # Core type definitions
├── adapter/           # Platform adapter implementations
│   └── wecom/         # WeCom Smart Table adapter
├── pkg/               # Package utilities
│   ├── cache/         # Cache implementations
│   ├── errors/        # Error definitions
│   ├── logger/        # Logging utilities
│   └── utils/         # Common utilities
├── provider/          # Deprecated, use adapter/ instead
│   ├── wecom/         # Deprecated, use adapter/wecom/ instead
│   ├── feishu/        # Feishu Multi-Dimensional Table implementation (deprecated)
│   └── dingtalk/      # DingTalk AI Table implementation (deprecated)
├── factory/           # Deprecated, use core.PlatformRegistry instead
├── examples/          # Usage examples
├── test/              # Test files
├── README.md          # English README
├── README_zh.md       # Chinese README
├── .golangci.yml      # Lint configuration
├── go.mod             # Module definition
└── go.sum             # Dependency checksums
```

## Architecture

### Core Design Principles

- **Interface-Oriented**: All components communicate through interfaces
- **Adapter Pattern**: Platform-specific implementations are encapsulated in adapters
- **Registry Pattern**: Platform adapters are registered and managed through a central registry
- **Generic-Driven**: Core services use generics for type safety and flexibility

### Component Relationships

```
┌─────────────────────────────────────────────────────────────────┐
│                         User Application                        │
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

### Key Components

- **Core Client**: Main entry point, handles client creation and configuration
- **Platform Registry**: Manages platform adapters, supports dynamic registration
- **Platform Adapter**: Encapsulates platform-specific logic, implements core interfaces
- **Service Adapters**: Table and Record service implementations for each platform

## Migration Guide

### From v0.1.0 to v0.2.0

1. **Package Structure Changes**:
   - Platform implementations moved from `provider/` to `adapter/`
   - Factory pattern replaced with `core.PlatformRegistry`
   - Generic type aliases removed due to Go restrictions

2. **API Changes**:
   - `GetRecordServiceFromClient` remains but uses adapter pattern internally
   - `NewClient` now returns `*aitable.Client` instead of core client
   - Generic type parameters must be explicitly specified

3. **Platform Registration**:
   - Platforms are now auto-registered through adapter init functions
   - No need to manually register platforms

4. **Error Handling**:
   - Unified error type `core.Error` with standardized error codes
   - Improved error messages and debugging information

5. **Configuration**:
   - No changes to configuration options
   - All existing options continue to work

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
    taskService, err := aitable.GetRecordServiceFromClient[*Task](client)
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

### 3. Advanced Usage with Generic Record Service

```go
// Using GetGenericRecordService for direct service creation
taskService, err := aitable.GetGenericRecordService[*Task](
    ctx,
    option.WithPlatform(option.PlatformWeCom),
    option.WithWeComAuth("your-corp-id", "your-app-secret"),
)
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

### v0.2.0
- Refactored architecture to use adapter pattern
- Moved platform implementations from `provider/` to `adapter/`
- Replaced factory pattern with `core.PlatformRegistry`
- Added unified error handling with standardized error codes
- Improved documentation with architecture and migration guide
- Added lint configuration for better code quality
- Fixed various bugs and improved performance

### v0.1.0
- Initial release
- WeCom Smart Table support
- Basic table operations

## Roadmap

- [x] WeCom Smart Table generic support (basic features)
- [x] Refactor to adapter pattern
- [ ] Feishu Multi-Dimensional Table implementation
- [ ] DingTalk AI Table implementation
- [ ] Advanced table operations (formulas, lookup fields, etc.)
- [ ] Batch operation optimization
- [ ] More comprehensive documentation and examples
- [ ] Performance optimization and benchmarking
