# task180-quantnoise — 量子电路噪声缓解实验编排验证服务

基于 REQ-20260823-042 生成。量子实验工程师登记设备噪声模型与允许门集，上传逻辑电路并选择折叠（folding）与零噪声外推（ZNE）策略；服务展开电路变体，检查每个变体的深度、测量基底和总 shot 预算，计算可执行批次及不可行原因；通过审查的实验计划可冻结为不可变快照，并在结果返回后附着外推证据。

## 业务闭环

1. 登记设备（噪声模型 + 允许门集 + 测量基底 + 最大 shot）。
2. 上传逻辑电路（文本门序列）并解析出深度、量子位与指纹。
3. 校验电路门集/基底与设备能力是否相容（门集冲突 → 电路进入 gate_conflict）。
4. 创建缓解策略：折叠尺度 λ=1+2k、测量基底、shot 预算；展开变体。
5. 策略资格校验：门集相容、基底可达、预算不超限、外推点 ≥2、噪声模型已声明。
6. 预算分配（等分 / 按深度加权）并生成变体 shot。
7. 构建实验计划（并发合并同一策略）→ 冻结为不可变快照。
8. 关联实验结果 → 生成 ZNE 外推证据。

## 状态机

- 设备配置：`draft → available → restricted → retired`
- 电路：`pending → orchestratable / gate_conflict → archived`
- 缓解策略：`pending → usable / budget_exceeded / not_extrapolatable`
- 实验计划：`building → executable / needs_adjustment → frozen → results_attached`

## 标准命令

```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 单元测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...

# 端到端自检（关闭重开数据库验证重启恢复）
go run ./cmd/quantnoise --smoke-test

# 启动服务
go run ./cmd/quantnoise --addr :8080 --db quantnoise.db
```

## API 入口（前缀 /api）

| 能力 | 方法 | 路径 |
|---|---|---|
| 登记设备 | POST | /api/devices |
| 列出设备 | GET | /api/devices |
| 设备详情 | GET | /api/devices/{id} |
| 设备状态流转 | PATCH | /api/devices/{id}/status |
| 登记门集 | POST | /api/devices/{id}/gates |
| 查询门集 | GET | /api/devices/{id}/gates |
| 声明噪声模型 | POST | /api/devices/{id}/noise |
| 上传电路 | POST | /api/circuits |
| 列出电路 | GET | /api/circuits |
| 电路详情 | GET | /api/circuits/{id} |
| 电路门集校验 | POST | /api/circuits/{id}/validate |
| 电路封存 | POST | /api/circuits/{id}/archive |
| 创建策略 | POST | /api/strategies |
| 列出策略 | GET | /api/strategies |
| 策略详情 | GET | /api/strategies/{id} |
| 策略变体 | GET | /api/strategies/{id}/variants |
| 策略校验 | POST | /api/strategies/{id}/validate |
| 预算分配 | POST | /api/strategies/{id}/allocate |
| 预算可行性 | GET | /api/strategies/{id}/budget |
| 外推适用性 | GET | /api/strategies/{id}/extrapolation |
| 构建计划 | POST | /api/plans/build |
| 列出计划 | GET | /api/plans |
| 计划详情 | GET | /api/plans/{id} |
| 冻结计划 | POST | /api/plans/{id}/freeze |
| 关联结果 | POST | /api/plans/{id}/results |
| 计划证据 | GET | /api/plans/{id}/evidence |
| 健康检查 | GET | /api/health |
| 统计 | GET | /api/stats |

## 持久化

SQLite（modernc.org/sqlite 纯 Go 驱动，CGO 无关）。表：devices、device_gates、circuits、strategies、variants、plans、plan_results、evidence。`--smoke-test` 会关闭并重开同一数据库，验证设备、电路、策略、变体、计划快照与证据的重启恢复；冻结计划不随设备更新变更。
