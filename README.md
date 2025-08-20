# 短链系统 (Short Chain System)

一个功能完整的Golang短链系统，支持短链管理、IP黑白名单、访客检测等功能。

## 功能特性

### 🚀 核心功能
- **短链管理**: 支持短链的增删改查
- **多URL轮询**: 支持多个原始URL的轮询访问
- **权重分配**: 支持不同URL的权重分配
- **过期时间**: 支持短链的过期时间设置
- **密码保护**: 支持短链的密码保护

### 🛡️ 安全防护
- **IP黑白名单**: 支持单个IP和IP段的黑白名单管理
- **访客检测**: 智能识别爬虫和机器人，拒绝异常访问
- **UA检测**: 基于用户代理的访问控制
- **访问日志**: 完整的访问记录和统计

### 💻 管理界面
- **原生HTML**: 使用原生HTML + Bootstrap构建
- **响应式设计**: 支持移动端和桌面端
- **实时统计**: 访问数据实时统计和展示
- **操作日志**: 完整的操作记录

## 技术架构

- **后端**: Go 1.21+
- **数据库**: MySQL 5.7+
- **路由**: Gorilla Mux
- **前端**: Bootstrap 5.3.0
- **加密**: bcrypt (密码加密)

## 快速开始

### 1. 环境要求

- Go 1.21+
- MySQL 5.7+
- Git

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置数据库

复制环境配置文件：
```bash
cp env.example .env
```

编辑 `.env` 文件，配置数据库连接信息：
```bash
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=short_chain
```

### 4. 创建数据库

```sql
CREATE DATABASE short_chain CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 5. 导入数据库结构

```bash
mysql -u root -p short_chain < database/schema.sql
```

### 6. 运行程序

```bash
go run main.go
```

程序将在 `http://localhost:8080` 启动

## 默认账号

- **用户名**: admin
- **密码**: admin123

## 使用说明

### 短链访问

访问格式：`http://your-domain.com/{shortCode}`

系统会自动：
1. 检查IP是否在白名单/黑名单中
2. 检测用户代理是否为正常浏览器
3. 根据轮询规则选择跳转URL
4. 记录访问日志

### 管理界面

- **仪表板**: `/admin/dashboard` - 系统概览和统计
- **短链管理**: `/admin/shortlinks` - 短链的增删改查
- **IP规则**: `/admin/iprules` - IP黑白名单管理
- **访问日志**: `/admin/logs` - 访问记录查看

### API接口

#### 短链管理
- `GET /api/shortlinks` - 获取短链列表
- `POST /api/shortlinks` - 创建短链
- `PUT /api/shortlinks/{id}` - 更新短链
- `DELETE /api/shortlinks/{id}` - 删除短链

## 配置说明

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `DB_HOST` | 数据库主机 | localhost |
| `DB_PORT` | 数据库端口 | 3306 |
| `DB_USER` | 数据库用户名 | root |
| `DB_PASSWORD` | 数据库密码 | - |
| `DB_NAME` | 数据库名称 | short_chain |
| `SERVER_PORT` | 服务端口 | :8080 |
| `SECRET_KEY` | 安全密钥 | - |

### 数据库表结构

- `admins` - 管理员表
- `short_links` - 短链表
- `ip_rules` - IP规则表
- `access_logs` - 访问日志表

## 部署说明

### 生产环境

1. 修改 `.env` 文件中的配置
2. 设置强密码和安全密钥
3. 配置反向代理 (Nginx/Apache)
4. 启用HTTPS
5. 配置防火墙规则

### Docker部署

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

## 开发说明

### 项目结构

```
short-chain/
├── config/          # 配置管理
├── database/        # 数据库连接和结构
├── handlers/        # HTTP处理器
├── models/          # 数据模型
├── services/        # 业务逻辑服务
├── main.go         # 主程序
├── go.mod          # Go模块文件
└── README.md       # 项目说明
```

### 添加新功能

1. 在 `models/` 中添加数据模型
2. 在 `services/` 中实现业务逻辑
3. 在 `handlers/` 中添加HTTP处理
4. 在 `main.go` 中注册路由

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 联系方式

如有问题，请提交Issue或联系开发者。
