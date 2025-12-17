# go-aitable

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org/doc/go1.22)

[中文](./README.md) | [English](./README_en.md)

A unified Go SDK for AI table products, powered by Go Generics (1.22+), supporting WeCom Smart Table, Feishu Multi-Dimensional Table, and DingTalk AI Table with "one definition, multi-platform adaptation" design.

## Features

- **Generic-Driven Design**: All core interfaces built with Go generics (1.22+)
- **Multi-Platform Support**: 
  - WeCom Smart Table (basic operations implemented)
  - Feishu Multi-Dimensional Table (Todo...)
  - DingTalk AI Table (Todo...)
- **Unified CRUD Operations**: Generic RecordService for all business models
- **Direct Model Mapping**: Tag-based field mapping for business models
- **Extensible Design**: Support for custom cache, logger, HTTP client, etc.
- **Auto Platform Registration**: Platforms auto-register through init functions
- **Tag-Based Mapping**: Flexible field mapping using struct tags
- **Well-Tested**: Comprehensive test coverage for core functionality

## Project Structure

```
go-aitable/
├── aitable.go         # Main SDK entry point
├── core/              # Core interfaces and type definitions
│   ├── api/           # Platform adapter and registry interfaces
│   ├── option/        # Configuration options
│   ├── error.go       # Unified error definition
│   ├── platform.go    # Platform constants and types
│   └── types.go       # Core type definitions
├── platforms/         # Platform-specific implementations
│   ├── common/        # Platform common utilities
│   ├── dingtalk/      # DingTalk AI Table implementation
│   ├── feishu/        # Feishu Multi-Dimensional Table implementation
│   └── wecom/         # WeCom Smart Table implementation
├── internal/          # Internal utilities
│   ├── cache/         # Cache implementations
│   ├── errors/        # Error definitions
│   ├── logger/        # Logging utilities
│   └── utils/         # Common utilities
├── examples/          # Usage examples
├── test/              # Test files
├── README.md          # Chinese documentation
├── README_en.md       # English documentation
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

## Quick Start

### 1. Install SDK

```sh
go get github.com/stonehill-2345/go-aitable
```

### 2. Define Business Model

```go
import "time"

// Task is a business model representing a task in the AI table
type Task struct {
	RecordID  string            `json:"record_id"`                                               // AI table row ID
	UserID    float64           `json:"uid" name:"用户ID" type:"number" sort:"idx1_desc_true"`     // User ID
	UserName  string            `json:"user_name" name:"用户名" type:"text"`                        // User name
	AvatarURL []core.ImageValue `json:"avatar_url" name:"头像" type:"image"`                       // User avatar
	Gender    string            `json:"gender" name:"性别" type:"option"`                          // Gender, options: Male,Female,Unknown
	Age       float64           `json:"age" name:"年龄" type:"number"`                             // Age
	Hobby     []string          `json:"hobby" name:"爱好" type:"option"`                           // Hobbies, options: Basketball,Soccer,Running
	DataTime  time.Time         `json:"data_time" name:"录入日期" type:"date" sort:"idx2_desc_true"` // Date
	Remark    string            `json:"remark" name:"备注" type:"text"`                            // Remarks
}

// Implement BusinessModel constraint (required for all business models)
func (t *Task) GetRecordID() string { return t.RecordID }
func (t *Task) SetRecordID(id string) { t.RecordID = id }
func (t *Task) IsBusinessModel() {} // Empty method for constraint only
```

### 3. Create Client and Use RecordService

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

    // Get generic RecordService for Task model from client
    taskService, err := aitable.GetRecordService[*Task](client)
    if err != nil {
        panic(err)
    }

    // Create a new task
	newTask := &Task{
		UserID:    1001,
		UserName:  "zhangsan",
		Gender:    "男",
		Hobby:     []string{"篮球", "足球"},
		Age:       30,
		AvatarURL: []core.ImageValue{{URL: "https://lf-flow-web-cdn.doubao.com/obj/flow-doubao/doubao/chat/static/image/logo-icon-white-bg.72df0b1a.png"}},
		DataTime:  time.Now(),
		Remark:    "这个用户很有才华2",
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

## Business Model Tags

The SDK uses struct tags to map business model fields to AI table columns. Here's a detailed explanation of each tag:

| Tag Name | Description                                                                   | Example                 | Required |
| -------- | ----------------------------------------------------------------------------- | ----------------------- | -------- |
| `name`   | Maps struct field to AI table column name (case-sensitive for some platforms) | `name:"任务名称"`       | Yes      |
| `type`   | Defines the field data type (text, number, date, option, image, etc.)         | `type:"text"`           | Yes      |
| `sort`   | Defines sorting behavior for the field                                        | `sort:"idx1_desc_true"` | No       |
| `sync`   | Controls whether the field should be synchronized between model and table     | `sync:"true"`           | No       |

### Supported Field Types

| Type     | Description                   | Platform Support |
| -------- | ----------------------------- | ---------------- |
| `text`   | Text field                    | All platforms    |
| `number` | Numeric field (float)         | All platforms    |
| `date`   | Date and time field           | All platforms    |
| `option` | Single/Multiple option field  | All platforms    |
| `image`  | Image field (URL or binary)   | All platforms    |
| `url`    | URL field (supports multiple) | All platforms    |


## Supported Platforms

### WeCom Smart Table

Smart document operation effects:
[【WeCom Document】【Example】WeCom Smart Table](https://doc.weixin.qq.com/smartsheet/s3_AIwAIxRYAP0CN54F9pnZrQf0r2qZp_a?scode=AGEAtQdGAEYgp1nli0AbQAogZ1AKc&tab=q979lj)

![WeCom Smart Table Operation Effects](./images/企微智能表示例.png)

### Feishu Multi-Dimensional Table

```go
// Todo...
```

### DingTalk AI Table

```go
// Todo...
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


### Record Options

Record options allow you to customize record operations:

| Option             | Description                                    | Default |
| ------------------ | ---------------------------------------------- | ------- |
| `PageSize`         | Number of records per page for query results   | 100     |
| `PageNum`          | Page number for query results                  | 1       |
| `ZeroUpdateFields` | Fields to update even if they have zero values | -       |
| `NeedTotal`        | Whether to return total record count           | true    |
| `Fields`           | Specific fields to include in results          | All     |

## Testing

### Environment Variables

The test files use environment variables for configuration. Create a `.env` file in the project root directory with the following content:

```
# WeCom Configuration
WECOM_CORP_ID=your_wecom_corp_id
WECOM_SECRET_KEY=your_wecom_secret_key
WECOM_APP_SECRET=your_wecom_app_secret

# Document and Sheet Configuration
WECOM_DOC_ID=your_wecom_doc_id
WECOM_SHEET_ID=your_wecom_sheet_id
WECOM_TEST_RECORD_ID=your_wecom_test_record_id

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=your_redis_password
```

A sample `.env.example` file is provided for reference.

## Minimum Go Version

Go 1.22+ required for full generic support

## License

Apache 2.0 License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Contact

If you have any questions or suggestions, please open an issue on GitHub.

## Roadmap

- [x] WeCom Smart Table generic support (basic features)
- [ ] Feishu Multi-Dimensional Table implementation
- [ ] DingTalk AI Table implementation
- [ ] Advanced table operations (user operations, AI integration features, etc.)
- [ ] Performance optimization and benchmarking
