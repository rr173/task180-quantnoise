// Package circuit 负责逻辑电路的解析、门集校验、折叠与指纹计算。
//
// 业务职责：
//   - 把文本形式的门序列解析为结构化 Gate 列表；
//   - 计算电路深度、涉及量子位数量与内容指纹（SHA-256）；
//   - 依据设备门集做兼容性检查，输出门集冲突明细；
//   - 按 ZNE 折叠尺度（λ=1+2k）展开电路变体，统计变体深度。
package circuit

import (
	"fmt"
	"sort"
	"strings"

	"task180-quantnoise/internal/model"
)

// SupportedGates 声明解析器可识别的门原语。
var SupportedGates = map[string]bool{
	"H": true, "X": true, "Y": true, "Z": true,
	"S": true, "SDG": true, "T": true, "TDG": true,
	"RX": true, "RY": true, "RZ": true,
	"CNOT": true, "CZ": true, "SWAP": true,
	"MEASURE": true,
}

// ParseError 描述一行电路文本的解析失败。
type ParseError struct {
	Line  int
	Token string
	Msg   string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d token %q: %s", e.Line, e.Token, e.Msg)
}

// ParseResult 是文本电路解析的产物。
type ParseResult struct {
	Gates  []model.Gate
	Depth  int
	Qubits int
}

// Parse 把多行门序列文本解析为结构化电路。
//
// 格式（每行一个门）：
//
//	H 0
//	CNOT 0 1
//	RX 0 0.3
//	MEASURE 0 Z
//
// 合法门名见 SupportedGates；非法门名、量子位索引缺失或角度无法解析即报错。
func Parse(text string) (*ParseResult, error) {
	lines := strings.Split(text, "\n")
	gates := make([]model.Gate, 0, len(lines))
	maxQ := -1
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		name := parts[0]
		if !SupportedGates[name] {
			return nil, &ParseError{Line: i + 1, Token: name, Msg: "unsupported gate name"}
		}
		g := model.Gate{Name: name}
		switch name {
		case "H", "X", "Y", "Z", "S", "SDG", "T", "TDG":
			if len(parts) < 2 {
				return nil, &ParseError{Line: i + 1, Token: name, Msg: "missing qubit index"}
			}
			q := mustAtoi(parts[1])
			g.Qubits = []int{q}
		case "RX", "RY", "RZ":
			if len(parts) < 3 {
				return nil, &ParseError{Line: i + 1, Token: name, Msg: "rotation needs qubit and angle"}
			}
			q := mustAtoi(parts[1])
			angle, err := parseFloat(parts[2])
			if err != nil {
				return nil, &ParseError{Line: i + 1, Token: parts[2], Msg: "invalid angle"}
			}
			g.Qubits = []int{q}
			g.Angle = angle
		case "CNOT", "CZ", "SWAP":
			if len(parts) < 3 {
				return nil, &ParseError{Line: i + 1, Token: name, Msg: "two-qubit gate needs two indices"}
			}
			g.Qubits = []int{mustAtoi(parts[1]), mustAtoi(parts[2])}
		case "MEASURE":
			if len(parts) < 3 {
				return nil, &ParseError{Line: i + 1, Token: name, Msg: "measure needs qubit and basis"}
			}
			q := mustAtoi(parts[1])
			basis := strings.ToUpper(parts[2])
			if basis != model.BasisZ && basis != model.BasisX && basis != model.BasisY {
				return nil, &ParseError{Line: i + 1, Token: parts[2], Msg: "basis must be Z/X/Y"}
			}
			g.Qubits = []int{q}
			g.Basis = basis
		}
		for _, q := range g.Qubits {
			if q > maxQ {
				maxQ = q
			}
		}
		gates = append(gates, g)
	}
	if len(gates) == 0 {
		return nil, fmt.Errorf("circuit text contains no gates")
	}
	return &ParseResult{Gates: gates, Depth: depthOf(gates), Qubits: maxQ + 1}, nil
}

func depthOf(gates []model.Gate) int {
	if len(gates) == 0 {
		return 0
	}
	// 简化深度模型：单量子位门计 1 层，双量子位门计 2 层。
	d := 0
	for _, g := range gates {
		if len(g.Qubits) > 1 {
			d += 2
		} else {
			d++
		}
	}
	return d
}

func mustAtoi(s string) int {
	n := 0
	neg := false
	for i, c := range s {
		if i == 0 && c == '-' {
			neg = true
			continue
		}
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	if neg {
		return -n
	}
	return n
}

func parseFloat(s string) (float64, error) {
	var val float64
	var frac float64 = 0.1
	seenDot := false
	neg := false
	for i, c := range s {
		if i == 0 && c == '-' {
			neg = true
			continue
		}
		if c == '.' && !seenDot {
			seenDot = true
			continue
		}
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("bad float %q", s)
		}
		if seenDot {
			val += float64(c-'0') * frac
			frac /= 10
		} else {
			val = val*10 + float64(c-'0')
		}
	}
	if neg {
		val = -val
	}
	return val, nil
}

// GateSetOf 提取电路用到的全部门名（去重排序）。
func GateSetOf(gates []model.Gate) []string {
	set := map[string]bool{}
	for _, g := range gates {
		set[g.Name] = true
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// BasesOf 提取电路测量基底（去重排序）。
func BasesOf(gates []model.Gate) []string {
	set := map[string]bool{}
	for _, g := range gates {
		if g.Name == "MEASURE" && g.Basis != "" {
			set[g.Basis] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// CheckGateConflict 校验电路门集与基底是否被设备支持。
//
// 返回冲突明细（空切片表示无冲突）。每条冲突形如
// "gate CNOT unsupported" 或 "basis X unsupported"。
func CheckGateConflict(gates []model.Gate, deviceGates []model.DeviceGate) []string {
	var conflicts []string
	gateOK := map[string]bool{}
	basisOK := map[string]bool{}
	for _, dg := range deviceGates {
		gateOK[dg.Gate] = true
		if dg.Basis != "" {
			basisOK[dg.Basis] = true
		}
	}
	for _, g := range gates {
		if g.Name == "MEASURE" {
			if !basisOK[g.Basis] {
				conflicts = append(conflicts, fmt.Sprintf("basis %s unsupported", g.Basis))
			}
			continue
		}
		if !gateOK[g.Name] {
			conflicts = append(conflicts, fmt.Sprintf("gate %s unsupported", g.Name))
		}
	}
	return conflicts
}
