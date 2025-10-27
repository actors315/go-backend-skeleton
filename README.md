# Go Backend Clean Architecture with MySQL

基于 [Go Backend Clean Architecture](https://github.com/amitshekhariitbhu/go-backend-clean-architecture) 的项目骨架，将数据库实现从 MongoDB 替换为 MySQL，使用 GORM ORM 框架。

**模块路径**: `github.com/actors315/go-backend-skeleton`

## 项目结构

项目采用清洁架构（Clean Architecture）设计，遵循依赖倒置原则：

```
.
├── api/                    # HTTP 接口层（控制器、路由、中间件）
├── bootstrap/              # 应用启动引导（配置、数据库连接）
├── cmd/                    # 应用程序入口点
├── domain/                 # 核心业务实体和接口（架构中心）
├── usecase/                # 业务逻辑实现层
├── repository/             # 数据访问层实现（MySQL/GORM）
├── go.mod                  # Go 模块依赖管理
├── Dockerfile              # Docker 镜像构建文件
├── docker-compose.yml      # Docker 编排配置
├── Makefile                # 构建和运行脚本
└── README.md               # 项目说明
```

## 架构层次

1. **Domain Layer** (`domain/`): 定义业务实体和接口
2. **Use Case Layer** (`usecase/`): 实现业务逻辑
3. **Repository Layer** (`repository/`): 数据访问层实现
4. **API Layer** (`api/`): HTTP 接口适配器

## 技术栈

- **Go 1.19+** - 编程语言
- **Gin** - HTTP Web 框架
- **GORM** - ORM 框架
- **MySQL** - 关系型数据库
- **Testify** - 测试框架
- **Viper** - 配置管理

## 快速开始

### 环境要求

- Go 1.19+
- MySQL 8.0+
- Docker (可选)

### 安装依赖

```bash
go mod download
```

### 配置环境变量

复制环境变量示例文件：

```bash
cp .env.example .env
```

编辑 `.env` 文件，配置数据库连接等信息：

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password
DB_NAME=clean_architecture

# JWT Configuration
JWT_SECRET=your-secret-key
JWT_EXPIRATION_HOURS=24

# Server Configuration
SERVER_PORT=8080
SERVER_MODE=debug
```

### 使用 Docker 运行

```bash
# 启动所有服务
make docker-up

# 停止服务
make docker-down
```

### 本地运行

```bash
# 构建项目
make build

# 运行应用
make run

# 运行测试
make test
```

## API 接口

### 用户管理

- `POST /api/users/` - 创建用户
- `GET /api/users/:id` - 获取用户信息
- `PUT /api/users/:id` - 更新用户信息
- `DELETE /api/users/:id` - 删除用户

### 任务管理

- `POST /api/tasks/` - 创建任务
- `GET /api/tasks/:id` - 获取任务信息
- `GET /api/tasks/user/:user_id` - 获取用户的所有任务
- `PUT /api/tasks/:id` - 更新任务信息
- `DELETE /api/tasks/:id` - 删除任务

### 健康检查

- `GET /health` - 服务健康状态

## 测试

项目包含完整的单元测试：

```bash
# 运行所有测试
go test ./... -v

# 运行特定包的测试
go test ./usecase -v
go test ./repository -v
```

## 数据库迁移

项目使用 GORM 的 AutoMigrate 功能自动创建数据库表结构。启动应用时会自动创建以下表：

- `users` - 用户表
- `tasks` - 任务表

## 开发指南

### 添加新的业务实体

1. 在 `domain/` 中定义实体和接口
2. 在 `repository/` 中实现数据访问逻辑
3. 在 `usecase/` 中实现业务逻辑
4. 在 `api/controller/` 和 `api/route/` 中添加 HTTP 接口

### 数据库操作

使用 GORM 进行数据库操作，所有数据库访问都通过 Repository 层进行。

## 部署

### 使用 Docker 部署

```bash
docker-compose up --build -d
```

### 生产环境配置

确保在生产环境中：

1. 设置 `SERVER_MODE=release`
2. 使用强密码和安全的 JWT 密钥
3. 配置正确的数据库连接信息
4. 启用 HTTPS

## 许可证

MIT License