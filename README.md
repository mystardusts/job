# 图书馆管理系统

## 项目概述

这是一个基于Go语言的图书馆管理系统后端，提供RESTful API接口，用于管理图书馆中的图书、用户和借阅记录。

## 设计思路

### 架构设计

本项目采用了经典的MVC架构模式：

- **模型（Models）**：定义数据结构和数据库交互
- **视图（Views）**：通过RESTful API提供JSON格式的数据
- **控制器（Controllers）**：处理业务逻辑

同时，项目还包含以下组件：

- **中间件（Middleware）**：处理认证、授权和限流
- **路由（Routes）**：定义API路由
- **工具（Utils）**：提供通用功能
- **配置（Config）**：处理应用配置

### 数据模型设计

系统包含以下主要实体：

1. **用户（User）**
   - 属性：ID、姓名、邮箱、密码、角色（管理员/普通用户）
   - 关系：一个用户可以有多个借阅记录

2. **图书（Book）**
   - 属性：ID、标题、ISBN、描述、出版商、出版年份
   - 关系：一本书可以有多个作者，一本书可以有多个副本

3. **作者（Author）**
   - 属性：ID、姓名、简介
   - 关系：一个作者可以有多本书

4. **图书副本（BookCopy）**
   - 属性：ID、图书ID、副本编号、状态（可用/已借出）
   - 关系：一个副本属于一本书，一个副本可以有多个借阅记录

5. **借阅记录（Borrowing）**
   - 属性：ID、用户ID、图书副本ID、借阅日期、应还日期、实际归还日期、状态
   - 关系：一条借阅记录关联一个用户和一个图书副本

### 安全设计

1. **认证**：使用JWT（JSON Web Token）进行用户认证
2. **授权**：基于角色的访问控制（RBAC）
3. **限流**：基于IP的请求限流机制

## 安装与运行

### 前置条件

- Go 1.21或更高版本
- SQLite（默认数据库）或MySQL数据库

### 安装步骤

1. 克隆仓库

```bash
git clone https://github.com/yourusername/library-management-system.git
cd library-management-system
```

2. 安装依赖

```bash
go mod download
```

3. 配置环境变量

```bash
cp .env.example .env
# 编辑.env文件，设置必要的环境变量
```

数据库配置选项：

- **SQLite配置**：
  ```
  DB_TYPE=sqlite
  DB_PATH=./library.db
  ```

- **MySQL配置**：
  ```
  DB_TYPE=mysql
  DB_HOST=localhost
  DB_PORT=3306
  DB_NAME=library
  DB_USER=root
  DB_PASSWORD=your_password
  ```

4. 运行应用

```bash
go run main.go
```

应用将在 http://localhost:8080 上运行。

### 使用Docker运行（可选）

```bash
# 构建Docker镜像
docker build -t library-management-system .

# 运行容器
docker run -p 8080:8080 library-management-system
```

## 测试

运行测试用例：

```bash
go test ./tests/...
```

## API文档

### 认证API

#### 注册用户

```
POST /api/auth/register
```

请求体：

```json
{
  "name": "用户名",
  "email": "user@example.com",
  "password": "password123"
}
```

响应：

```json
{
  "message": "User registered successfully",
  "token": "jwt_token",
  "user": {
    "id": 1,
    "name": "用户名",
    "email": "user@example.com",
    "role": "user"
  }
}
```

#### 用户登录

```
POST /api/auth/login
```

请求体：

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

响应：

```json
{
  "message": "Login successful",
  "token": "jwt_token",
  "user": {
    "id": 1,
    "name": "用户名",
    "email": "user@example.com",
    "role": "user"
  }
}
```

#### 社交登录（Google/Apple）

```
POST /api/auth/social-login
```

请求体：

```json
{
  "token": "social_auth_token",
  "provider": "google" // 或 "apple"
}
```

响应：

```json
{
  "message": "Social login successful",
  "token": "jwt_token",
  "user": {
    "id": 1,
    "name": "用户名",
    "email": "user@example.com",
    "role": "user"
  }
}
```

### 用户API

#### 获取用户个人资料

```
GET /api/user/profile
```

请求头：

```
Authorization: Bearer jwt_token
```

响应：

```json
{
  "user": {
    "id": 1,
    "name": "用户名",
    "email": "user@example.com",
    "role": "user"
  }
}
```

#### 获取用户借阅记录

```
GET /api/user/borrowings
```

请求头：

```
Authorization: Bearer jwt_token
```

响应：

```json
{
  "borrowings": [
    {
      "id": 1,
      "book_title": "图书标题",
      "book_isbn": "1234567890",
      "copy_number": 1,
      "borrow_date": "2023-01-01T12:00:00Z",
      "due_date": "2023-01-15T12:00:00Z",
      "return_date": null,
      "status": "borrowed"
    }
  ]
}
```

### 图书API

#### 获取图书列表

```
GET /api/books?page=1&page_size=10&title=搜索词&isbn=搜索词&author=搜索词
```

响应：

```json
{
  "books": [
    {
      "id": 1,
      "title": "图书标题",
      "isbn": "1234567890",
      "description": "图书描述",
      "publisher": "出版商",
      "publish_year": 2023,
      "authors": [
        {
          "id": 1,
          "name": "作者名"
        }
      ],
      "total_copies": 3,
      "available_copies": 2
    }
  ],
  "total": 100,
  "page": 1,
  "page_size": 10,
  "total_pages": 10
}
```

#### 获取单本图书详情

```
GET /api/books/:id
```

响应：

```json
{
  "book": {
    "id": 1,
    "title": "图书标题",
    "isbn": "1234567890",
    "description": "图书描述",
    "publisher": "出版商",
    "publish_year": 2023,
    "authors": [
      {
        "id": 1,
        "name": "作者名"
      }
    ],
    "copies": [
      {
        "id": 1,
        "copy_number": 1,
        "status": "available"
      },
      {
        "id": 2,
        "copy_number": 2,
        "status": "borrowed"
      }
    ],
    "total_copies": 2,
    "available_copies": 1
  }
}
```

#### 借阅图书

```
POST /api/borrowings/borrow
```

请求头：

```
Authorization: Bearer jwt_token
```

请求体：

```json
{
  "book_id": 1,
  "due_date": "2023-01-15T12:00:00Z",
  "copy_number": 1 // 可选，如果不指定则选择任意可用副本
}
```

响应：

```json
{
  "message": "Book borrowed successfully",
  "borrowing_id": 1,
  "book_title": "图书标题",
  "copy_number": 1,
  "borrow_date": "2023-01-01T12:00:00Z",
  "due_date": "2023-01-15T12:00:00Z"
}
```

#### 归还图书

```
POST /api/borrowings/return
```

请求头：

```
Authorization: Bearer jwt_token
```

请求体：

```json
{
  "borrowing_id": 1
}
```

响应：

```json
{
  "message": "Book returned successfully",
  "return_date": "2023-01-10T12:00:00Z"
}
```

### 管理员API

#### 添加新书

```
POST /api/admin/books
```

请求头：

```
Authorization: Bearer jwt_token
```

请求体：

```json
{
  "title": "图书标题",
  "isbn": "1234567890",
  "description": "图书描述",
  "publisher": "出版商",
  "publish_year": 2023,
  "authors": [
    {
      "id": 1 // 使用现有作者
    },
    {
      "name": "新作者" // 创建新作者
    }
  ],
  "copies_count": 3 // 创建的副本数量
}
```

响应：

```json
{
  "message": "Book created successfully",
  "book_id": 1
}
```

#### 编辑图书

```
PUT /api/admin/books/:id
```

请求头：

```
Authorization: Bearer jwt_token
```

请求体：

```json
{
  "title": "更新的标题",
  "description": "更新的描述",
  "publisher": "更新的出版商",
  "publish_year": 2024,
  "authors": [
    {
      "id": 2
    },
    {
      "name": "新作者"
    }
  ]
}
```

响应：

```json
{
  "message": "Book updated successfully"
}
```

#### 删除图书

```
DELETE /api/admin/books/:id
```

请求头：

```
Authorization: Bearer jwt_token
```

响应：

```json
{
  "message": "Book deleted successfully"
}
```

#### 添加作者

```
POST /api/admin/authors
```

请求头：

```
Authorization: Bearer jwt_token
```

请求体：

```json
{
  "name": "作者名",
  "biography": "作者简介"
}
```

响应：

```json
{
  "message": "Author created successfully",
  "author_id": 1
}
```

## 项目特点

1. **完整的RESTful API**：提供符合RESTful规范的API接口
2. **基于角色的访问控制**：区分管理员和普通用户权限
3. **JWT认证**：使用JWT进行用户认证
4. **社交登录支持**：支持Google/Apple登录（可选功能）
5. **限流机制**：防止API滥用
6. **完整的测试用例**：确保代码质量和功能正确性

## 技术栈

- **Web框架**：Gin
- **ORM**：GORM
- **数据库**：SQLite（可扩展支持其他数据库）
- **认证**：JWT
- **测试**：Go testing + Testify

## 未来改进

1. 添加更多数据库支持（MySQL, PostgreSQL等）
2. 实现更完善的社交登录功能
3. 添加缓存层提高性能
4. 实现更复杂的搜索功能（全文搜索）
5. 添加更多单元测试和集成测试
6. 实现图书预约功能
7. 添加用户评分和评论功能