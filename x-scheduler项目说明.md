# x-scheduler 项目说明

## 项目概述

**x-scheduler** 是一个企业级任务调度服务，基于Go语言和github.com/bestsolana/go-kit框架开发。提供用户定时任务和一次性任务的调度功能，支持通过HTTP回调的方式触发业务服务，实现分布式任务调度。

## 项目定位

- **项目类型**: 任务调度服务（分布式调度器）
- **技术栈**: Go + github.com/bestsolana/go-kit框架
- **主要用途**: 定时任务调度、一次性任务调度
- **业务领域**: 任务调度、定时任务管理、分布式调度

## 技术栈

### 核心技术
- **语言**: Go 1.18+
- **Web框架**: github.com/bestsolana/go-kit（企业定制版go-zero）
- **数据库**: MySQL
- **Cron解析**: github.com/gorhill/cronexpr
- **配置中心**: Cloud Run配置服务

### 主要依赖
- `github.com/bestsolana/go-kit`: 企业定制版go-zero框架
- `github.com/gorhill/cronexpr`: Cron表达式解析库

## 项目结构

```
x-scheduler/
├── xscheduler.go        # 主入口文件
├── scheduler.api         # API定义文件（140行）
├── scheduler.sql         # 数据库初始化脚本（44行）
├── scheduler.json        # Swagger文档（492行）
├── internal/
│   ├── handler/        # 请求处理器
│   │   └── inner/      # 内部接口（7个handler）
│   │       ├── createtaskhandler.go    # 创建任务
│   │       ├── edittaskhandler.go      # 编辑任务
│   │       ├── pausetaskhandler.go      # 暂停任务
│   │       ├── canceltaskhandler.go     # 取消任务
│   │       ├── deletetaskhandler.go     # 删除任务
│   │       ├── recovertaskhandler.go    # 恢复任务
│   │       └── testtaskhandler.go      # 测试任务
│   ├── logic/           # 业务逻辑层（7个logic）
│   ├── scheduler/        # 调度器核心
│   │   ├── scheduler.go # 调度器主逻辑
│   │   ├── croner.go    # Cron任务处理
│   │   ├── tasker.go    # 任务处理器
│   │   └── types.go     # 类型定义
│   ├── model/           # 数据模型
│   │   ├── taskmodel.go         # 任务模型
│   │   └── schedulerlogmodel.go # 调度日志模型
│   ├── svc/             # 服务上下文
│   ├── config/          # 配置管理
│   └── types/           # 类型定义
│       ├── define.go    # 常量定义
│       ├── callback.go  # 回调相关
│       └── types.go     # 类型定义
├── etc/                 # 配置文件
│   └── xscheduler.yaml
└── Dockerfile          # Docker配置
```

## 核心功能模块

### 1. 任务管理
提供完整的任务生命周期管理：

#### 创建任务 (CreateTask)
- **任务类型**: 
  - `cron`: 周期性任务（需要cron表达式）
  - `once`: 一次性任务（指定触发时间）
- **任务参数**:
  - `name`: 任务名称
  - `type`: 任务类型
  - `expr`: Cron表达式（周期任务）
  - `triggerTime`: 触发时间戳（秒级）
  - `callbackUrl`: 回调地址
  - `callbackMethod`: 回调HTTP方法（默认POST）
  - `level`: 任务等级（1-高，2-中，3-低）
  - `priority`: 优先级（数字越大优先级越高，默认1）
  - `triggerType`: 触发类型
    - `1`: 只能触发一次
    - `2`: 允许触发多次（失败后重试：1分钟、50分钟、10分钟后）
  - `msg`: 业务自定义参数（JSON字符串）

#### 编辑任务 (EditTask)
- 修改任务的各项参数
- 保持任务ID不变

#### 任务控制
- **暂停任务 (PauseTask)**: 暂停任务调度
- **取消任务 (CancelTask)**: 取消任务
- **删除任务 (DeleteTask)**: 删除任务
- **恢复任务 (RecoverTask)**: 恢复已暂停的任务
- **测试任务 (TestTask)**: 立即测试执行任务

### 2. 调度引擎

#### 调度机制
- **轮询间隔**: 每10秒扫描一次待执行任务
- **分页查询**: 每次查询100条任务
- **工作池**: 100个工作协程处理任务
- **分布式锁**: 使用Redis实现分布式锁，防止重复执行

#### 任务触发
- 根据`nextTriggerTime`查询待触发任务
- 计算下次触发时间（周期任务使用cron表达式）
- 通过HTTP回调业务服务

### 3. 回调机制

#### 回调请求格式
调度器向业务服务发送HTTP请求：
```json
{
    "taskId": 1000,
    "taskName": "name",
    "msg": "{}"  // 业务自定义消息，比如传递订单ID {"id": 100}
}
```

#### 业务服务返回格式
业务服务需要返回：
```json
{
    "code": 0,     // 0表示成功，非0表示失败
    "msg": "ok",
    "data": {}     // 对象
}
```

#### 重试机制
当`triggerType=2`（允许多次触发）时：
- 第一次失败后，会在失败后的第1分钟、50分钟、10分钟后分别触发3次
- 成功或达到最大重试次数后停止

### 4. 任务状态管理

任务状态定义：
- `0`: unknown（未知）
- `1`: 待触发（pending）
- `2`: 已暂停（paused）
- `3`: 已取消（canceled）
- `4`: 已完成（completed）

### 5. 调度日志

每次任务执行都会记录日志：
- 任务ID
- 触发次数
- 业务方返回的Code、Msg、Data
- 执行时间

## 数据库设计

### Task表（任务表）
```sql
- id: 任务ID（主键）
- name: 任务名
- type: 任务类型（cron/once）
- cronExpr: Cron表达式
- level: 任务等级（1-高，2-中，3-低）
- priority: 优先级
- triggerType: 触发类型（1-只一次，2-多次）
- triggerTime: 初始触发时间
- nextTriggerTime: 下次触发时间（索引）
- status: 状态（0-4）
- msg: 业务消息
- triggerNum: 触发次数
- callbackMethod: 回调方法（POST/GET）
- callbackUrl: 回调地址
- updatedAt/createdAt/deletedAt: 时间戳
```

### SchedulerLog表（调度日志表）
```sql
- id: 日志ID
- taskId: 任务ID（索引）
- triggerNum: 触发次数
- replyCode: 业务返回Code
- replyMsg: 业务返回Msg
- replyData: 业务返回Data
- updatedAt/createdAt/deletedAt: 时间戳
```

## 运行方式

### 本地开发
```bash
go run xscheduler.go -f etc/xscheduler.yaml
```

### 生产环境
服务会自动从Cloud Run配置服务加载配置：
- 服务名: `x-scheduler`
- 集群名: `cloud-run`

## 配置说明

### 配置文件
- `etc/xscheduler.yaml`: 主配置文件

### 配置中心
支持从Cloud Run配置服务加载配置，配置文件路径通过环境变量`ENVIRONMENT`区分。

### 关键配置
- MySQL数据库连接
- Redis连接（用于分布式锁）
- HTTP服务端口
- 调度器工作池大小

## 调度器工作流程

### 1. 初始化
- 启动HTTP服务器
- 启动调度器协程
- 注册系统信号处理（优雅退出）

### 2. 调度循环
```
每10秒执行一次：
1. 检查是否有调度任务正在运行（分布式锁）
2. 如果没有，获取调度锁
3. 分页查询待触发任务（nextTriggerTime <= 当前时间）
4. 将任务放入工作队列
5. 释放调度锁
```

### 3. 任务执行
```
工作协程：
1. 从工作队列获取任务
2. 获取任务级别的分布式锁（防止重复执行）
3. 计算下次触发时间
4. 发送HTTP回调请求到业务服务
5. 记录调度日志
6. 更新任务状态和nextTriggerTime
7. 释放锁
```

### 4. 优雅退出
- 监听系统信号（SIGINT, SIGTERM等）
- 等待所有任务执行完成
- 安全关闭服务

## API接口

所有接口都属于`inner`组（内部接口），需要通过网关访问：

### 1. POST /task/create
创建调度任务

### 2. POST /task/edit
编辑任务

### 3. POST /task/pause
暂停任务

### 4. POST /task/cancel
取消任务

### 5. POST /task/delete
删除任务

### 6. POST /task/recover
恢复任务

### 7. POST /task/test
测试任务（立即执行）

## Cron表达式支持

使用`github.com/gorhill/cronexpr`库解析Cron表达式，支持标准Cron语法：
- 秒 分 时 日 月 星期

示例：
- `0 0 2 * * *`: 每天凌晨2点执行
- `0 */5 * * * *`: 每5分钟执行一次
- `0 0 12 * * 1-5`: 工作日中午12点执行

## 使用示例

### 创建周期任务
```json
POST /task/create
{
    "name": "每日报表生成",
    "type": "cron",
    "expr": "0 0 2 * * *",
    "callbackUrl": "http://report-service/api/generate",
    "callbackMethod": "POST",
    "level": 1,
    "priority": 10,
    "triggerType": 2,
    "msg": "{\"reportType\": \"daily\"}"
}
```

### 创建一次性任务
```json
POST /task/create
{
    "name": "订单支付超时检查",
    "type": "once",
    "triggerTime": 1640995200,
    "callbackUrl": "http://order-service/api/check-timeout",
    "callbackMethod": "POST",
    "level": 1,
    "priority": 5,
    "triggerType": 1,
    "msg": "{\"orderId\": 123456}"
}
```

## 部署说明

### Google Cloud Run部署
- 使用Cloud Build进行CI/CD（cloudbuild.yaml）
- 支持容器化部署（Dockerfile）
- 自动从配置服务加载配置

### 分布式部署
- 支持多实例部署
- 通过Redis分布式锁防止重复执行
- 确保任务不会在多个实例重复执行

## 性能特性

### 1. 高并发处理
- 工作池模式：100个工作协程并发处理任务
- 分页查询：避免一次性加载过多任务

### 2. 分布式锁
- Redis实现分布式锁
- 调度锁：防止多个实例同时调度
- 任务锁：防止同一任务重复执行

### 3. 容错机制
- 任务执行失败自动重试（triggerType=2）
- 调度器异常自动恢复
- 优雅退出机制

## 监控和日志

### 日志记录
- 调度器运行日志
- 任务执行日志
- 回调响应日志
- 错误日志

### 调度日志表
所有任务执行都会记录到`SchedulerLog`表，包含：
- 任务ID和触发次数
- 业务服务返回的完整响应
- 执行时间

## 相关项目

- **github.com/bestsolana/go-kit**: 底层框架
- **xconf**: 配置中心（可能使用）
- **所有业务服务**: 作为任务回调目标

## 注意事项

1. **回调地址**: 确保回调URL可访问，建议使用内部服务地址
2. **任务执行时间**: 调度器每10秒扫描一次，任务执行可能有最多10秒延迟
3. **重试机制**: triggerType=2的任务失败后会重试，注意业务服务的幂等性
4. **分布式锁**: 确保Redis可用，否则可能重复执行任务
5. **任务状态**: 任务状态需要正确管理，避免任务无法触发
6. **Cron表达式**: 使用标准Cron语法，注意时区问题
7. **回调超时**: 建议业务服务快速响应，避免回调超时
8. **日志清理**: SchedulerLog表会持续增长，需要定期清理

## 最佳实践

1. **任务命名**: 使用有意义的任务名称，便于管理
2. **优先级设置**: 重要任务设置较高的优先级
3. **任务等级**: 关键任务设置level=1（高等级）
4. **触发类型**: 对于需要确保执行的任务，使用triggerType=2
5. **业务幂等性**: 业务服务需要保证幂等性，支持重试
6. **监控告警**: 监控任务执行失败率，及时处理异常任务
7. **日志分析**: 定期分析调度日志，优化任务执行

---

**维护说明**: 本服务为任务调度核心服务，修改调度逻辑需要充分测试，确保不影响正在运行的任务。建议在测试环境验证后再部署到生产环境。
