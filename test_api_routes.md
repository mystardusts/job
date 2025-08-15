# API路由测试指南

## 个人借阅记录API

**正确路径**: `GET /api/user/borrowings`

**请求头**: 
- `Authorization: Bearer <token>`

**响应示例**:
```json
{
  "borrowings": [
    {
      "id": 1,
      "book_title": "Go语言编程",
      "book_isbn": "978-7-115-99999-9",
      "copy_number": 1,
      "borrow_date": "2024-01-01T10:00:00Z",
      "due_date": "2024-01-31T23:59:59Z",
      "return_date": null,
      "status": "borrowed"
    }
  ]
}
```

## 用户注册API

**路径**: `POST /api/auth/register`

**请求体**:
```json
{
  "name": "测试用户",
  "email": "test@example.com",
  "password": "password123"
}
```

## 用户登录API

**路径**: `POST /api/auth/login`

**请求体**:
```json
{
  "email": "test@example.com",
  "password": "password123"
}
```

## 限流配置

**默认配置**:
- 最大请求数: 100/分钟
- 时间窗口: 60秒

**环境变量**:
- `RATE_LIMIT_REQUESTS=100`
- `RATE_LIMIT_DURATION=60`