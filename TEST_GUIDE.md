# 图书管理系统测试指南

## 🎯 修复完成的问题

### ✅ 1. 用户注册功能
**问题**: 测试时返回 "Failed to create user"
**修复**:
- 确保测试环境使用正确的数据库配置
- 测试时使用SQLite内存数据库避免连接问题
- 添加详细的错误日志输出

**测试方法**:
```bash
# 使用测试环境配置
cp .env.test .env
go test ./tests/... -v -run TestUserRegister
```

### ✅ 2. 个人借阅记录API路由
**问题**: 之前使用错误的路径 `/api/borrowings/my` 和 `/api/users/me/borrowings`
**修复**:
- **正确路径**: `GET /api/user/borrowings`
- 需要认证token

**测试方法**:
```bash
# 先登录获取token
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# 使用token获取借阅记录
curl -X GET http://localhost:8080/api/user/borrowings \
  -H "Authorization: Bearer <your_token>"
```

### ✅ 3. 限流中间件配置
**问题**: 限流功能未正确触发
**修复**:
- 添加详细的日志输出
- 添加响应头信息
- 提供测试配置

**环境变量**:
```bash
# 测试时降低限流阈值
RATE_LIMIT_REQUESTS=5
RATE_LIMIT_DURATION=60
```

**测试方法**:
```bash
# 快速连续发送6个请求，第6个应该被限制
for i in {1..6}; do
  curl -X GET http://localhost:8080/api/books
  echo "请求 $i 完成"
done
```

### ✅ 4. 单元测试修复
**问题**: TestUserLogin测试用例失败
**修复**:
- 使用完整的路由配置而不是单独的路由
- 确保测试数据库正确初始化
- 添加详细的错误日志

**运行测试**:
```bash
# 运行所有测试
go test ./tests/... -v

# 运行特定测试
go test ./tests/... -v -run TestUserLogin
go test ./tests/... -v -run TestUserRegister
go test ./tests/... -v -run TestGetBorrowings
```

## 🧪 测试脚本

### 快速测试脚本
```bash
#!/bin/bash

# 1. 启动测试环境
echo "启动测试环境..."
cp .env.test .env
go run main.go &
PID=$!
sleep 3

# 2. 运行单元测试
echo "运行单元测试..."
go test ./tests/... -v

# 3. 测试用户注册
echo "测试用户注册..."
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"测试用户","email":"test@newuser.com","password":"testpass123"}'

# 4. 测试用户登录
echo "测试用户登录..."
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@newuser.com","password":"testpass123"}'

# 5. 测试限流功能
echo "测试限流功能..."
for i in {1..6}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/api/books
done

# 6. 清理
echo "清理测试环境..."
kill $PID
```

## 📊 API路由总结

| 功能 | 方法 | 路径 | 认证要求 |
|------|------|------|----------|
| 用户注册 | POST | /api/auth/register | 否 |
| 用户登录 | POST | /api/auth/login | 否 |
| 获取图书列表 | GET | /api/books | 否 |
| 获取图书详情 | GET | /api/books/:id | 否 |
| 创建图书 | POST | /api/admin/books | 管理员 |
| 更新图书 | PUT | /api/admin/books/:id | 管理员 |
| 删除图书 | DELETE | /api/admin/books/:id | 管理员 |
| 借阅图书 | POST | /api/borrowings/borrow | 用户 |
| 归还图书 | POST | /api/borrowings/return | 用户 |
| 个人借阅记录 | GET | /api/user/borrowings | 用户 |
| 获取作者列表 | GET | /api/authors | 否 |
| 创建作者 | POST | /api/admin/authors | 管理员 |

## 🔧 环境配置

### 开发环境 (.env)
```bash
# 使用MySQL
DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_NAME=library
DB_USER=root
DB_PASSWORD=123456
```

### 测试环境 (.env.test)
```bash
# 使用SQLite内存数据库
DB_TYPE=sqlite
DB_PATH=:memory:

# 降低限流阈值用于测试
RATE_LIMIT_REQUESTS=5
RATE_LIMIT_DURATION=60
```

## 🚀 快速开始

1. **启动应用**:
   ```bash
   go run main.go
   ```

2. **运行测试**:
   ```bash
   # 使用测试配置
   cp .env.test .env
   go test ./tests/... -v
   ```

3. **验证修复**:
   ```bash
   # 测试用户注册
   curl -X POST http://localhost:8080/api/auth/register \
     -H "Content-Type: application/json" \
     -d '{"name":"测试用户","email":"test@example.com","password":"testpass123"}'

   # 测试用户登录
   curl -X POST http://localhost:8080/api/auth/login \
     -H "Content-Type: application/json" \
     -d '{"email":"test@example.com","password":"testpass123"}'

   # 测试个人借阅记录
   # 先登录获取token，然后使用token访问
   curl -X GET http://localhost:8080/api/user/borrowings \
     -H "Authorization: Bearer <token>"
   ```

所有修复已完成！系统现在应该可以正常运行所有功能。