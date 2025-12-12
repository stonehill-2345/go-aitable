# go-aitable

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org/doc/go1.22)

A unified Go SDK for AI table products, powered by Go Generics (1.22+), supporting WeCom Smart Table, Feishu Multi-Dimensional Table, and DingTalk AI Table with "one definition, multi-platform adaptation" design.

## Core Advantages

- **Unified CRUD**: Single implementation for all platforms, eliminating platform-specific code duplication
- **Easy Extension**: Add new business models or platforms without modifying core logic
- **Generic-Driven**: Leverage Go generics for type-safe and flexible API design
- **One Definition, Multi-Platform**: Define your business model once, use it across all supported platforms

## Features

- **Generic-Driven Design**: All core interfaces built with Go generics (1.22+)
- **Multi-Platform Support**: 
  - WeCom Smart Table (basic operations implemented)
  - Feishu Multi-Dimensional Table (basic framework implemented)
  - DingTalk AI Table (basic framework implemented)
- **Unified CRUD Operations**: Generic RecordService for all business models
- **Direct Model Mapping**: Tag-based field mapping for business models
- **Extensible Design**: Interfaces for cache, logger, HTTP client, etc.
- **Concurrent Safe**: All core methods support concurrent calls
- **Debug Friendly**: Support debug mode with detailed logs
- **Auto Platform Registration**: Platforms auto-register through init functions
- **Tag-Based Mapping**: Flexible field mapping using struct tags
- **Multi-Model Support**: Switch between different business models seamlessly
- **Comprehensive Error Handling**: Unified error type with standardized error codes
- **Configurable**: Multiple configuration options for customization
- **Well-Tested**: Comprehensive test coverage for core functionality

## Project Structure

```
go-aitable/
├── aitable.go         # Main SDK entry point
├── core/              # Core interfaces and types
│   ├── api/           # Platform adapter and registry interfaces
│   ├── client.go      # Core client implementation
│   ├── error.go       # Unified error definitions
│   ├── option/        # Configuration options
│   ├── platform.go    # Platform constants and types
│   ├── record_service.go # Generic CRUD interface
│   ├── table_service.go   # Generic table interface
│   └── types.go       # Core type definitions
├── platforms/         # Platform-specific implementations
│   ├── common/        # Common utilities for platforms
│   │   └── mapper/    # Field mapping utilities
│   ├── dingtalk/      # DingTalk AI Table implementation
│   │   ├── adapter/   # DingTalk adapter implementation
│   │   ├── client.go  # DingTalk client
│   │   ├── record.go  # DingTalk record operations
│   │   └── table.go   # DingTalk table operations
│   ├── feishu/        # Feishu Multi-Dimensional Table implementation
│   │   ├── adapter/   # Feishu adapter implementation
│   │   ├── client.go  # Feishu client
│   │   ├── record.go  # Feishu record operations
│   │   └── table.go   # Feishu table operations
│   └── wecom/         # WeCom Smart Table implementation
│       ├── adapter/   # WeCom adapter implementation
│       ├── auth.go    # WeCom authentication
│       ├── client.go  # WeCom client
│       ├── record.go  # WeCom record operations
│       ├── table.go   # WeCom table operations
│       ├── types.go   # WeCom specific types
│       └── utils.go   # WeCom utilities
├── pkg/               # Package utilities
│   ├── cache/         # Cache implementations
│   ├── errors/        # Error definitions
│   ├── logger/        # Logging utilities
│   └── utils/         # Common utilities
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

```mermaid
flowchart TD
    A[User Application] --> B[aitable.Client]
    B --> C[core/api.Client]
    C --> D[core/api.PlatformRegistry]
    D --> E[core/api.PlatformAdapter]
    E --> F[platforms/wecom/adapter.WeComAdapter]
    E --> G[platforms/feishu/adapter.FeiShuAdapter]
    E --> H[platforms/dingtalk/adapter.DingTalkAdapter]
    F --> I[platforms/wecom/Table Adapter]
    G --> J[platforms/feishu/Table Adapter]
    H --> K[platforms/dingtalk/Table Adapter]
    I --> L[platforms/wecom/Record Adapter]
    J --> M[platforms/feishu/Record Adapter]
    K --> N[platforms/dingtalk/Record Adapter]
```

### Key Components

- **Core Client**: Main entry point, handles client creation and configuration
- **Platform Registry**: Manages platform adapters, supports dynamic registration through init functions
- **Platform Adapter**: Encapsulates platform-specific logic, implements core interfaces for each platform
- **Service Adapters**: Table and Record service implementations for each platform
- **Common Mapper**: Tag-based field mapping utilities for business models
- **Platform Clients**: Specific client implementations for each platform
- **Platform Services**: Platform-specific table and record operations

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
import (
    "time"
    "github.com/stonehill-2345/go-aitable/core"
)

// Task is a business model representing a task in the AI table
type Task struct {
	RecordID  string            `json:"record_id"                                               // AI table row ID`
	UserID    float64           `json:"uid" name:"用户ID" type:"number" sort:"idx1_desc_true"     // User ID`
	UserName  string            `json:"user_name" name:"用户名" type:"text"                        // User name`
	AvatarURL []core.ImageValue `json:"avatar_url" name:"头像" type:"image"                       // User avatar`
	Gender    string            `json:"gender" name:"性别" type:"option"                          // Gender, options: Male,Female,Unknown
	Age       float64           `json:"age" name:"年龄" type:"number"                             // Age
	Hobby     []string          `json:"hobby" name:"爱好" type:"option"                           // Hobbies, options: Basketball,Soccer,Running
	DataTime  time.Time         `json:"data_time" name:"录入日期" type:"date" sort:"idx2_desc_true" // Date
	Remark    string            `json:"remark" name:"备注" type:"text"                            // Remarks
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
    "github.com/stonehill-2345/go-aitable/core/api"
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

    // Get generic RecordService for Task model using GetGenericRecordService
    taskService, err := aitable.GetGenericRecordService[*Task](
        ctx,
        option.WithPlatform(option.PlatformWeCom),
        option.WithWeComAuth("your-corp-id", "your-app-secret"),
    )
    if err != nil {
        panic(err)
    }

    // Create a new task
	newTask := &Task{
		UserID:    1001,
		UserName:  "zhangsan",
		Gender:    "Male",
		Hobby:     []string{"Basketball", "Soccer"},
		Age:       30,
		AvatarURL: []core.ImageValue{{URL: "https://lf-flow-web-cdn.doubao.com/obj/flow-doubao/doubao/chat/static/image/logo-icon-white-bg.72df0b1a.png"}},
		DataTime:  time.Now(),
		Remark:    "This user is very talented",
	}

    // Create record request
    createReq := &api.CreateRecordsRequest[*Task]{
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
    newTask.UserName = "Updated User Name"
    newTask.Age = 31

    updateReq := &api.UpdateRecordsRequest[*Task]{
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
    deleteReq := &api.DeleteRecordsRequest{
        DocID:     "your-doc-id",
        SheetID:   "your-sheet-id",
        RecordIDs: []string{newTask.RecordID},
    }

    err = taskService.DeleteRecords(ctx, deleteReq)
    if err != nil {
        panic(err)
    }
    fmt.Println("Deleted record successfully")

    // Query records
    queryReq := &api.GetRecordsRequest{
        DocID:   "your-doc-id",
        SheetID: "your-sheet-id",
        Options: &option.RecordOptions{
            PageSize: 10,
            PageNum:  1,
        },
    }

    queryResp, err := taskService.GetRecords(ctx, queryReq)
    if err != nil {
        panic(err)
    }

    fmt.Printf("Found %d records out of %d total\n", len(queryResp.Records), queryResp.Total)
    for _, task := range queryResp.Records {
        fmt.Printf("Task: ID=%s, UserName=%s, Age=%f\n", task.RecordID, task.UserName, task.Age)
    }
}
```

### 3. Switch Between Business Models

```go
// Get RecordService for Product model
productService, err := aitable.GetGenericRecordService[*Product](
    ctx,
    option.WithPlatform(option.PlatformWeCom),
    option.WithWeComAuth("your-corp-id", "your-app-secret"),
)
if err != nil {
    panic(err)
}

// Now you can use productService to perform CRUD operations on Product records
// productService.CreateRecords(...)
// productService.GetRecords(...)
// productService.UpdateRecords(...)
// productService.DeleteRecords(...)
```

## Business Model Tags

The SDK uses struct tags to map business model fields to AI table columns. Here's a detailed explanation of each tag:

| Tag Name | Description                                                                   | Example                 | Required |
| -------- | ----------------------------------------------------------------------------- | ----------------------- | -------- |
| `name`   | Maps struct field to AI table column name (case-sensitive for some platforms) | `name:"Task Name"`      | Yes      |
| `type`   | Defines the field data type (text, number, date, option, image, etc.)         | `type:"text"`           | Yes      |
| `sort`   | Defines sorting behavior for the field                                        | `sort:"idx1_desc_true"` | No       |
| `sync`   | Controls whether the field should be synchronized between model and table     | `sync:"true"`           | No       |
| `json`   | JSON tag for field serialization (used internally by the SDK)                 | `json:"task_name"`      | Yes      |

### Supported Field Types

| Type     | Description                 | Platform Support |
| -------- | --------------------------- | ---------------- |
| `text`   | Text field                  | All platforms    |
| `number` | Numeric field (int, float)  | All platforms    |
| `date`   | Date and time field         | All platforms    |
| `option` | Single option field         | All platforms    |
| `multi`  | Multiple option field       | All platforms    |
| `image`  | Image field (URL or binary) | All platforms    |
| `user`   | User field                  | WeCom, Feishu    |
| `file`   | File field                  | WeCom, Feishu    |

### Best Practices for Business Models

1. **Always implement the BusinessModel interface**:
   ```go
   func (t *Task) GetRecordID() string   { return t.RecordID }
   func (t *Task) SetRecordID(id string) { t.RecordID = id }
   func (t *Task) IsBusinessModel()      {} // Empty method for constraint only
   ```

2. **Use consistent naming conventions**:
   - Keep field names descriptive but concise
   - Use camelCase for struct fields
   - Match the `name` tag with the actual column name in the AI table

3. **Choose appropriate field types**:
   - Use `number` for numeric values
   - Use `date` for time.Time fields
   - Use `option` for single-choice fields
   - Use `multi` for multi-choice fields

4. **Use RecordID as the primary key**:
   - Always include a `RecordID` field with type `text`
   - Let the AI table generate the RecordID for new records

5. **Add appropriate JSON tags**:
   - Use JSON tags for proper serialization
   - Match JSON tag names with field names (optional but recommended)

## Supported Platforms

For more detailed examples, please check the [examples](examples/) directory, including:

- `wecom_aitable.go`: WeCom Smart Table usage example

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

The SDK provides various configuration options to customize its behavior. Here's a detailed explanation of each option:

| Option              | Description                                                  | Default           | Required |
| ------------------- | ------------------------------------------------------------ | ----------------- | -------- |
| `WithPlatform`      | Sets the platform type (WeCom, Feishu, DingTalk)             | -                 | Yes      |
| `WithWeComAuth`     | Sets WeCom authentication credentials (CorpID, AppSecret)    | -                 | WeCom    |
| `WithFeiShuAuth`    | Sets Feishu authentication credentials (AppID, AppSecret)    | -                 | Feishu   |
| `WithDingTalkAuth`  | Sets DingTalk authentication credentials (AppKey, AppSecret) | -                 | DingTalk |
| `WithDebug`         | Enables debug mode with detailed logs                        | false             | No       |
| `WithTimeout`       | Sets HTTP timeout for API requests                           | 15s               | No       |
| `WithHTTPClient`    | Sets custom HTTP client for API requests                     | Default Go client | No       |
| `WithLogger`        | Sets custom logger implementation                            | Default logger    | No       |
| `WithLoggerLevel`   | Sets logger level (debug, info, warn, error)                 | info              | No       |
| `WithTokenCache`    | Sets custom token cache implementation                       | Memory cache      | No       |
| `WithRecordOptions` | Sets default record options for all record operations        | Default options   | No       |

### Example Configuration

```go
import (
    "context"
    "time"
    "net/http"
    
    "github.com/stonehill-2345/go-aitable"
    "github.com/stonehill-2345/go-aitable/core/option"
)

func main() {
    ctx := context.Background()
    
    // Create custom HTTP client with longer timeout
    customHTTPClient := &http.Client{
        Timeout: 30 * time.Second,
    }
    
    // Configure and create client with multiple options
    client, err := aitable.NewClient(
        ctx,
        option.WithPlatform(option.PlatformWeCom),
        option.WithWeComAuth("your-corp-id", "your-app-secret"),
        option.WithDebug(true),
        option.WithTimeout(30 * time.Second),
        option.WithHTTPClient(customHTTPClient),
        option.WithLoggerLevel(option.LoggerLevelDebug),
    )
    if err != nil {
        panic(err)
    }
}
```

### Record Options

Record options allow you to customize record operations:

| Option             | Description                                    | Default |
| ------------------ | ---------------------------------------------- | ------- |
| `PageSize`         | Number of records per page for query results   | 100     |
| `PageNum`          | Page number for query results                  | 1       |
| `ZeroUpdateFields` | Fields to update even if they have zero values | -       |
| `NeedTotal`        | Whether to return total record count           | true    |
| `Fields`           | Specific fields to include in results          | All     |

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
