# SHSHS

基于 Go 和 Gin 框架的轻量级用户认证服务。

## 功能特性

- 用户登录认证
- JWT Token 生成与验证
- CORS 跨域支持
- RESTful API 设计
- 健康检查接口

## 项目结构

```
shshs/
├── main.go              # 主入口，配置路由和中间件
├── handlers/            # 请求处理器
│   └── login.go        # 登录逻辑和 JWT 生成
├── utils/               # 工具函数
│   └── response.go     # 统一响应格式
├── login.html           # 登录页面示例
├── go.mod
└── go.sum
```

## 快速开始

### 环境要求

- Go 1.25.0 或更高版本

### 安装依赖

```bash
go mod download
```

### 运行服务

```bash
go run main.go
```

服务默认运行在 `http://localhost:8080`

## API 接口

### 1. 用户登录

**POST** `/api/login`

请求体：
```json
{
  "username": "admin",
  "password": "admin123"
}
```

响应示例：
```json
{
  "code": 200,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "username": "admin",
    "expires_in": 7200
  },
  "message": "success"
}
```

### 2. 健康检查

**GET** `/health`

响应：
```json
{
  "status": "ok"
}
```

## 测试用户

内置的测试账户：

| 用户名 | 密码 |
|--------|------|
| admin  | admin123 |
| user   | user123 |
| test   | test123 |

## 配置

### JWT 密钥

在 `handlers/login.go` 中修改密钥：

```go
var jwtKey = []byte("your_secret_key_change_in_production")
```

> 注意：生产环境请务必更改默认密钥！

## 技术栈

- [Go](https://golang.org/)
- [Gin](https://github.com/gin-gonic/gin) - Web 框架
- [jwt-go](https://github.com/golang-jwt/jwt) - JWT 认证

## License

MIT
