package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Item struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	Title  string  `json:"title"`
	Price  float64 `json:"price"`
}

var items = []Item{
	{ID: "1", UserID: "user001", Title: "Poteti", Price: 1200},
	{ID: "2", UserID: "user002", Title: "aaa", Price: 1000},
	{ID: "3", UserID: "user003", Title: "suika", Price: 120},
}

func setupRouter() *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")
	{
		api.GET("/items", getItems)
		api.GET("/item/:id", getItemByID)
		api.POST("/items", createItem)
		api.PUT("/items/:id", updateItem)
		api.DELETE("/items/:id", deleteItem)
	}

	return r
}

func main() {
	r := setupRouter()
	r.Run(":9090")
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
