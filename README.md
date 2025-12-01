# smartable-sdk

smartable-sdk 是基于企业微信文档-智能表格 API 封装的 SDK，提供了简单易用的方法来操作智能表格。

详细官方文档参考 [企业微信文档-智能表格 API](https://developer.work.weixin.qq.com/document/path/97392)。

# 前置步骤
使用的【应用身份】访问/编辑智能表格，需要先在企业微信中创建一个应用，获取到应用的 `access_token` 。
1、在企业微信中创建一个应用，获取到应用的 `agent_id` 和 `secret` 。
2、使用 `agent_id` 和 `secret` 调用 [企业微信文档-获取应用 access_token](https://developer.work.weixin.qq.com/document/path/91039) 接口，获取到应用的 `access_token` 。


# 使用说明

## 1、初始化
在使用 SDK 之前，需要先初始化一个 `SmartableClient` 实例，传入应用的 `access_token` 。
```go
client := smartable.NewClient("access_token")
```


## 2、表格操作

### 2.1 创建表格实体


