package test

import (
	"testing"

	"github.com/stonehill-2345/aitable-sdk"
	"github.com/stonehill-2345/aitable-sdk/option"
	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	// 测试创建企微智能表客户端
	c, err := aitable.NewClient(aitable.ProviderTypeWeCom,
		option.WithAppKey("app-wpzm"),
		option.WithAppSecret("zb4iex732fl4x7va149a1o8pc0688nf1"),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
	assert.NotNil(t, c.GetTable())
}

func TestNewClientWithEmptyAppKey(t *testing.T) {
	// 测试空appKey
	c, err := aitable.NewClient(aitable.ProviderTypeWeCom,
		option.WithAppKey(""),
		option.WithAppSecret("zb4iex732fl4x7va149a1o8pc0688nf1"),
	)
	assert.Error(t, err)
	assert.Nil(t, c)
}

func TestNewClientWithEmptyAppSecret(t *testing.T) {
	// 测试空appSecret
	c, err := aitable.NewClient(aitable.ProviderTypeWeCom,
		option.WithAppKey("app-wpzm"),
		option.WithAppSecret(""),
	)
	assert.Error(t, err)
	assert.Nil(t, c)
}

func TestClientWithDebugMode(t *testing.T) {
	// 测试调试模式
	c, err := aitable.NewClient(aitable.ProviderTypeWeCom,
		option.WithAppKey("app-wpzm"),
		option.WithAppSecret("zb4iex732fl4x7va149a1o8pc0688nf1"),
		option.WithDebug(true),
	)
	assert.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNewClientWithUnsupportedProvider(t *testing.T) {
	// 测试不支持的提供商类型
	c, err := aitable.NewClient("unsupported-provider",
		option.WithAppKey("app-wpzm"),
		option.WithAppSecret("zb4iex732fl4x7va149a1o8pc0688nf1"),
	)
	assert.Error(t, err)
	assert.Nil(t, c)
}
