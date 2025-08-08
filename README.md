# GraphQL Demo - 書籍管理系統

這是一個使用 Go 和 gqlgen 建立的 GraphQL 示範專案，提供書籍和作者的管理功能。

## 功能特色

- 📚 書籍管理（查詢、創建）
- 👨‍💼 作者管理（查詢、創建）
- 🔍 支援精確欄位查詢（只返回請求的欄位）
- 🎮 內建 GraphQL Playground 介面
- 💾 內存數據庫（包含測試數據）

## 技術架構

- **語言**: Go
- **GraphQL 框架**: [gqlgen](https://github.com/99designs/gqlgen)
- **數據儲存**: 內存數據庫
- **Web 框架**: 原生 Go HTTP

## 快速開始

### 前置要求

- Go 1.19 或更高版本

### 安裝與執行

1. 複製專案
```bash
git clone <repository-url>
cd graphql-demo
```

2. 安裝依賴
```bash
go mod download
```

3. 執行服務器
```bash
go run server.go
```

4. 開啟瀏覽器並訪問 http://localhost:8080/

## 使用方式
－
### GraphQL Playground

訪問 http://localhost:8080/ 即可使用內建的 GraphQL Playground 來測試 API。

### 範例查詢

#### 查詢所有書籍（只要 ID）
```graphql
query {
  books {
    id
  }
}
```

#### 查詢所有書籍（完整資訊）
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

#### 查詢特定書籍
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

#### 查詢所有作者及其書籍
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

#### 創建新書籍
```graphql
mutation {
  createBook(input: {
    title: "新書籍"
    description: "這是一本新書"
    price: 25.99
    pages: 200
    publishedYear: 2023
    authorId: "1"
    inStock: true
  }) {
    id
    title
    price
  }
}
```

#### 創建新作者
```graphql
mutation {
  createAuthor(input: {
    name: "新作者"
    bio: "這是一位新作者"
  }) {
    id
    name
    bio
  }
}
```

## 專案結構

```
graphql-demo/
├── README.md              # 專案說明文件
├── go.mod                 # Go 模組定義
├── go.sum                 # Go 依賴鎖定
├── gqlgen.yml            # gqlgen 配置檔案
├── server.go             # 主服務器檔案
├── database/
│   └── database.go       # 數據庫邏輯
└── graph/
    ├── generated.go      # gqlgen 生成的檢查檔案
    ├── resolver.go       # Resolver 定義
    ├── schema.graphqls   # GraphQL schema 定義
    ├── schema.resolvers.go # Resolver 實作
    └── model/
        └── models_gen.go # gqlgen 生成的模型
```

## 內建測試數據

系統啟動時會自動載入以下測試數據：

### 作者
- 張三（科幻小說家）
- 李四（歷史小說作家）
- 王五（兒童文學作家）

### 書籍
- 星際旅行（張三著）
- 三國風雲（李四著）
- 小精靈的冒險（王五著）
- 未來世界（張三著）

## 特色功能

### 精確欄位查詢

GraphQL 的核心優勢之一是能夠只請求需要的欄位。例如：

- 只要書籍 ID：`query { books { id } }`
- 只要書籍標題和價格：`query { books { title price } }`
- 包含作者資訊：`query { books { title author { name } } }`

### 型別安全

使用 gqlgen 自動生成強型別的 Go 程式碼，確保編譯時期的型別安全。

### 內建驗證

gqlgen 自動處理 GraphQL 查詢驗證，確保查詢語法正確且符合 schema 定義。

## 開發說明

### 修改 Schema

1. 編輯 `graph/schema.graphqls`
2. 執行 `gqlgen generate` 重新生成程式碼
3. 實作新的 resolver 方法

### 添加新功能

1. 在 schema 中定義新的 type、query 或 mutation
2. 重新生成程式碼
3. 在 `graph/schema.resolvers.go` 中實作邏輯
4. 更新數據庫層（如需要）

## 授權

MIT License
