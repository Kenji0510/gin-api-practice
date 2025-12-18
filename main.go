package main

import (
	"context"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/gin-gonic/gin"
	"github.com/guregu/dynamo/v2"
	"github.com/joho/godotenv"
)

// type Item struct {
// 	ID     string  `json:"id"`
// 	UserID string  `json:"user_id"`
// 	Title  string  `json:"title"`
// 	Price  float64 `json:"price"`
// }

type Item struct {
	ID     string  `dynamo:"id,range" json:"id"`
	UserID string  `dynamo:"user_id,hash" json:"user_id"`
	Title  string  `dynamo:"title" json:"title"`
	Price  float64 `dynamo:"price" json:"price"`
}

var items = []Item{
	{ID: "1", UserID: "user001", Title: "Poteti", Price: 1200},
	{ID: "2", UserID: "user002", Title: "aaa", Price: 1000},
	{ID: "3", UserID: "user003", Title: "suika", Price: 120},
}

var db *dynamo.DB

func setupRouter() *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")
	{
		api.GET("/test-connect-db", testConnection)
		api.GET("/items", getItems)
		api.GET("/item/:id", getItemByID)
		api.POST("/items", createItem)
		api.PUT("/items/:id", updateItem)
		api.DELETE("/items/:id", deleteItem)
	}

	return r
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
		return
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	db = dynamo.New(cfg)

	r := setupRouter()
	r.Run(":9090")
}

func testConnection(c *gin.Context) {
	table := db.Table("test-20251218")

	testUser := Item{
		UserID: "user004",
		ID:     "4",
		Title:  "aws",
		Price:  9000,
	}

	if err := table.Put(testUser).Run(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "The opetation is successed!",
		"data":   testUser,
	})
}

func getItems(c *gin.Context) {
	c.JSON(http.StatusOK, items)
}

func getItemByID(c *gin.Context) {
	id := c.Param("id")
	for _, item := range items {
		if item.ID == id {
			c.JSON(http.StatusOK, item)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "item not found"})
}

func createItem(c *gin.Context) {
	var newItem Item
	if err := c.ShouldBindJSON(&newItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items = append(items, newItem)
	c.JSON(http.StatusCreated, newItem)
}

func updateItem(c *gin.Context) {
	id := c.Param("id")
	var updateData Item
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, item := range items {
		if item.ID == id {
			updateData.ID = id
			items[i] = updateData
			c.JSON(http.StatusOK, updateData)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "item not found"})
}

func deleteItem(c *gin.Context) {
	id := c.Param("id")
	for i, item := range items {
		if item.ID == id {
			items = append(items[:i], items[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "item deleted"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "item not found"})
}
