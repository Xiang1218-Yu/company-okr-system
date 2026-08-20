# 需求文档二：远程团队OKR目标与进度追踪平台

## 1. 项目概述

### 1.1 项目名称
远程团队OKR目标与进度追踪平台（OKR Progress Platform）

### 1.2 项目目标
帮助远程或分布式团队设定季度目标与关键结果，实时更新进度，生成进度看板和复盘报告，提升目标对齐度和团队透明度。

### 1.3 目标用户
- 团队成员：查看公司目标、更新个人OKR进度
- 团队/部门负责人：设定团队OKR、审核成员OKR、复盘打分
- 公司管理层：查看公司级目标树、整体进度看板

### 1.4 核心业务流程
-设定周期 → 创建OKR → 对齐上级OKR → 更新进度 → 互动评论 → 周期结束复盘打分


---

## 2. 功能模块

### 2.1 用户与组织模块
- 用户注册/登录（邮箱+密码，JWT认证）
- 组织架构管理（公司 → 部门 → 团队）
- 角色权限：普通成员、团队负责人、部门负责人、管理员
- 用户加入组织通过邀请链接或邮箱域名

### 2.2 OKR周期管理模块
- 创建周期（如Q1 2026、Q2 2026）
- 周期起止日期设定
- 当前周期自动置顶
- 历史周期归档可查看

### 2.3 OKR创建与对齐模块

**Objective（目标）**：
- 标题（≤50字）
- 描述（补充说明）
- 所属部门/团队
- 负责人（主责人）
- 权重（部门内目标相对权重）

**Key Result（关键结果）**：
- 标题（≤30字）
- 衡量标准（可量化指标）
- 初始值/当前值/目标值
- 权重（目标内KR相对权重）
- 进度自动计算（(当前值-初始值)/(目标值-初始值)）

**目标对齐**：
- 选择上级目标（父级Objective）
- 可视化展示目标对齐树
- 对齐关系变更记录

### 2.4 进度更新模块
- 手动更新KR当前值（支持小数和整数）
- 更新时自动记录备注说明
- 进度历史曲线图（按天/按周）
- 批量更新（同时更新多个KR）
- 进度变化自动推送通知至关注者

### 2.5 看板与可视化模块
- 公司级目标树（缩进展示所有层级）
- 部门级进度看板（所有团队OKR一览）
- 个人OKR看板（我的目标和进度）
- 进度颜色标识：绿色（≥70%）/ 黄色（30%-70%）/ 红色（<30%）
- 按负责人/部门/状态筛选

### 2.6 互动协作模块
- 对OKR评论（@提及成员）
- 对KR进度点赞
- 进度更新动态时间线（类似朋友圈）
- 更新提醒邮件/通知（每周汇总）

### 2.7 复盘与评分模块
- 周期结束时生成复盘报告
- 自评得分（1-10分）
- 上级评分（1-10分）
- 评语录入
- 最终得分自动计算（自评×30% + 上级评分×70%）
- 导出复盘报告PDF

---

## 3. 非功能性需求

### 3.1 性能要求
- 目标树加载 < 2秒（500条目标以内）
- 进度更新响应 < 500ms
- 看板渲染 < 3秒
- 支持并发用户数：初期200，可水平扩展

### 3.2 安全要求
- JWT Token过期时间24小时
- 数据按组织隔离（多租户）
- 操作日志记录（创建/更新/删除）
- 密码加密存储（bcrypt）
- 敏感数据脱敏（仅管理员可见）

### 3.3 可用性要求
- 系统可用率 ≥ 99%
- 数据每日自动备份
- WebSocket断线自动重连

### 3.4 扩展性要求
- 支持自定义字段（额外属性）
- 支持对接钉钉/飞书/企业微信通知
- 支持导出到第三方BI工具

---

## 4. 技术栈

| 层级 | 技术选型 |
|------|----------|
| 后端框架 | Gin |
| 数据库 | PostgreSQL |
| 缓存 | Redis |
| 前端框架 | React + TypeScript + Ant Design |
| 实时通信 | WebSocket（gorilla/websocket） |
| 图表库 | ECharts / Chart.js |
| 认证授权 | JWT |
| 导出库 | Excelize（Excel导出） |
| 日志 | Zap |
| 配置管理 | Viper |
| 定时任务 | gocron |

---

## 5. 数据库设计（核心表）

### 5.1 users（用户表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| email | VARCHAR(255) | 邮箱（唯一） |
| password_hash | VARCHAR(255) | 密码哈希 |
| name | VARCHAR(100) | 用户名 |
| avatar | VARCHAR(255) | 头像URL |
| role | VARCHAR(50) | admin/manager/member |
| team_id | UUID | 所属团队 |
| department | VARCHAR(100) | 所属部门 |
| created_at | TIMESTAMP | 创建时间 |

### 5.2 organizations（组织表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| name | VARCHAR(100) | 组织名称 |
| domain | VARCHAR(100) | 域名（用于邀请） |
| created_by | UUID | 创建人 |
| created_at | TIMESTAMP | 创建时间 |

### 5.3 periods（周期表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| name | VARCHAR(50) | 周期名称 |
| start_date | DATE | 开始日期 |
| end_date | DATE | 结束日期 |
| is_current | BOOLEAN | 是否当前周期 |
| status | VARCHAR(20) | active/archived |
| created_at | TIMESTAMP | 创建时间 |

### 5.4 objectives（目标表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| period_id | UUID | 所属周期 |
| parent_id | UUID | 上级目标ID（null为顶级） |
| owner_id | UUID | 负责人 |
| team_id | UUID | 所属团队 |
| title | VARCHAR(50) | 目标标题 |
| description | TEXT | 描述 |
| weight | INT | 权重（1-100） |
| status | VARCHAR(20) | active/completed/dropped |
| progress | DECIMAL(5,2) | 进度百分比 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### 5.5 key_results（关键结果表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| objective_id | UUID | 所属目标 |
| title | VARCHAR(30) | KR标题 |
| initial_value | DECIMAL(15,2) | 初始值 |
| current_value | DECIMAL(15,2) | 当前值 |
| target_value | DECIMAL(15,2) | 目标值 |
| weight | INT | 权重（1-100） |
| progress | DECIMAL(5,2) | 进度百分比 |
| unit | VARCHAR(20) | 单位（%/次/元） |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### 5.6 kr_updates（KR更新记录表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| kr_id | UUID | KR ID |
| user_id | UUID | 更新人 |
| value | DECIMAL(15,2) | 更新后数值 |
| note | TEXT | 备注 |
| created_at | TIMESTAMP | 更新时间 |

### 5.7 comments（评论表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| target_type | VARCHAR(20) | objective/kr |
| target_id | UUID | 关联目标/KR |
| user_id | UUID | 评论人 |
| content | TEXT | 评论内容 |
| parent_id | UUID | 父评论ID（支持回复） |
| created_at | TIMESTAMP | 创建时间 |

### 5.8 reviews（复牌评分表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | UUID | 主键 |
| objective_id | UUID | 目标ID |
| self_score | INT | 自评得分（1-10） |
| self_comment | TEXT | 自评说明 |
| manager_score | INT | 上级评分（1-10） |
| manager_comment | TEXT | 上级评语 |
| final_score | DECIMAL(5,2) | 最终得分 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

---

## 6. API接口设计（核心）

### 6.1 OKR管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/periods | 创建周期 |
| GET | /api/v1/periods | 获取周期列表 |
| POST | /api/v1/objectives | 创建目标 |
| GET | /api/v1/objectives/tree | 获取目标树 |
| PUT | /api/v1/objectives/:id | 更新目标 |
| DELETE | /api/v1/objectives/:id | 删除目标 |

### 6.2 KR管理
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/key-results | 创建KR |
| PUT | /api/v1/key-results/:id | 更新KR |
| PUT | /api/v1/key-results/:id/progress | 更新进度 |
| GET | /api/v1/key-results/:id/history | 获取进度历史 |

### 6.3 看板与视图
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/dashboard/company | 公司级看板 |
| GET | /api/v1/dashboard/department/:id | 部门级看板 |
| GET | /api/v1/dashboard/me | 个人看板 |

### 6.4 互动
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/comments | 添加评论 |
| GET | /api/v1/comments/:targetType/:targetId | 获取评论列表 |
| POST | /api/v1/feedbacks/like | 点赞KR |

### 6.5 复牌
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/reviews | 提交评分 |
| GET | /api/v1/reviews/period/:periodId | 获取周期复牌汇总 |
| GET | /api/v1/reviews/:id/export | 导出复牌报告PDF |

