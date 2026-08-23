// ID 生成辅助：前缀 + 时间戳 + 随机后缀。
package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// newID 生成形如 <prefix>-<unixmillis>-<rand8> 的唯一 ID。
func newID(prefix string) string {
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("%s-%d-%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(buf))
}
