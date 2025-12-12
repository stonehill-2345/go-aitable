package utils

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
)

func MD5(s string) string {
	h := md5.New()
	// 强制转为UTF-8字节（避免中文/特殊字符编码不一致）
	h.Write([]byte(strings.TrimSpace(s)))
	return hex.EncodeToString(h.Sum(nil))
}
