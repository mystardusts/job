# 图书馆管理系统 API 测试

## 测试准备

确保服务运行在 `http://localhost:8080`

## 用户认证

### 用户注册
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"测试用户","email":"test@example.com","password":"password"}'
```

### 用户登录
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@library.com","password":"password"}'
```

保存返回的token用于后续请求

## 图书管理

### 获取图书列表
```bash
curl http://localhost:8080/api/books
```

### 搜索图书
```bash
curl "http://localhost:8080/api/books?search=Go"
```

### 获取单本图书
```bash
curl http://localhost:8080/api/books/1
```

## 作者管理

### 获取作者列表
```bash
curl http://localhost:8080/api/authors
```

### 获取单个作者
```bash
curl http://localhost:8080/api/authors/1
```

## 需要认证的接口

### 获取用户资料
```bash
curl -X GET http://localhost:8080/api/user/profile \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 获取用户借阅记录
```bash
curl -X GET http://localhost:8080/api/user/borrowings \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 借阅图书
```bash
curl -X POST http://localhost:8080/api/borrowings/borrow \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"book_id":1,"due_date":"2024-12-31T23:59:59Z"}'
```

### 归还图书
```bash
curl -X POST http://localhost:8080/api/borrowings/return \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"borrowing_id":1}'
```

## 管理员接口

### 添加图书 (需要管理员token)
```bash
curl -X POST http://localhost:8080/api/admin/books \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{"title":"新图书","isbn":"123-456","description":"描述","publisher":"出版社","publish_year":2024,"copies_count":3,"author_ids":[1]}'
```

### 更新图书 (需要管理员token)
```bash
curl -X PUT http://localhost:8080/api/admin/books/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{"title":"更新后的标题","copies_count":5}'
```

### 删除图书 (需要管理员token)
```bash
curl -X DELETE http://localhost:8080/api/admin/books/1 \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

### 添加作者 (需要管理员token)
```bash
curl -X POST http://localhost:8080/api/admin/authors \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{"name":"新作者","biography":"作者简介"}'
```

### 更新作者 (需要管理员token)
```bash
curl -X PUT http://localhost:8080/api/admin/authors/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -d '{"name":"更新后的作者名","biography":"更新的简介"}'
```

### 删除作者 (需要管理员token)
```bash
curl -X DELETE http://localhost:8080/api/admin/authors/1 \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

## 测试账号

- 管理员: admin@library.com / password
- 普通用户: user@library.com / password

