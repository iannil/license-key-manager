package services

import (
	"crypto/rand"
	"fmt"
	"strings"
)

const (
	// DefaultPrefix 默认授权码前缀
	DefaultPrefix = "PRO"
	// SegmentLength 每段长度
	SegmentLength = 4
	// SegmentCount 段数
	SegmentCount = 4
	// Charset 字符集（排除易混淆字符）
	Charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// GenerateKey 生成授权码
// 格式: PREFIX-XXXX-XXXX-XXXX-XXXX
func GenerateKey(prefix string) (string, error) {
	if prefix == "" {
		prefix = DefaultPrefix
	}

	segments := make([]string, SegmentCount)
	for i := 0; i < SegmentCount; i++ {
		segment, err := generateSegment(SegmentLength)
		if err != nil {
			return "", err
		}
		segments[i] = segment
	}

	return fmt.Sprintf("%s-%s", prefix, strings.Join(segments, "-")), nil
}

// generateSegment 生成单个段
func generateSegment(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	result := make([]byte, length)
	for i := 0; i < length; i++ {
		result[i] = Charset[int(bytes[i])%len(Charset)]
	}

	return string(result), nil
}

// ValidateKeyFormat 验证授权码格式
func ValidateKeyFormat(key string) bool {
	parts := strings.Split(key, "-")
	if len(parts) != SegmentCount+1 {
		return false
	}

	// 检查前缀（至少1个字符）
	if len(parts[0]) < 1 {
		return false
	}

	// 检查每段长度
	for i := 1; i <= SegmentCount; i++ {
		if len(parts[i]) != SegmentLength {
			return false
		}
	}

	return true
}
