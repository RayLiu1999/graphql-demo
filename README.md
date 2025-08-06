# GraphQL 圖書館系統範例

這是一個使用 Go 語言實作的簡單 GraphQL API 範例，模擬圖書館管理系統。

## 功能特色

- 📚 書籍管理 (查詢、創建)
- 👨‍💼 作者管理 (查詢、創建)
- 🔍 精確的欄位查詢 (只返回請求的欄位)
- 🎯 關聯查詢 (書籍的作者、作者的書籍)
- 🎮 內建 GraphQL Playground

## 專案結構

```
.
├── server.go          # 主要的 GraphQL 伺服器實作
├── go.mod             # Go 模組定義
└── README.md          # 專案說明文件
```

## 資料模型

### 書籍 (Book)
- `id`: 書籍唯一識別碼
- `title`: 書名
- `description`: 書籍描述 (可選)
- `price`: 價格
- `pages`: 頁數 (可選)
- `publishedYear`: 出版年份 (可選)
- `authorId`: 作者 ID
- `inStock`: 是否有庫存
- `author`: 關聯的作者資訊

### 作者 (Author)
- `id`: 作者唯一識別碼
- `name`: 作者姓名
- `bio`: 作者簡介 (可選)
- `books`: 該作者的所有書籍

## 安裝與執行

### 前置條件
- Go 1.18 或更高版本

### 執行步驟

1. 克隆或下載專案：
```bash
git clone <your-repo-url>
cd graphql-demo
```

2. 執行伺服器：
```bash
go run server.go
```

3. 開啟瀏覽器並訪問：
   - GraphQL Playground: http://localhost:8080/
   - GraphQL API 端點: http://localhost:8080/graphql

## GraphQL 查詢範例

### 查詢所有書籍 (只返回 ID)
```graphql
query {
  books {
    id
  }
}
```

### 查詢所有書籍的完整資訊
```graphql
query {
  books {
    id
    title
    description
    price
    pages
    publishedYear
    inStock
    author {
      id
      name
      bio
    }
  }
}
```

### 查詢特定書籍
```graphql
query {
  book(id: "1") {
    id
    title
    price
    author {
      name
    }
  }
}
```

### 查詢所有作者及其書籍
```graphql
query {
  authors {
    id
    name
    bio
    books {
      id
      title
      price
    }
  }
}
```

### 創建新書籍
```graphql
mutation {
  createBook(input: {
    title: "新書名"
    description: "書籍描述"
    price: 25.99
    pages: 300
    publishedYear: 2023
    authorID: "1"
    inStock: true
  }) {
    id
    title
    price
  }
}
```

### 創建新作者
```graphql
mutation {
  createAuthor(input: {
    name: "新作者"
    bio: "作者簡介"
  }) {
    id
    name
    bio
  }
}
```

## 預設資料

伺服器啟動時會自動載入以下範例資料：

### 作者
- 張三 (科幻小說家)
- 李四 (歷史小說作家)
- 王五 (兒童文學作家)

### 書籍
- 星際旅行 (張三著)
- 三國風雲 (李四著)
- 小精靈的冒險 (王五著)
- 未來世界 (張三著)

## 核心特色

### 精確欄位查詢
此實作解決了原專案中「查詢 `{ books { id } }` 卻返回全部內容」的問題。現在只會返回查詢中明確指定的欄位。

例如：
- `{ books { id } }` 只返回書籍的 ID
- `{ books { id, title } }` 只返回 ID 和標題
- `{ books { id, title, author { name } } }` 返回書籍的 ID、標題，以及作者的姓名

### 關聯查詢
支援深度關聯查詢：
- 從書籍查詢其作者資訊
- 從作者查詢其所有書籍
- 可以靈活組合查詢欄位

## 技術實作細節

- 使用純 Go 標準庫實作，無外部依賴
- 簡化的 GraphQL 查詢解析器
- 內存資料庫儲存
- RESTful API 設計原則
- 內建 GraphQL Playground 介面

## 常見問題

**Q: 為什麼選擇簡化實作而不使用完整的 GraphQL 函式庫？**
A: 這個範例專案專注於展示 GraphQL 的核心概念和精確欄位查詢的實作方式，簡化的實作更容易理解和學習。

**Q: 資料是如何儲存的？**
A: 目前使用內存儲存，伺服器重啟後資料會重置為預設值。生產環境中應該連接到持久化資料庫。

**Q: 是否支援複雜的查詢？**
A: 目前支援基本的查詢、變異和關聯查詢。更複雜的功能如分頁、排序、過濾等可以根據需求擴展。

## 授權

MIT License
