package utils

import (
	"crypto/md5"
	"encoding/hex"
	"net/url"
	"path/filepath"
	"strings"
)

func MD5(s string) string {
	h := md5.New()
	// 强制转为UTF-8字节（避免中文/特殊字符编码不一致）
	h.Write([]byte(strings.TrimSpace(s)))
	return hex.EncodeToString(h.Sum(nil))
}

// GetFileNameFromUrl 从URL中解析文件名
func GetFileNameFromUrl(urlStr string) string {
	// 检查URL是否为空
	if urlStr == "" {
		return ""
	}

	// 解析URL
	u, err := url.Parse(urlStr)
	if err != nil || u == nil {
		return ""
	}

	// 解码URL路径
	decodedPath, err := url.QueryUnescape(u.Path)
	if err != nil {
		// 如果解码失败，使用原始路径
		decodedPath = u.Path
	}

	// 获取文件名
	fileName := filepath.Base(decodedPath)

	return fileName
}
