# BENZHI_README — 评测说明（task180-quantnoise）

## 项目定位

量子电路噪声缓解实验编排验证服务：登记设备能力与噪声模型、上传逻辑电路、选择折叠与外推策略、展开变体并检查深度/测量基底/shot 预算、构建并冻结实验计划、关联结果生成 ZNE 外推证据。

## 评测命令

```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 单元测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...

# 端到端自检（唯一判据，退出码 0 = 通过）
go run ./cmd/quantnoise --smoke-test
```

## --smoke-test 契约

不启动长驻服务，真实执行以下步骤后以 0 退出：

1. 登记设备并声明门集（H/X/RX/RZ/CNOT）、测量基底（Z/X）与噪声模型，置为 available。
2. 上传电路（H、CNOT、RX、双 MEASURE-Z），门集校验通过 → orchestratable。
3. 创建策略（折叠尺度 [1,3]、基底 Z、预算 60000）→ usable；展开 2 个变体。
4. 等分预算 60000，验证外推适用性通过。
5. 构建计划（可执行），验证并发合并：重复构建返回同一计划。
6. 冻结计划（不可变快照）。
7. 关联模拟结果（噪声模型 0.02）→ 计划 results_attached，生成线性外推证据。
8. 关闭并重开同一 SQLite 数据库，验证计划快照与证据完整恢复。
9. 更新设备噪声模型（0.05），验证冻结计划快照不变。
10. 负向用例：不支持基底 Y → 策略不可用；预算 999999 超限 → budget_exceeded；重复折叠尺度、非奇数折叠因子 → 拒绝。
11. 统计断言（设备 1、计划 1、冻结 1、证据 1、可用策略 ≥1）。

## Docker 双架构

```bash
bash build_benzhi_docker.sh <镜像名> linux/amd64
bash build_benzhi_docker.sh <镜像名> linux/arm64
docker run --rm <镜像名>:latest --smoke-test   # 退出码 0 即通过
```

Dockerfile 已设 `ENTRYPOINT ["/app/quantnoise"]` + `CMD ["--smoke-test"]`，只传 flag 不追加路径参数。

## 关键技术点

- 折叠语义：非测量门按 λ=1+2k 展开为 G G† G G†…G（旋转门取负角为逆元）；测量门不折叠。
- 深度模型：单量子位门 1 层、双量子位门 2 层；折叠后深度 = 基础深度 × λ。
- 预算分配：equal（等分）与 depth_weighted（按 1/depth 加权）。
- 外推：线性最小二乘 E(λ)=aλ+b → E(0)=b；外推点 ≥2、噪声模型已声明、基底可达才可外推。
- 并发合并：进程内互斥锁 + 按策略查既有计划，重复构建返回同一计划。
- 冻结不可变：快照固化策略/设备/电路指纹与 shot 分配，设备更新不影响已冻结计划。
