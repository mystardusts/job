# 图书馆管理系统

基于Go语言的RESTful API图书馆管理系统，提供图书管理、用户认证、借阅管理等功能，同时支持限流功能。

## 快速开始

### 前置条件
- Go 1.21+
- MySQL 5.7+ 或 SQLite

### 安装运行

#### 方式1：Docker一键运行（推荐）（注意数据库端口可能需要修改）
```bash
docker-compose up --build
```
初始sql插入中文为乱码，但是不影响账户作为管理员进行测试，因为账户是通过邮箱进行登录的，而邮箱是唯一的，所以不会出现中文乱码的问题。后续操作不影响，可正常用接口插入中文的数据

#### 方式2：本地运行
```bash
# 1. 安装依赖（注意：使用MySQL，需要安装MySQL驱动）
go mod download

# 2. 配置环境变量
编辑.env文件设置数据库配置
# 3. 运行
go run main.go
```

服务启动后：http://localhost:8080

## 数据库初始化

```bash
# 运行MySQL初始化脚本
mysql -u root -p < scripts/setup-mysql.sql
```

## 测试账号

| 角色 | 邮箱 | 密码 |
|------|------|------|
| 管理员 | admin@library.com | password |
| 用户 | user@library.com | password |

## API文档

- [API文档](api-documentation.md)
- [测试文档](test-api.md)
- [Apifox项目](job.apifox.json)（可以导入apifox测试工具）

## 项目结构

```
├── controllers/     # 控制器层
├── middleware/    # 中间件
├── models/        # 数据模型
├── routes/        # 路由定义
├── scripts/       # 数据库脚本
├── tests/         # 测试文件
├── utils/         # 工具函数
└── main.go        # 入口文件
```




## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| DB_TYPE | 数据库类型 | sqlite |
| DB_HOST | 数据库主机 | localhost |
| DB_PORT | 数据库端口 | 3306 |
| DB_NAME | 数据库名 | library |
| DB_USER | 数据库用户 | root |
| DB_PASSWORD | 数据库密码 | 123456 |
| JWT_SECRET | JWT密钥 | your-secret-key |
| PORT | 服务端口 | 8080 |

## API端点

### 公开接口
- `POST /api/auth/register` - 用户注册
- `POST /api/auth/login` - 用户登录
- `GET /api/books` - 获取图书列表
- `GET /api/books/:id` - 获取图书详情
- `GET /api/authors` - 获取作者列表

### 需要认证的接口
- `GET /api/user/profile` - 获取用户信息
- `GET /api/user/borrowings` - 获取借阅记录
- `POST /api/borrowings/borrow` - 借阅图书
- `POST /api/borrowings/return` - 归还图书

### 管理员接口
- `POST /api/admin/books` - 添加图书
- `PUT /api/admin/books/:id` - 更新图书
- `DELETE /api/admin/books/:id` - 删除图书
- `POST /api/admin/authors` - 添加作者
- `DELETE /api/admin/authors/:id` - 删除作者

## 技术栈

- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **认证**: JWT

## 快速测试

使用提供的测试脚本：
- `test-api.md` - 详细API测试文档