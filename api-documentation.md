# 图书馆管理系统 API 接口文档

## 接口概览

所有接口基于RESTful设计，返回JSON格式数据。时间格式使用ISO8601标准格式（如：2024-12-31T23:59:59Z）。

## 基础信息

- **Base URL**: `http://localhost:8080/api`
- **认证方式**: JWT Bearer Token
- **内容类型**: `application/json`

## 认证相关接口

### 1. 用户注册

**接口地址**: `POST /auth/register`

**请求数据结构**:
```json
{
  "name": "string (必填，用户姓名)",
  "email": "string (必填，邮箱格式)",
  "password": "string (必填，最小6位)"
}
```

**响应数据结构**:
```json
{
  "id": 1,
  "name": "测试用户",
  "email": "test@example.com",
  "role": "user",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**错误响应**:
```json
{
  "error": "Email already exists"
}
```

### 2. 用户登录

**接口地址**: `POST /auth/login`

**请求数据结构**:
```json
{
  "email": "string (必填，邮箱格式)",
  "password": "string (必填)"
}
```

**响应数据结构**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "name": "测试用户",
    "email": "test@example.com",
    "role": "user"
  }
}
```

## 图书管理接口

### 3. 获取图书列表

**接口地址**: `GET /books`

**查询参数**:
- `search` (可选): 搜索关键词，支持标题、ISBN搜索
- `page` (可选): 页码，默认1
- `limit` (可选): 每页数量，默认10

**响应数据结构**:
```json
{
  "books": [
    {
      "id": 1,
      "title": "Go语言实战",
      "isbn": "978-7-121-33333-3",
      "description": "Go语言入门到精通",
      "publisher": "电子工业出版社",
      "publish_year": 2024,
      "copies_count": 5,
      "available_copies": 3,
      "authors": [
        {
          "id": 1,
          "name": "张三"
        }
      ],
      "created_at": "2024-01-15T08:00:00Z"
    }
  ],
  "total": 25,
  "page": 1,
  "limit": 10
}
```

### 4. 获取图书详情

**接口地址**: `GET /books/:id`

**响应数据结构**:
```json
{
  "id": 1,
  "title": "Go语言实战",
  "isbn": "978-7-121-33333-3",
  "description": "Go语言入门到精通",
  "publisher": "电子工业出版社",
  "publish_year": 2024,
  "copies_count": 5,
  "available_copies": 3,
  "authors": [
    {
      "id": 1,
      "name": "张三",
      "biography": "资深Go开发者"
    }
  ],
  "copies": [
    {
      "id": 1,
      "copy_number": 1,
      "status": "available"
    }
  ],
  "created_at": "2024-01-15T08:00:00Z"
}
```

### 5. 搜索图书



## 作者管理接口

### 6. 获取作者列表

**接口地址**: `GET /authors`

**响应数据结构**:
```json
{
  "authors": [
    {
      "id": 1,
      "name": "张三",
      "biography": "资深Go开发者",
      "book_count": 3,
      "created_at": "2024-01-15T08:00:00Z"
    }
  ],
  "total": 15
}
```

### 7. 获取作者详情

**接口地址**: `GET /authors/:id`

**响应数据结构**:
```json
{
  "id": 1,
  "name": "张三",
  "biography": "资深Go开发者",
  "books": [
    {
      "id": 1,
      "title": "Go语言实战",
      "isbn": "978-7-121-33333-3"
    }
  ],
  "created_at": "2024-01-15T08:00:00Z"
}
```

## 用户相关接口 (需要认证)

### 8. 获取用户资料

**接口地址**: `GET /user/profile`

**请求头**: `Authorization: Bearer {token}`

**响应数据结构**:
```json
{
  "id": 1,
  "name": "测试用户",
  "email": "test@example.com",
  "role": "user",
  "created_at": "2024-01-15T10:30:00Z"
}
```

### 9. 获取用户借阅记录

**接口地址**: `GET /user/borrowings`

**请求头**: `Authorization: Bearer {token}`

**响应数据结构**:
```json
{
  "borrowings": [
    {
      "id": 1,
      "book_title": "Go语言实战",
      "book_isbn": "978-7-121-33333-3",
      "copy_number": 1,
      "borrow_date": "2024-01-15T10:30:00Z",
      "due_date": "2024-01-30T23:59:59Z",
      "return_date": null,
      "status": "borrowed",
      "days_remaining": 15
    }
  ]
}
```

## 借阅管理接口 (需要认证)

### 10. 借阅图书

**接口地址**: `POST /borrowings/borrow`

**请求头**: `Authorization: Bearer {token}`

**请求数据结构**:
```json
{
  "book_id": 1,
  "due_date": "2024-01-30T23:59:59Z",
  "copy_number": 1  // 可选，不指定则系统自动分配
}
```

**响应数据结构**:
```json
{
  "message": "Book borrowed successfully",
  "borrowing_id": 1,
  "book_title": "Go语言实战",
  "copy_number": 1,
  "borrow_date": "2024-01-15T10:30:00Z",
  "due_date": "2024-01-30T23:59:59Z"
}
```

**错误响应**:
```json
{
  "error": "No available copies found"
}
```

### 11. 归还图书

**接口地址**: `POST /borrowings/return`

**请求头**: `Authorization: Bearer {token}`

**请求数据结构**:
```json
{
  "borrowing_id": 1
}
```

**响应数据结构**:
```json
{
  "message": "Book returned successfully",
  "return_date": "2024-01-25T14:20:00Z"
}
```

## 管理员接口 (需要管理员权限)

### 12. 添加图书

**接口地址**: `POST /admin/books`

**请求头**: `Authorization: Bearer {admin_token}`

**请求数据结构**:
```json
{
  "title": "新图书",
  "isbn": "978-7-121-44444-4",
  "description": "图书描述",
  "publisher": "出版社名称",
  "publish_year": 2024,
  "copies_count": 5,
  "authors": [
    {
      "id": 1,
      "name": "作者名称"
    }
  ]
}
```

**响应数据结构**:
```json
{
  "id": 10,
  "title": "新图书",
  "isbn": "978-7-121-44444-4",
  "description": "图书描述",
  "publisher": "出版社名称",
  "publish_year": 2024,
  "copies_count": 5,
  "created_at": "2024-01-15T15:00:00Z"
}
```

### 13. 更新图书

**接口地址**: `PUT /admin/books/:id`

**请求数据结构**:
```json
{
  "title": "更新后的标题",
  "description": "更新后的描述",
  "publisher": "更新后的出版社",
  "publish_year": 2024,
  "copies_count": 10
}
```

**响应数据结构**: 同添加图书

### 14. 删除图书

**接口地址**: `DELETE /admin/books/:id`

**响应数据结构**:
```json
{
  "message": "Book deleted successfully"
}
```

### 15. 添加作者

**接口地址**: `POST /admin/authors`

**请求数据结构**:
```json
{
  "name": "新作者",
  "biography": "作者简介"
}
```

**响应数据结构**:
```json
{
  "id": 5,
  "name": "新作者",
  "biography": "作者简介",
  "created_at": "2024-01-15T15:00:00Z"
}
```

### 16. 更新作者

**接口地址**: `PUT /admin/authors/:id`

**请求数据结构**:
```json
{
  "name": "更新后的作者名",
  "biography": "更新后的简介"
}
```

### 17. 删除作者

**接口地址**: `DELETE /admin/authors/:id`

**响应数据结构**:
```json
{
  "message": "Author deleted successfully"
}
```

## 错误响应格式

### 400 Bad Request
```json
{
  "error": "Invalid request data",
  "details": {
    "email": "invalid email format",
    "password": "password too short"
  }
}
```

### 401 Unauthorized
```json
{
  "error": "Invalid credentials"
}
```

### 403 Forbidden
```json
{
  "error": "Admin access required"
}
```

### 404 Not Found
```json
{
  "error": "Book not found"
}
```

### 409 Conflict
```json
{
  "error": "Email already exists"
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error"
}
```

## 数据类型说明

| 字段类型 | 说明 | 示例 |
|----------|------|------|
| string | 字符串 | "Go语言实战" |
| number | 数字 | 2024 |
| boolean | 布尔值 | true/false |
| datetime | ISO8601格式时间 | 2024-01-15T10:30:00Z |
| array | 数组 | [1, 2, 3] |
| object | 对象 | {"id": 1, "name": "张三"} |

## 分页信息

支持分页的接口返回以下结构：
```json
{
  "data": [...],
  "page": 1,
  "limit": 10,
  "total": 100,
  "total_pages": 10
}
```

## 测试账号

- **管理员**: admin@library.com / password
- **普通用户**: user@library.com / password