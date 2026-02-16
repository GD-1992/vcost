package utils

import (
	"strconv"
	"strings"
)

// ParseUint64 字符串转uint64
// s: 字符串
// return: 转换后的值（失败返回0）
func ParseUint64(s string) uint64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	val, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return val
}

// ParseInt 字符串转int
// s: 字符串
// return: 转换后的值（失败返回0）
func ParseInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return val
}
