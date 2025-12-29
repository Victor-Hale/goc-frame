# goc

一个基于 DDD/Clean Architecture 的 Go 后端框架骨架。保留清晰的分层结构、依赖注入、配置/日志/数据库初始化、HTTP 入口、迁移与种子机制，但不包含任何具体业务模块。

## 目标
- 让业务模块在 `internal/domain` 与 `internal/application` 中独立生长
- 让基础设施替换（DB/缓存/消息）保持低成本
- 让应用入口、路由与跨域/鉴权等横切能力统一管理

## 目录结构
```text
.
├── bootstrap                 # 应用启动、日志、DB 初始化
├── cmd
│   ├── app                   # HTTP 服务入口
│   └── make                  # CLI 工具入口（生成器等）
├── config                    # 配置加载（.env / .env.{env}）
├── di                        # Wire 依赖注入
├── internal
│   ├── application           # 应用层（用例编排）
│   ├── constants             # 通用错误码与类型
│   ├── domain                # 领域层（实体/值对象/接口）
│   ├── infrastructure
│   │   ├── database
│   │   │   ├── migrations    # 结构迁移
│   │   │   └── seeders       # 种子数据
│   │   ├── repository
│   │   │   └── mysql         # MySQL 仓储实现
│   │   └── transaction       # 事务适配
│   └── interfaces
│       └── http
│           ├── handler       # HTTP Handler
│           ├── middleware    # 中间件
│           └── router        # 路由装配
├── pkg                       # 可复用工具包（JWT/Validation/Web/Generator）
└── resource                  # 资源与多语言
```

## 快速开始
1. 配置环境变量：`.env` 与 `.env.{env}`  
2. 运行服务：
```bash
make run
```
3. 健康检查：
```bash
curl http://localhost:8080/health
```

## 如何添加业务模块
### 1) 创建领域模块
使用生成器快速创建领域模板：
```bash
make generate-domain name=example
```
生成位置：`internal/domain/example`

### 2) 创建 Handler 模板
```bash
make generate-handler name=example
```
生成位置：`internal/interfaces/http/handler/example`

### 3) 注册路由
在 `internal/interfaces/http/router/base.go` 中挂载你的路由。

### 4) 依赖注入
在 `di/wire.go` 中注册你的仓储、服务、Handler 等依赖，然后执行：
```bash
go generate ./di
```

## 迁移与种子
迁移与种子位置：
- `internal/infrastructure/database/migrations`
- `internal/infrastructure/database/seeders`

常用命令：
```bash
make migration-up
make migration-down
make migration-reset
make migration-seed-up
make migration-seed-down
make migration-seed-reset
```

## 框架能力（基础设施）
- Gin HTTP 入口、CORS、统一错误响应
- Wire 依赖注入
- GORM + MySQL 事务适配
- JWT、Validation、Web 响应封装
- CLI 生成器（handler/domain）

## 开发约定
- 依赖方向：Interface → Application → Domain
- Domain 不依赖基础设施实现
- 应用层负责事务边界与用例编排

## 本仓库已移除的内容
所有具体业务领域（如用户、标记、路线等）的实体、仓储与接口已清理，保留目录骨架供新业务扩展。
