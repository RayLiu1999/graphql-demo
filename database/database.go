package database

import (
	"fmt"
	"graphql-demo/graph/model"
	"strconv"
	"sync"
)

// Database 是我們的內存數據存儲
type Database struct {
	Books   map[string]*model.Book
	Authors map[string]*model.Author
	mu      sync.RWMutex
}

// NewDatabase 初始化內存資料庫
func NewDatabase() *Database {
	db := &Database{
		Books:   make(map[string]*model.Book),
		Authors: make(map[string]*model.Author),
	}

	// 初始化測試數據
	db.initTestData()
	return db
}

// initTestData 初始化測試數據
func (db *Database) initTestData() {
	// 創建作者
	authorBio1 := "著名科幻小說家"
	authorBio2 := "歷史小說作家"
	authorBio3 := "兒童文學作家"

	author1 := &model.Author{
		ID:   "1",
		Name: "張三",
		Bio:  &authorBio1,
	}

	author2 := &model.Author{
		ID:   "2",
		Name: "李四",
		Bio:  &authorBio2,
	}

	author3 := &model.Author{
		ID:   "3",
		Name: "王五",
		Bio:  &authorBio3,
	}

	db.Authors["1"] = author1
	db.Authors["2"] = author2
	db.Authors["3"] = author3

	// 創建書籍
	bookDesc1 := "一部驚險刺激的科幻小說"
	bookDesc2 := "講述三國時期的歷史故事"
	bookDesc3 := "適合兒童閱讀的幻想故事"
	bookDesc4 := "描繪 100 年後的世界"

	pages1 := int32(320)
	pages2 := int32(450)
	pages3 := int32(120)
	pages4 := int32(380)

	year1 := int32(2020)
	year2 := int32(2019)
	year3 := int32(2021)
	year4 := int32(2022)

	book1 := &model.Book{
		ID:            "1",
		Title:         "星際旅行",
		Description:   &bookDesc1,
		Price:         29.99,
		Pages:         &pages1,
		PublishedYear: &year1,
		AuthorID:      "1",
		Author:        author1,
		InStock:       true,
	}

	book2 := &model.Book{
		ID:            "2",
		Title:         "三國風雲",
		Description:   &bookDesc2,
		Price:         24.99,
		Pages:         &pages2,
		PublishedYear: &year2,
		AuthorID:      "2",
		Author:        author2,
		InStock:       true,
	}

	book3 := &model.Book{
		ID:            "3",
		Title:         "小精靈的冒險",
		Description:   &bookDesc3,
		Price:         15.99,
		Pages:         &pages3,
		PublishedYear: &year3,
		AuthorID:      "3",
		Author:        author3,
		InStock:       false,
	}

	book4 := &model.Book{
		ID:            "4",
		Title:         "未來世界",
		Description:   &bookDesc4,
		Price:         32.99,
		Pages:         &pages4,
		PublishedYear: &year4,
		AuthorID:      "1",
		Author:        author1,
		InStock:       true,
	}

	db.Books["1"] = book1
	db.Books["2"] = book2
	db.Books["3"] = book3
	db.Books["4"] = book4

	// 設置作者的書籍
	author1.Books = []*model.Book{book1, book4}
	author2.Books = []*model.Book{book2}
	author3.Books = []*model.Book{book3}
}

// GetAllBooks 獲取所有書籍
func (db *Database) GetAllBooks() []*model.Book {
	db.mu.RLock()
	defer db.mu.RUnlock()

	books := make([]*model.Book, 0, len(db.Books))
	for _, book := range db.Books {
		books = append(books, book)
	}
	return books
}

// GetBookByID 根據 ID 獲取書籍
func (db *Database) GetBookByID(id string) (*model.Book, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	book, ok := db.Books[id]
	if !ok {
		return nil, fmt.Errorf("找不到 ID 為 %s 的書籍", id)
	}
	return book, nil
}

// GetAllAuthors 獲取所有作者
func (db *Database) GetAllAuthors() []*model.Author {
	db.mu.RLock()
	defer db.mu.RUnlock()

	authors := make([]*model.Author, 0, len(db.Authors))
	for _, author := range db.Authors {
		authors = append(authors, author)
	}
	return authors
}

// GetAuthorByID 根據 ID 獲取作者
func (db *Database) GetAuthorByID(id string) (*model.Author, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	author, ok := db.Authors[id]
	if !ok {
		return nil, fmt.Errorf("找不到 ID 為 %s 的作者", id)
	}
	return author, nil
}

// CreateBook 創建新書籍
func (db *Database) CreateBook(input model.NewBook) (*model.Book, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	// 檢查作者是否存在
	author, ok := db.Authors[input.AuthorID]
	if !ok {
		return nil, fmt.Errorf("找不到 ID 為 %s 的作者", input.AuthorID)
	}

	// 生成新 ID
	newID := strconv.Itoa(len(db.Books) + 1)

	book := &model.Book{
		ID:            newID,
		Title:         input.Title,
		Description:   input.Description,
		Price:         input.Price,
		Pages:         input.Pages,
		PublishedYear: input.PublishedYear,
		AuthorID:      input.AuthorID,
		Author:        author,
		InStock:       input.InStock,
	}

	db.Books[newID] = book

	// 更新作者的書籍列表
	author.Books = append(author.Books, book)

	return book, nil
}

// CreateAuthor 創建新作者
func (db *Database) CreateAuthor(input model.NewAuthor) (*model.Author, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	// 生成新 ID
	newID := strconv.Itoa(len(db.Authors) + 1)

	author := &model.Author{
		ID:    newID,
		Name:  input.Name,
		Bio:   input.Bio,
		Books: []*model.Book{},
	}

	db.Authors[newID] = author
	return author, nil
}
