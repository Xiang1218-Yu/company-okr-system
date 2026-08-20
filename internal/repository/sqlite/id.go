package sqlite

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// newID 生成不带连字符的 32 位十六进制 ID（满足 UUID 主键需求，无需外部依赖）。
func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	// 版本 4 标记
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}
