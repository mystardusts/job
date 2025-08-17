-- MySQL数据库初始化脚本
-- 创建数据库和表结构
SET NAMES utf8mb4;
-- 创建数据库
CREATE DATABASE IF NOT EXISTS library DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE library;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(100) NOT NULL,
    role VARCHAR(20) DEFAULT 'user',
    INDEX idx_users_deleted_at (deleted_at),
    INDEX idx_users_email (email)
);

-- 创建图书表
CREATE TABLE IF NOT EXISTS books (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    title VARCHAR(200) NOT NULL,
    isbn VARCHAR(20) NOT NULL UNIQUE,
    description TEXT,
    publisher VARCHAR(100),
    publish_year INT,
    copies_count INT DEFAULT 1,
    INDEX idx_books_deleted_at (deleted_at),
    INDEX idx_books_isbn (isbn)
);

-- 创建作者表
CREATE TABLE IF NOT EXISTS authors (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    name VARCHAR(100) NOT NULL,
    biography TEXT,
    INDEX idx_authors_deleted_at (deleted_at)
);

-- 创建图书作者关联表
CREATE TABLE IF NOT EXISTS book_authors (
    book_id BIGINT UNSIGNED NOT NULL,
    author_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (book_id, author_id),
    FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
    FOREIGN KEY (author_id) REFERENCES authors(id) ON DELETE CASCADE
);

-- 创建图书副本表
CREATE TABLE IF NOT EXISTS book_copies (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    book_id BIGINT UNSIGNED NOT NULL,
    copy_number INT NOT NULL,
    status VARCHAR(20) DEFAULT 'available',
    INDEX idx_book_copies_deleted_at (deleted_at),
    INDEX idx_book_copies_book_id (book_id),
    FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
);

-- 创建借阅记录表
CREATE TABLE IF NOT EXISTS borrowings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    book_copy_id BIGINT UNSIGNED NOT NULL,
    borrow_date DATETIME NOT NULL,
    due_date DATETIME NOT NULL,
    return_date DATETIME NULL,
    status VARCHAR(20) DEFAULT 'borrowed',
    INDEX idx_borrowings_deleted_at (deleted_at),
    INDEX idx_borrowings_user_id (user_id),
    INDEX idx_borrowings_book_copy_id (book_copy_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (book_copy_id) REFERENCES book_copies(id) ON DELETE CASCADE
);

-- 插入测试数据
INSERT INTO users (name, email, password, role, created_at, updated_at) VALUES
('管理员', 'admin@library.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin', NOW(), NOW()),
('测试用户', 'user@library.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'user', NOW(), NOW());

INSERT INTO books (title, isbn, description, publisher, publish_year, copies_count, created_at, updated_at) VALUES
('Go语言编程', '978-7-121-12345-6', 'Go语言入门到精通', '电子工业出版社', 2023, 2, NOW(), NOW()),
('MySQL数据库设计', '978-7-121-12346-3', 'MySQL数据库设计与优化', '机械工业出版社', 2023, 1, NOW(), NOW());

INSERT INTO authors (name, biography, created_at, updated_at) VALUES
('张三', '资深Go语言开发者', NOW(), NOW()),
('李四', '数据库专家', NOW(), NOW());

INSERT INTO book_authors (book_id, author_id) VALUES
(1, 1),
(2, 2);

INSERT INTO book_copies (book_id, copy_number, status, created_at, updated_at) VALUES
(1, 1, 'available', NOW(), NOW()),
(1, 2, 'available', NOW(), NOW()),
(2, 1, 'available', NOW(), NOW());

-- 显示表结构
SHOW TABLES;