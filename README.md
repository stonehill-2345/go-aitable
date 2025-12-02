# aitable-sdk

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

A unified Go SDK for AI table products, initially supporting WeCom Smart Table, then Feishu Multi-Dimensional Table, and finally DingTalk AI Table.

## Features

- **Unified Abstraction Layer**: Shield API differences between different AI table products
- **Multi-Provider Support**: 
  - WeCom Smart Table (implemented)
  - Feishu Multi-Dimensional Table (planned)
  - DingTalk AI Table (planned)
- **Extensible Design**: Interfaces for cache, logger, HTTP client, etc.
- **Standardized Data Structures**: Consistent structs for table operations
- **Easy to Use**: Simple and intuitive API
- **Concurrent Safe**: All core methods support concurrent calls
- **Debug Friendly**: Support debug mode with detailed logs

## Installation

```bash
go get github.com/stonehill-2345/aitable-sdk
```

## Project Structure

```
aitable-sdk/
├── core/              # Core abstractions and interfaces
│   ├── table.go       # Table interface definition
│   └── types.go       # Standard data types
├── provider/          # Provider-specific implementations
│   └── wecom/         # WeCom Smart Table implementation
│       ├── client.go  # WeCom API client
│       ├── table.go   # WeCom Table adapter
│       └── utils.go   # WeCom-specific utilities
├── internal/          # Internal utilities
│   ├── cache/         # Cache implementations
│   ├── logger/        # Logging utilities
│   └── errors/        # Error definitions
├── option/            # Configuration options
├── example/           # Usage examples
├── test/              # Unit tests
├── aitable.go         # Main SDK entry point
├── README.md          # English README
├── README_zh.md       # Chinese README
├── go.mod             # Module definition
├── go.sum             # Dependency checksums
└── .gitignore         # Git ignore rules
```

### Directory Explanation

- **core/**: Contains the core abstractions and interfaces that define the unified API for all AI table providers.
- **provider/**: Contains provider-specific implementations. Each provider has its own subdirectory.
  - **wecom/**: WeCom Smart Table implementation, including client, table adapter, and utilities.
- **internal/**: Internal utilities that are not part of the public API.
  - **cache/**: Cache implementations for storing access tokens and other temporary data.
  - **logger/**: Logging utilities for debug and error messages.
  - **errors/**: Error definitions and handling utilities.
- **option/**: Configuration options for the SDK.
- **example/**: Usage examples showing how to use the SDK.
- **test/**: Unit tests for the SDK.

## Quick Start

### 1. Create Client

```go
import (
    "github.com/stonehill-2345/aitable-sdk"
    "github.com/stonehill-2345/aitable-sdk/option"
)

// Create WeCom Smart Table client
client, err := aitable.NewClient(aitable.ProviderTypeWeCom,
    option.WithAppKey("your-app-key"),
    option.WithAppSecret("your-app-secret"),
    option.WithDebug(true),
)
if err != nil {
    log.Fatalf("Failed to create client: %v", err)
}
```

### 2. Query Records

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
            FieldName: "CreateTime",
            Desc:      true,
        },
    },
    Filter: []core.Filter{
        {
            FieldName: "Status",
            Operator:  core.FilterOpEq,
            Value:     "InProgress",
        },
    },
}

getResp, err := client.GetRecords(ctx, getReq)
if err != nil {
    log.Fatalf("Failed to get records: %v", err)
}
```

### 3. Add Records

```go
addReq := &core.AddRecordsRequest{
    DocID:   "your-doc-id",
    SheetID: "your-sheet-id",
    Records: []core.Record{
        {
            Values: map[string]interface{}{
                "TaskName": "Test Task",
                "Status":   "InProgress",
                "Priority": "High",
            },
        },
    },
}

addResp, err := client.AddRecords(ctx, addReq)
if err != nil {
    log.Fatalf("Failed to add records: %v", err)
}
```

## Table Struct Definition

You can define your own table structs with custom tags for easy mapping between your Go structs and table columns.

### Custom Tags

| Tag Name | Description | Example |
|----------|-------------|---------|
| `name`   | Maps struct field to table column name | `name:"Task Name"` |
| `type`   | Defines field data type | `type:"text"` |
| `sort`   | Defines sorting behavior | `sort:"idx1_desc_true"` |
| `sync`   | Controls whether the field should be synchronized | `sync:"true"` |

### Tag Details

#### `name` Tag
The `name` tag maps a struct field to a table column name. This is used when converting between structs and table records.

#### `type` Tag
The `type` tag defines the data type of the field. Supported types:
- `text`: Text field
- `number`: Numeric field
- `date`: Date/time field
- `option`: Single-select option field
- `url`: URL field
- `image`: Image field

#### `sort` Tag
The `sort` tag defines the sorting behavior for the field. The format is `idx{order}_desc_{bool}`, where:
- `{order}`: Sort order (1, 2, 3, ...)
- `{bool}`: Whether to sort in descending order (true/false)

Example: `sort:"idx1_desc_true"` means this field is the primary sort field, sorted in descending order.

#### `sync` Tag
The `sync` tag controls whether the field should be synchronized between your struct and the table. Set to `false` to exclude a field from synchronization.

### Example Struct

```go
type Task struct {
    RecordID    string    `json:"record_id"`
    TaskName    string    `json:"task_name" name:"Task Name" type:"text" sort:"idx1_desc_true"`
    Status      string    `json:"status" name:"Status" type:"option"`
    Priority    string    `json:"priority" name:"Priority" type:"option"`
    CreateTime  time.Time `json:"create_time" name:"Create Time" type:"date"`
    UpdateTime  time.Time `json:"update_time" name:"Update Time" type:"date"`
    Description string    `json:"description" name:"Description" type:"text" sync:"false"`
}
```

## Configuration Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithAppKey` | Sets the application key | Required |
| `WithAppSecret` | Sets the application secret | Required |
| `WithDebug` | Enables debug mode | false |
| `WithTimeout` | Sets HTTP timeout | 15s |
| `WithHTTPClient` | Sets custom HTTP client | Default client |
| `WithLogger` | Sets custom logger | Default logger |
| `WithTokenCache` | Sets custom token cache | Memory cache |

## Usage Examples

For more detailed examples, please check the [example](example/) directory.

## Supported Providers

### WeCom Smart Table

```go
client, err := aitable.NewClient(aitable.ProviderTypeWeCom, options...)
```

### Feishu Multi-Dimensional Table (Planned)

```go
client, err := aitable.NewClient(aitable.ProviderTypeFeishu, options...)
```

### DingTalk AI Table (Planned)

```go
client, err := aitable.NewClient(aitable.ProviderTypeDingTalk, options...)
```

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Contact

If you have any questions or suggestions, please open an issue on GitHub.

## Changelog

### v0.1.0
- Initial release
- Support for WeCom Smart Table
- Basic table operations: GetRecords, AddRecords, UpdateRecords, DeleteRecords, GetTableInfo

## Roadmap

- [x] WeCom Smart Table support
- [ ] Feishu Multi-Dimensional Table support
- [ ] DingTalk AI Table support
- [ ] More advanced table operations
- [ ] Batch operations optimization
- [ ] More examples and documentation
