// 电路折叠（circuit folding）：ZNE 的核心变换。
//
// 折叠语义：对电路中的每个非测量门 G，按折叠尺度 λ=1+2k 展开为
// G G† G G† ... G（共 λ 段，其中 G† 为逆元）。测量门与旋转门的角度
// 语义保留；此处按门类型给出逆元映射。折叠后电路的深度按层数重算。
package circuit

import (
	"fmt"

	"task180-quantnoise/internal/model"
)

// Invert 返回门的逆元。自逆门返回自身。
func Invert(g model.Gate) model.Gate {
	out := g
	switch g.Name {
	case "H", "X", "Y", "Z", "CNOT", "CZ", "SWAP":
		return g
	case "S", "T", "RX", "RY", "RZ":
		switch g.Name {
		case "S":
			out.Name = "SDG"
		case "T":
			out.Name = "TDG"
		case "RX", "RY", "RZ":
			out.Angle = -g.Angle
		}
		return out
	case "SDG":
		out.Name = "S"
		return out
	case "TDG":
		out.Name = "T"
		return out
	}
	return g
}

// cloneGate 返回门的深拷贝：Qubits 拥有独立的底层数组。
//
// 用于修复切片别名：model.Gate 的 Qubits 是切片头（指针+长度+容量），
// 直接对 []model.Gate 做 copy 只复制结构体值，新旧门的 Qubits 仍指向
// 同一底层数组——修改变体门的量子位会污染源电路。深拷贝 Qubits 后，
// 变体与原电路彻底隔离。
func cloneGate(g model.Gate) model.Gate {
	if len(g.Qubits) > 0 {
		q := make([]int, len(g.Qubits))
		copy(q, g.Qubits)
		g.Qubits = q
	}
	return g
}

// Fold 把门序列按折叠尺度展开为变体门序列。
//
// scale 必须是正奇数（1、3、5……），由 model.IsOddFoldScale 校验。
// scale=1 表示不折叠（返回原序列的深拷贝）。
//
// 无论 scale 取何值，写入变体的每个门都经 cloneGate 深拷贝，Qubits
// 底层数组独立于源电路——修改变体门不会污染原始电路。
func Fold(gates []model.Gate, scale int) ([]model.Gate, error) {
	if !model.IsOddFoldScale(scale) {
		return nil, fmt.Errorf("%w: fold scale %d must be positive odd", model.ErrInvalidInput, scale)
	}
	if scale == 1 {
		// 恒等折叠：逐门深拷贝。不可用 copy(out, gates)——那是浅拷贝，仅复制
		// Gate 结构体值，Qubits 切片头仍指向源电路的底层数组，修改变体会污染原电路。
		out := make([]model.Gate, len(gates))
		for i, g := range gates {
			out[i] = cloneGate(g)
		}
		return out, nil
	}
	// 每段折叠：G, G†, G, G†, ... G（长度 = scale，奇数为 G 开头 G 结尾）。
	// 每个写入变体的门都经 cloneGate 深拷贝，Qubits 底层数组独立于源电路。
	var out []model.Gate
	for _, g := range gates {
		if g.Name == "MEASURE" {
			out = append(out, cloneGate(g))
			continue
		}
		inv := Invert(g)
		for i := 0; i < scale; i++ {
			if i%2 == 0 {
				out = append(out, cloneGate(g))
			} else {
				out = append(out, cloneGate(inv))
			}
		}
	}
	return out, nil
}

// FoldedDepth 计算折叠后的电路深度。
//
// 折叠后的深度 = 未折叠深度 × scale（深度模型为线性扩展）。
func FoldedDepth(baseDepth, scale int) int {
	return baseDepth * scale
}

// FoldScalesOf 返回策略指定的合法折叠尺度列表（过滤非法值）。
func FoldScalesOf(scales []int) []int {
	var out []int
	seen := map[int]bool{}
	for _, s := range scales {
		if model.IsOddFoldScale(s) && !seen[s] {
			out = append(out, s)
			seen[s] = true
		}
	}
	return out
}
