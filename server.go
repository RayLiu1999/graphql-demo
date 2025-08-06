// server.go - 基於 server_fix.go 的簡化版本
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Book 代表書籍模型
type Book struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Description   *string `json:"description,omitempty"`
	Price         float64 `json:"price"`
	Pages         *int    `json:"pages,omitempty"`
	PublishedYear *int    `json:"publishedYear,omitempty"`
	AuthorID      string  `json:"authorId"`
	InStock       bool    `json:"inStock"`
}

// Author 代表作者模型
type Author struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Bio   *string `json:"bio,omitempty"`
	Books []Book  `json:"books,omitempty"`
}

// Database 是我們的內存數據存儲
type Database struct {
	Books   map[string]Book
	Authors map[string]Author
}

// 初始化內存資料庫
func NewDatabase() *Database {
	// 創建作者
	authorBio1 := "著名科幻小說家"
	authorBio2 := "歷史小說作家"
	authorBio3 := "兒童文學作家"

	authors := map[string]Author{
		"1": {
			ID:   "1",
			Name: "張三",
			Bio:  &authorBio1,
		},
		"2": {
			ID:   "2",
			Name: "李四",
			Bio:  &authorBio2,
		},
		"3": {
			ID:   "3",
			Name: "王五",
			Bio:  &authorBio3,
		},
	}

	// 創建書籍
	bookDesc1 := "一部驚險刺激的科幻小說"
	bookDesc2 := "講述三國時期的歷史故事"
	bookDesc3 := "適合兒童閱讀的幻想故事"
	bookDesc4 := "描繪 100 年後的世界"

	pages1 := 320
	pages2 := 450
	pages3 := 120
	pages4 := 380

	year1 := 2020
	year2 := 2019
	year3 := 2021
	year4 := 2022

	books := map[string]Book{
		"1": {
			ID:            "1",
			Title:         "星際旅行",
			Description:   &bookDesc1,
			Price:         29.99,
			Pages:         &pages1,
			PublishedYear: &year1,
			AuthorID:      "1",
			InStock:       true,
		},
		"2": {
			ID:            "2",
			Title:         "三國風雲",
			Description:   &bookDesc2,
			Price:         24.99,
			Pages:         &pages2,
			PublishedYear: &year2,
			AuthorID:      "2",
			InStock:       true,
		},
		"3": {
			ID:            "3",
			Title:         "小精靈的冒險",
			Description:   &bookDesc3,
			Price:         15.99,
			Pages:         &pages3,
			PublishedYear: &year3,
			AuthorID:      "3",
			InStock:       false,
		},
		"4": {
			ID:            "4",
			Title:         "未來世界",
			Description:   &bookDesc4,
			Price:         32.99,
			Pages:         &pages4,
			PublishedYear: &year4,
			AuthorID:      "1",
			InStock:       true,
		},
	}

	return &Database{
		Books:   books,
		Authors: authors,
	}
}

// GraphQL 查詢處理器
func GraphQLHandler(db *Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 只接受 POST 請求
		if r.Method != http.MethodPost {
			http.Error(w, "僅接受 POST 請求", http.StatusMethodNotAllowed)
			return
		}

		// 解析請求
		var request struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "無法解析請求", http.StatusBadRequest)
			return
		}

		// 簡化的 GraphQL 解析和執行
		result := executeQuery(request.Query, request.Variables, db)

		// 返回結果
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

// 執行 GraphQL 查詢（簡化版）
func executeQuery(query string, variables map[string]interface{}, db *Database) map[string]interface{} {
	result := make(map[string]interface{})
	data := make(map[string]interface{})
	result["data"] = data

	// 非常簡化的查詢解析
	if strings.Contains(query, "books") {
		// 處理獲取所有書籍
		if strings.Contains(query, "books {") {
			bookList := make([]interface{}, 0)
			for _, book := range db.Books {
				bookData := bookToMap(book, db, query)
				bookList = append(bookList, bookData)
			}
			data["books"] = bookList
		}
	}

	if strings.Contains(query, "book(") {
		// 處理獲取單個書籍
		// 簡單提取 ID
		idStart := strings.Index(query, "book(id:") + 8
		idEnd := strings.Index(query[idStart:], ")") + idStart
		bookID := strings.Trim(query[idStart:idEnd], " \"")

		if book, ok := db.Books[bookID]; ok {
			data["book"] = bookToMap(book, db, query)
		}
	}

	if strings.Contains(query, "authors") {
		// 處理獲取所有作者
		if strings.Contains(query, "authors {") {
			authorList := make([]interface{}, 0)
			for _, author := range db.Authors {
				authorData := authorToMap(author, db, query)
				authorList = append(authorList, authorData)
			}
			data["authors"] = authorList
		}
	}

	if strings.Contains(query, "author(") {
		// 處理獲取單個作者
		idStart := strings.Index(query, "author(id:") + 10
		idEnd := strings.Index(query[idStart:], ")") + idStart
		authorID := strings.Trim(query[idStart:idEnd], " \"")

		if author, ok := db.Authors[authorID]; ok {
			data["author"] = authorToMap(author, db, query)
		}
	}

	// 處理變異（創建數據）
	if strings.Contains(query, "createBook") {
		if variables != nil && variables["input"] != nil {
			if inputMap, ok := variables["input"].(map[string]interface{}); ok {
				newBook := createBookFromInput(inputMap, db)
				data["createBook"] = bookToMap(newBook, db, query)
			}
		}
	}

	if strings.Contains(query, "createAuthor") {
		if variables != nil && variables["input"] != nil {
			if inputMap, ok := variables["input"].(map[string]interface{}); ok {
				newAuthor := createAuthorFromInput(inputMap, db)
				data["createAuthor"] = authorToMap(newAuthor, db, query)
			}
		}
	}

	return result
}

// 將書籍轉換為 map 以用於 JSON 響應
func bookToMap(book Book, db *Database, query string) map[string]interface{} {
	bookMap := map[string]interface{}{}

	// 根據查詢中包含的字段添加數據
	if strings.Contains(query, "id") {
		bookMap["id"] = book.ID
	}

	if strings.Contains(query, "title") {
		bookMap["title"] = book.Title
	}

	if strings.Contains(query, "price") {
		bookMap["price"] = book.Price
	}

	if strings.Contains(query, "inStock") {
		bookMap["inStock"] = book.InStock
	}

	if book.Description != nil && strings.Contains(query, "description") {
		bookMap["description"] = *book.Description
	}

	if book.Pages != nil && strings.Contains(query, "pages") {
		bookMap["pages"] = *book.Pages
	}

	if book.PublishedYear != nil && strings.Contains(query, "publishedYear") {
		bookMap["publishedYear"] = *book.PublishedYear
	}

	// 如果查詢中包含作者信息
	if strings.Contains(query, "author {") {
		if author, ok := db.Authors[book.AuthorID]; ok {
			authorStart := strings.Index(query, "author {") + 8
			authorEnd := findClosingBrace(query, authorStart)
			authorQuery := query[authorStart:authorEnd]

			authorMap := map[string]interface{}{}

			if strings.Contains(authorQuery, "id") {
				authorMap["id"] = author.ID
			}

			if strings.Contains(authorQuery, "name") {
				authorMap["name"] = author.Name
			}

			if author.Bio != nil && strings.Contains(authorQuery, "bio") {
				authorMap["bio"] = *author.Bio
			}

			bookMap["author"] = authorMap
		}
	}

	return bookMap
}

// 將作者轉換為 map 以用於 JSON 響應
func authorToMap(author Author, db *Database, query string) map[string]interface{} {
	authorMap := map[string]interface{}{}

	if strings.Contains(query, "id") {
		authorMap["id"] = author.ID
	}

	if strings.Contains(query, "name") {
		authorMap["name"] = author.Name
	}

	if author.Bio != nil && strings.Contains(query, "bio") {
		authorMap["bio"] = *author.Bio
	}

	// 如果查詢中包含書籍信息
	if strings.Contains(query, "books {") {
		booksStart := strings.Index(query, "books {") + 7
		booksEnd := findClosingBrace(query, booksStart)
		booksQuery := query[booksStart:booksEnd]

		var bookList []map[string]interface{}
		for _, book := range db.Books {
			if book.AuthorID == author.ID {
				bookMap := map[string]interface{}{}

				if strings.Contains(booksQuery, "id") {
					bookMap["id"] = book.ID
				}

				if strings.Contains(booksQuery, "title") {
					bookMap["title"] = book.Title
				}

				if strings.Contains(booksQuery, "price") {
					bookMap["price"] = book.Price
				}

				if strings.Contains(booksQuery, "inStock") {
					bookMap["inStock"] = book.InStock
				}

				if book.Description != nil && strings.Contains(booksQuery, "description") {
					bookMap["description"] = *book.Description
				}

				if book.Pages != nil && strings.Contains(booksQuery, "pages") {
					bookMap["pages"] = *book.Pages
				}

				if book.PublishedYear != nil && strings.Contains(booksQuery, "publishedYear") {
					bookMap["publishedYear"] = *book.PublishedYear
				}

				bookList = append(bookList, bookMap)
			}
		}

		authorMap["books"] = bookList
	}

	return authorMap
}

// 查找閉合大括號的位置
func findClosingBrace(s string, start int) int {
	count := 1
	for i := start; i < len(s); i++ {
		if s[i] == '{' {
			count++
		} else if s[i] == '}' {
			count--
			if count == 0 {
				return i
			}
		}
	}
	return len(s)
}

// 從輸入數據創建新書籍
func createBookFromInput(input map[string]interface{}, db *Database) Book {
	newID := strconv.Itoa(len(db.Books) + 1)

	var description *string
	if desc, ok := input["description"].(string); ok {
		description = &desc
	}

	var pages *int
	if p, ok := input["pages"].(float64); ok {
		pInt := int(p)
		pages = &pInt
	}

	var publishedYear *int
	if y, ok := input["publishedYear"].(float64); ok {
		yInt := int(y)
		publishedYear = &yInt
	}

	price := 0.0
	if p, ok := input["price"].(float64); ok {
		price = p
	}

	authorID := "1"
	if id, ok := input["authorID"].(string); ok {
		authorID = id
	}

	inStock := true
	if is, ok := input["inStock"].(bool); ok {
		inStock = is
	}

	title := ""
	if t, ok := input["title"].(string); ok {
		title = t
	}

	book := Book{
		ID:            newID,
		Title:         title,
		Description:   description,
		Price:         price,
		Pages:         pages,
		PublishedYear: publishedYear,
		AuthorID:      authorID,
		InStock:       inStock,
	}

	db.Books[newID] = book
	return book
}

// 從輸入數據創建新作者
func createAuthorFromInput(input map[string]interface{}, db *Database) Author {
	newID := strconv.Itoa(len(db.Authors) + 1)

	var bio *string
	if b, ok := input["bio"].(string); ok {
		bio = &b
	}

	name := ""
	if n, ok := input["name"].(string); ok {
		name = n
	}

	author := Author{
		ID:   newID,
		Name: name,
		Bio:  bio,
	}

	db.Authors[newID] = author
	return author
}

// 創建 GraphQL Playground 頁面
func createPlaygroundPage() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `
<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <title>GraphQL Playground</title>
  <meta name="viewport" content="user-scalable=no, initial-scale=1.0, minimum-scale=1.0, maximum-scale=1.0, width=device-width">
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/graphql-playground-react@1.7.22/build/static/css/index.css">
  <link rel="shortcut icon" href="https://cdn.jsdelivr.net/npm/graphql-playground-react@1.7.22/build/favicon.png">
  <script src="https://cdn.jsdelivr.net/npm/graphql-playground-react@1.7.22/build/static/js/middleware.js"></script>
</head>
<body>
  <div id="root">
    <style>
      body {
        background-color: rgb(23, 42, 58);
        font-family: Open Sans, sans-serif;
        height: 100vh;
        margin: 0;
        display: flex;
        align-items: center;
        justify-content: center;
      }
      
      #root {
        height: 100vh;
        width: 100%;
        display: flex;
        align-items: center;
        justify-content: center;
      }
      
      .loading {
        font-size: 32px;
        font-weight: 200;
        color: white;
        margin-right: 20px;
      }
      
      .title {
        font-weight: 400;
      }
      
      .container {
        display: flex;
        align-items: center;
        justify-content: center;
        flex-direction: column;
      }
      
      img {
        width: 78px;
        height: 78px;
      }
      
      .logo {
        transition: all 0.2s ease;
      }
    </style>
    <div class="container">
      <img src="https://cdn.jsdelivr.net/npm/graphql-playground-react@1.7.22/build/logo.png" class="logo" />
      <div class="loading">Loading ...</div>
    </div>
  </div>
  <script>
    window.addEventListener('load', function (event) {
      const root = document.getElementById('root');
      root.classList.add('playgroundIn');
      
      GraphQLPlayground.init(root, {
        endpoint: '/graphql',
      });
    });
  </script>
</body>
</html>
		`)
	})
}

// 主函數
func main() {
	// 初始化數據庫
	db := NewDatabase()

	// 設置路由
	http.HandleFunc("/graphql", GraphQLHandler(db))

	// 創建 playground 頁面
	createPlaygroundPage()

	// 啟動服務器
	port := "8080"
	fmt.Printf("GraphQL 服務器在 http://localhost:%s/graphql 啟動\n", port)
	fmt.Printf("訪問 http://localhost:%s/ 來使用 GraphQL Playground\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
