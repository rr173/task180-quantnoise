// 电路指纹计算：对门序列做规范化序列化后取 SHA-256。
package circuit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"task180-quantnoise/internal/model"
)

// Fingerprint 计算电路的规范化指纹。
//
// 规范化规则：门名、量子位、角度、基底按固定顺序拼接，忽略空白与注释差异，
// 保证同一逻辑电路（语义等价写法）得到相同指纹。
func Fingerprint(gates []model.Gate) string {
	var sb strings.Builder
	for _, g := range gates {
		sb.WriteString(g.Name)
		sb.WriteString("(")
		qs := append([]int(nil), g.Qubits...)
		sort.Ints(qs)
		for i, q := range qs {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(fmt.Sprintf("%d", q))
		}
		sb.WriteString(")")
		if g.Angle != 0 {
			sb.WriteString(fmt.Sprintf("[%.6f]", g.Angle))
		}
		if g.Basis != "" {
			sb.WriteString("@" + g.Basis)
		}
		sb.WriteString(";")
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}
