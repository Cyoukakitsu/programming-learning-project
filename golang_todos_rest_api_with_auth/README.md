# golang_todos_rest_api_with_auth

用 Go 写的带认证的 Todo REST API（学习项目，进行中）。

## 技术栈

- [Gin](https://github.com/gin-gonic/gin) — HTTP 框架
- [pgx](https://github.com/jackc/pgx) — PostgreSQL 驱动
- [golang-jwt](https://github.com/golang-jwt/jwt) — JWT 认证
- [godotenv](https://github.com/joho/godotenv) — 读取 `.env`
- [air](https://github.com/air-verse/air) — 开发时热重载
- [migrate](https://github.com/golang-migrate/migrate) — 数据库迁移

## 目录结构

```
cmd/api/          入口 main.go
internal/
  config/         配置
  database/       数据库连接
  handlers/       HTTP 处理器
  middleware/     中间件（认证等）
  models/         数据模型
  repository/     数据访问层
migrations/       SQL 迁移文件
```

## 运行

```bash
go mod download
air                  # 热重载
# 或
go run ./cmd/api
```
