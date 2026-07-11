# 企业 Git 分支管理最佳实践

> 本文基于 `github.com/outsider/kit` 项目的实际开发过程，依次演示 **GitHub Flow → Git Flow → Trunk-Based Development** 三种企业级 Git 工作流，并总结各自适用场景与最佳实践。

---

## 目录

1. [GitHub Flow](#一github-flow)
2. [Git Flow](#二git-flow)
3. [Trunk-Based Development](#三trunk-based-development)
4. [三种工作流对比](#四三种工作流对比)
5. [企业实践规范](#五企业实践规范)

---

## 一、GitHub Flow

### 核心理念

主干（main）始终保持可发布状态。所有新功能通过短分支开发，提交 PR（Pull Request）后合并回主干。

### 分支模型

```
main
  ├── feature/retry    → merge --> main
  ├── feature/ratelimit → merge --> main
  └── tag: v0.1.0
```

### 操作流程

```bash
# 1. 从 main 创建功能分支
git checkout -b feature/retry main

# 2. 开发 + 提交
git commit -m "feat(retry): add retry with exponential backoff"

# 3. 合并回 main（--no-ff 保留分支拓扑）
git checkout main
git merge --no-ff feature/retry -m "Merge feature/retry: add retry package"

# 4. 发布版本
git tag -a v0.1.0 -m "v0.1.0: retry + ratelimit 初始版本"
```

### 实际演示记录（本仓库）

| 步骤 | 分支 | 提交信息 | 操作 |
|------|------|----------|------|
| 1 | `feature/retry` | `feat(retry): add retry with exponential backoff` | `merge --no-ff` → main |
| 2 | `feature/ratelimit` | `feat(ratelimit): add token bucket rate limiter` | `merge --no-ff` → main |
| 3 | main | — | `git tag -a v0.1.0` |

### 优点

- **简单直观**：只有主干 + 短功能分支，学习成本低
- **持续交付友好**：每次合并都可立即部署
- **适合小团队**：无需复杂的发布管理流程

### 缺点

- **缺乏发布缓冲**：所有合并直接进入主干，不适合有固定发布窗口的团队
- **紧急修复不便**：线上 bug 修复需要从主干切分支，可能会带入未测试的功能

### 适用场景

- 持续部署（CD）团队
- SaaS / Web 服务
- 开源项目（配合 PR 审查）
- 团队规模 ≤ 20 人

---

## 二、Git Flow

### 核心理念

引入两条长期分支（`main` + `develop`）和三类临时分支（`feature` / `release` / `hotfix`），形成严格的发布流水线。

### 分支模型

```
main
  ├── tag: v0.1.0
  ├── tag: v0.1.1 ← hotfix
  └── tag: v0.2.0 ← release

develop
  ├── feature/cbreaker → merge --> develop
  ├── feature/safemap  → merge --> develop
  └── release/v0.2.0   → merge --> main + develop

hotfix/ratelimit-negative (from v0.1.0) → merge --> main + develop
```

### 操作流程

```bash
# === Feature 分支 ===
git checkout -b develop main          # 创建长期开发分支
git checkout -b feature/cbreaker develop  # 从 develop 创建功能分支
# ... 开发 ...
git checkout develop
git merge --no-ff feature/cbreaker

# === Release 分支 ===
git checkout -b release/v0.2.0 develop
# ... 版本号更新、最终检查 ...
git checkout main
git merge --no-ff release/v0.2.0
git tag -a v0.2.0
git checkout develop
git merge --no-ff release/v0.2.0       # 同步回 develop

# === Hotfix 分支 ===
git checkout -b hotfix/xxx v0.1.0     # 从发布 tag 创建
# ... 修复 ...
git checkout main
git merge --no-ff hotfix/xxx
git tag -a v0.1.1
git checkout develop
git merge --no-ff hotfix/xxx           # 同步到 develop
```

### 实际演示记录（本仓库）

| 步骤 | 分支 | 提交信息 | 操作 |
|------|------|----------|------|
| 1 | — | — | `git checkout -b develop main` |
| 2 | `feature/cbreaker` | `feat(cbreaker): add circuit breaker` | merge → develop |
| 3 | `feature/safemap` | `feat(safemap): add concurrent-safe generic map` | merge → develop |
| 4 | `release/v0.2.0` | `chore(release): bump version to 0.2.0` | merge → main + develop, tag v0.2.0 |
| 5 | `hotfix/ratelimit-negative` | `fix(ratelimit): handle zero or negative rate` | merge → main (tag v0.1.1) + develop |

### 优点

- **发布节奏可控**：release 分支提供缓冲，适合固定发布周期
- **线上修复隔离**：hotfix 从发布 tag 切出，不引入 develop 上的未测试代码
- **角色清晰**：main = 生产，develop = 集成，feature = 开发

### 缺点

- **分支管理复杂**：多条长期/临时分支，合并路径多
- **合并冲突风险**：hotfix 合并回 develop 时可能产生冲突
- **不适合持续部署**：发布流程有延迟

### 适用场景

- 有固定发布周期的产品（如双周/月发布）
- 移动端 App（需要版本号管理）
- 多个并行版本维护
- 团队规模 ≥ 10 人，有 QA 环节

---

## 三、Trunk-Based Development

### 核心理念

所有人直接向主干（main）提交，分支生命周期极短（通常 < 1 天）。通过小步提交、特性开关和频繁发布来降低风险。

### 分支模型

```
main
  ├── tag: v0.3.0 ← feat/enhance-retry (同日合并)
  ├── tag: v0.3.1 ← fix/safemap-race (同日合并)
  └── tag: v0.4.0 ← feat/graceful-cbreaker (同日合并)
```

### 操作流程

```bash
# 1. 从 main 创建极短分支
git checkout -b feat/enhance-retry main

# 2. 小步提交（每个 commit 可独立部署）
git commit -m "feat(retry): add DoWithOptions with functional options pattern"

# 3. 当日合并回 main
git checkout main
git merge feat/enhance-retry

# 4. 每次合并即发布
git tag -a v0.3.0
```

### 实际演示记录（本仓库）

| 步骤 | 分支 | 提交信息 | 操作 |
|------|------|----------|------|
| 1 | `feat/enhance-retry` | `feat(retry): add DoWithOptions with functional options pattern` | merge → main, tag v0.3.0 |
| 2 | `fix/safemap-race` | `fix(safemap): add Range and GetOrSet for race-free access` | merge → main, tag v0.3.1 |
| 3 | `feat/graceful-cbreaker` | `feat(cbreaker): add half-open probing with success threshold` | merge → main, tag v0.4.0 |

### 优点

- **合并冲突最少**：分支短，差异小，冲突几乎为零
- **代码审查高效**：每次 PR 变更量小，review 速度快
- **持续交付天然支持**：每次提交都触发 CI/CD
- **降低风险**：小步提交意味着回滚粒度更细

### 缺点

- **需要严格的 CI/CD**：必须有完善的自动化测试和部署流水线
- **大型功能需要特性开关**：未完成的功能不能影响线上，需要 Feature Flag
- **对开发者要求高**：需要拆解任务为小步提交的习惯

### 适用场景

- 成熟 DevOps 团队
- 微服务架构
- 高频发布（每日多次）
- Google、Facebook 等大型科技公司的主流实践

---

## 四、三种工作流对比

| 维度 | GitHub Flow | Git Flow | Trunk-Based |
|------|-------------|----------|-------------|
| **主干分支** | main | main + develop | main（唯一） |
| **分支生命周期** | 数天 | 数天到数周 | 数小时到 1 天 |
| **发布节奏** | 随时 | 按 release 计划 | 每次合并即发布 |
| **线上修复** | 从 main 切分支 | 从 tag 切 hotfix | 从 main 切分支，立即合并 |
| **复杂度** | 低 | 高 | 中（对基础设施要求高） |
| **合并冲突频率** | 中 | 高 | 低 |
| **CI/CD 依赖** | 中 | 中 | 高 |
| **适合团队规模** | 1-20 人 | 10-100 人 | 10-1000 人 |
| **代表用户** | 开源项目（GitHub） | 传统软件公司 | Google、Netflix |

---

## 五、企业实践规范

### 5.1 提交信息规范（Conventional Commits）

本仓库遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <description>

type:
  feat      新功能
  fix       Bug 修复
  chore     构建/工具/依赖变更
  docs      文档变更
  refactor  重构（不改变功能）
  test      测试相关
  perf      性能优化

scope:     受影响的模块（如 retry、ratelimit）
description: 简短描述，使用祈使句
```

**示例**：

```
feat(retry): add DoWithOptions with functional options pattern
fix(ratelimit): handle zero or negative rate gracefully
chore(release): bump version to 0.2.0
```

### 5.2 分支命名规范

| 分支类型 | 命名格式 | 示例 |
|----------|----------|------|
| 功能分支 | `feature/<描述>` | `feature/retry` |
| 修复分支 | `fix/<描述>` | `fix/safemap-race` |
| 热修复分支 | `hotfix/<描述>` | `hotfix/ratelimit-negative` |
| 发布分支 | `release/v<版本号>` | `release/v0.2.0` |

### 5.3 版本号规范（Semantic Versioning）

遵循 [SemVer](https://semver.org/lang/zh-CN/) 规范：

```
v<MAJOR>.<MINOR>.<PATCH>

MAJOR: 不兼容的 API 变更
MINOR: 向后兼容的新功能
PATCH: 向后兼容的 Bug 修复
```

本仓库版本演进：

```
v0.1.0  初始版本（retry + ratelimit）
v0.1.1  热修复（ratelimit 零/负 rate）
v0.2.0  新功能（cbreaker + safemap）
v0.3.0  功能增强（retry 函数式选项）
v0.3.1  Bug 修复（safemap Range + GetOrSet）
v0.4.0  功能增强（cbreaker 半开探测）
```

### 5.4 合并策略

- **`git merge --no-ff`**：保留分支拓扑，便于追溯功能边界
- **不建议 squash merge**：虽然历史更简洁，但丢失了开发分支的上下文
- **rebase 需谨慎**：仅在个人分支上使用，不要 rebase 已推送的公共分支

### 5.5 Tag 规范

- 使用 **annotated tag**（`git tag -a`），包含版本说明
- Tag 打在 main 分支的合并提交上
- 格式：`v0.1.0`，消息：`v0.1.0: 功能简述`

### 5.6 代码审查（Code Review）

- 每个 PR 至少一人 approve 后才能合并
- PR 描述包含：做了什么、为什么、如何测试
- Review 关注点：逻辑正确性、边界条件、测试覆盖、代码风格

### 5.7 CI/CD 集成建议

```yaml
# 每个 PR / push 触发
- go fmt ./...
- go vet ./...
- go test -race ./...
- golangci-lint run ./...
```

---

## 查看本仓库 Git 历史

```bash
# 查看完整分支拓扑
git log --oneline --graph --all --decorate

# 查看所有版本标签
git tag -l --sort=-v:refname

# 查看特定工作流的提交
git log --oneline --first-parent main    # 主干历史
git log --oneline develop..main          # 待发布内容
```

---

> 本仓库 `github.com/outsider/kit` 是一个 Go 通用工具库，包含 retry、ratelimit、cbreaker、safemap 四个子包。
> 所有 Git 操作均可通过 `git log --oneline --graph --all --decorate` 直观查看。
