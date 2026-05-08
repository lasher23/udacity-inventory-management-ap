package main

import (
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "inventory_management/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// TODO: Create a struct for Item here
type Item struct {
	ID    string  `gorm:"primaryKey"`
	Name  string  `gorm:"not null"`
	Stock int     `gorm:"not null"`
	Price float64 `gorm:"not null"`
}

type ApiError struct {
	Message string `json:"message"`
}

type TokenBucket struct {
	Capacity       int
	Tokens         int
	RefillRate     time.Duration
	LastRefillTime time.Time
	mu             sync.Mutex
}

func NewTokenBucket(capacity int, refillRate time.Duration) *TokenBucket {
	return &TokenBucket{
		Capacity:       capacity,
		Tokens:         capacity,
		RefillRate:     refillRate,
		LastRefillTime: time.Now(),
		mu:             sync.Mutex{},
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.LastRefillTime)
	addTokens := int(elapsed / tb.RefillRate)

	tb.Tokens += addTokens
	if tb.Tokens > tb.Capacity {
		tb.Tokens = tb.Capacity
	}

	if addTokens > 0 {
		tb.LastRefillTime = now
	}

	if tb.Tokens > 0 {
		tb.Tokens--
		return true
	}

	return false
}

var DB *gorm.DB

// initDatabase initializes the database connection
func initDatabase() {
	var err error
	// TODO: Add your PostgreSQL connection string here (dsn) to connect to your database
	dsn := "host=localhost user=postgres password=postgres dbname=inventory port=5432 sslmode=disable TimeZone=Europe/Zurich"

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database!", err)
	}

	DB.AutoMigrate(&Item{})
	seedDatabase()
}

// seedDatabase will seed the database with 20 default items
func seedDatabase() {
	var count int64
	DB.Model(&Item{}).Count(&count)
	if count == 0 {
		items := []Item{
			{ID: uuid.New().String(), Name: "Laptop", Stock: 10, Price: 999.99},
			{ID: uuid.New().String(), Name: "Smartphone", Stock: 20, Price: 699.99},
			{ID: uuid.New().String(), Name: "Headphones", Stock: 15, Price: 199.99},
			{ID: uuid.New().String(), Name: "Keyboard", Stock: 25, Price: 89.99},
			{ID: uuid.New().String(), Name: "Mouse", Stock: 30, Price: 49.99},
			{ID: uuid.New().String(), Name: "Monitor", Stock: 12, Price: 299.99},
			{ID: uuid.New().String(), Name: "Webcam", Stock: 18, Price: 79.99},
			{ID: uuid.New().String(), Name: "Printer", Stock: 7, Price: 149.99},
			{ID: uuid.New().String(), Name: "Tablet", Stock: 5, Price: 399.99},
			{ID: uuid.New().String(), Name: "Smartwatch", Stock: 14, Price: 249.99},
			{ID: uuid.New().String(), Name: "External Hard Drive", Stock: 8, Price: 119.99},
			{ID: uuid.New().String(), Name: "USB Flash Drive", Stock: 50, Price: 19.99},
			{ID: uuid.New().String(), Name: "Router", Stock: 6, Price: 89.99},
			{ID: uuid.New().String(), Name: "Projector", Stock: 3, Price: 499.99},
			{ID: uuid.New().String(), Name: "Bluetooth Speaker", Stock: 22, Price: 129.99},
			{ID: uuid.New().String(), Name: "Gaming Console", Stock: 11, Price: 499.99},
			{ID: uuid.New().String(), Name: "Camera", Stock: 4, Price: 599.99},
			{ID: uuid.New().String(), Name: "Fitness Tracker", Stock: 16, Price: 99.99},
			{ID: uuid.New().String(), Name: "Drone", Stock: 2, Price: 899.99},
			{ID: uuid.New().String(), Name: "VR Headset", Stock: 9, Price: 399.99},
		}

		DB.Create(&items)
		log.Println("Database seeded with 20 sample items.")
	} else {
		log.Println("Database already contains data, skipping seeding.")
	}
}

// @title Inventory Management API
// @version 1.0
// @description This is a simple inventory management API built with Go, Gin, and GORM.
// @host localhost:8080
// @BasePath /api/v1

func main() {
	initDatabase()
	log.Println("Server successfully connected to the database and seeded data.")
	tb := NewTokenBucket(5, time.Second) // Allow 1 request per second with a burst of 5
	router := gin.Default()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	group := router.Group("/api/v1")
	group.Use(func(ctx *gin.Context) {
		if !tb.Allow() {
			ctx.AbortWithStatus(429)
			return
		}
		ctx.Next()
	})
	{
		group.GET("/items", getItems)
		group.GET("/items/:id", getItemByID)
		group.POST("/items", createItem)
		group.PUT("/items/:id", updateItem)
		group.DELETE("/items/:id", deleteItem)
	}

	router.Run(":8080")
}

// @Summary Get all items
// @Description Retrieve a list of all items in the inventory
// @Param name query string false "Filter by item name (partial match)"
// @Param minStock query int false "Filter by minimum stock"
// @Param maxPrice query number false "Filter by maximum price"
// @Param sortBy query string false "Sort by field (name, stock, price)"
// @Param sortOrder query string false "Sort order (asc, desc)"
// @Param offset query int false "Pagination offset"
// @Param limit query int false "Pagination limit"
// @Tags items
// @Accept json
// @Produce json
// @Success 200 {array} Item
// @Failure 400 {object} ApiError
// @Router /items [get]
func getItems(c *gin.Context) {
	var items []Item
	query := DB
	if name := c.Query("name"); name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}
	if minStock := c.Query("minStock"); minStock != "" {
		minStockInt, err := strconv.Atoi(minStock)
		if err != nil {
			c.JSON(400, ApiError{Message: "minStock must be an integer"})
			return
		}
		query = query.Where("stock >= ?", minStockInt)
	}
	if maxPrice := c.Query("maxPrice"); maxPrice != "" {
		maxPriceFloat, err := strconv.ParseFloat(maxPrice, 64)
		if err != nil {
			c.JSON(400, ApiError{Message: "maxPrice must be a number"})
			return
		}
		query = query.Where("price <= ?", maxPriceFloat)
	}
	if offset := c.Query("offset"); offset != "" {
		offsetInt, err := strconv.Atoi(offset)
		if err != nil {
			c.JSON(400, ApiError{Message: "Offset must be an integer"})
			return
		}
		query = query.Offset(offsetInt)
	}
	if limit := c.Query("limit"); limit != "" {
		limitInt, err := strconv.Atoi(limit)
		if err != nil {
			c.JSON(400, ApiError{Message: "Limit must be an integer"})
			return
		}
		query = query.Limit(limitInt)
	}
	if sortBy := c.Query("sortBy"); sortBy != "" {
		direction := c.DefaultQuery("sortOrder", "asc")
		if direction != "asc" && direction != "desc" {
			c.JSON(400, ApiError{Message: "Invalid sort order, must be 'asc' or 'desc'"})
			return
		}
		if sortBy == "name" || sortBy == "stock" || sortBy == "price" {
			query = query.Order(sortBy + " " + direction)
		} else {
			c.JSON(400, ApiError{Message: "Invalid sort field, must be 'name', 'stock', or 'price'"})
			return
		}
	}

	query.Find(&items)
	c.JSON(200, items)
}

// @Summary Get item by ID
// @Description Retrieve a single item by its ID
// @Tags items
// @Accept json
// @Produce json
// @Param id path string true "Item ID"
// @Success 200 {object} Item
// @Failure 404 {object} ApiError
// @Router /items/{id} [get]
func getItemByID(c *gin.Context) {
	id := c.Param("id")
	var item Item
	result := DB.First(&item, "id = ?", id)
	if result.Error != nil {
		c.JSON(404, ApiError{Message: "Item not found"})
		return
	}
	c.JSON(200, item)
}

// @Summary Create a new item
// @Description Add a new item to the inventory
// @Tags items
// @Accept json
// @Produce json
// @Param item body Item true "Item to create"
// @Success 201 {object} Item
// @Failure 400 {object} ApiError
// @Router /items [post]
func createItem(c *gin.Context) {
	var item Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(400, ApiError{Message: err.Error()})
		return
	}
	item.ID = uuid.New().String()
	DB.Create(&item)
	c.JSON(201, item)
}

// @Summary Update an existing item
// @Description Update the details of an existing item in the inventory
// @Tags items
// @Accept json
// @Produce json
// @Param id path string true "Item ID"
// @Param item body Item true "Item to update"
// @Success 200 {object} Item
// @Failure 400 {object} ApiError
// @Failure 404 {object} ApiError
// @Router /items/{id} [put]
func updateItem(c *gin.Context) {
	id := c.Param("id")
	var item Item
	result := DB.First(&item, "id = ?", id)
	if result.Error != nil {
		c.JSON(404, ApiError{Message: "Item not found"})
		return
	}
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(400, ApiError{Message: err.Error()})
		return
	}
	DB.Save(&item)
	c.JSON(200, item)
}

// @Summary Delete an item
// @Description Remove an item from the inventory
// @Tags items
// @Accept json
// @Produce json
// @Param id path string true "Item ID"
// @Success 204 {object} nil
// @Failure 404 {object} ApiError
// @Router /items/{id} [delete]
func deleteItem(c *gin.Context) {
	id := c.Param("id")
	var item Item
	result := DB.First(&item, "id = ?", id)
	if result.Error != nil {
		c.JSON(404, ApiError{Message: "Item not found"})
		return
	}
	DB.Delete(&item)
	c.JSON(204, nil)
}
