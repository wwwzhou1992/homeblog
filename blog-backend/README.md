# 个人博客系统后端

这是一个使用 Go 语言结合 Gin 框架和 GORM 库开发的个人博客系统后端，实现了博客文章的基本管理功能，包括文章的创建、读取、更新和删除（CRUD）操作，同时支持用户认证和简单的评论功能。

## 功能特性

1. 用户注册和登录
2. JWT Token 认证
3. 文章的增删改查操作
4. 评论功能
5. SQLite 数据库存储

## 项目结构

```
blog-backend/
├── config/          # 数据库配置
├── controllers/     # 控制器逻辑
├── models/          # 数据模型
├── routes/          # 路由配置
├── utils/           # 工具函数
├── main.go          # 程序入口
└── go.mod           # 依赖管理
```

## 安装和运行

1. 克隆项目到本地：
   ```
   git clone <项目地址>
   ```

2. 进入项目目录：
   ```
   cd blog-backend
   ```

3. 安装依赖：
   ```
   go mod tidy
   ```

4. 运行项目：
   ```
   go run main.go
   ```

## API 接口

### 用户相关

- `POST /register` - 用户注册
- `POST /login` - 用户登录

### 文章相关

- `POST /posts` - 创建文章（需认证）
- `GET /posts` - 获取所有文章列表
- `GET /posts/:id` - 获取单个文章详情
- `PUT /posts/:id` - 更新文章（需认证，仅作者可操作）
- `DELETE /posts/:id` - 删除文章（需认证，仅作者可操作）

### 评论相关

- `POST /posts/:id/comments` - 创建评论（需认证）
- `GET /posts/:id/comments` - 获取文章的所有评论

## 认证方式

除注册和登录接口外，其他接口都需要在请求头中添加 Authorization 字段：

```
Authorization: Bearer <your_token>
```

## 数据库

项目使用 SQLite 数据库，运行时会自动创建 `blog.db` 文件存储数据。

## 技术栈

- [Go](https://golang.org/)
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [SQLite](https://www.sqlite.org/)
- [JWT](https://github.com/golang-jwt/jwt)