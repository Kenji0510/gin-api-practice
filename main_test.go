package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func resetItems() {
	items = []Item{
		{ID: "1", UserID: "user001", Title: "Poteti", Price: 1200},
		{ID: "2", UserID: "user002", Title: "aaa", Price: 1000},
		{ID: "3", UserID: "user003", Title: "suika", Price: 120},
	}
}

func TestGetItems(t *testing.T) {
	resetItems()
	router := setupRouter()

	w := httptest.NewRecorder()

	req, _ := http.NewRequest("GET", "/api/items", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	assert.Contains(t, w.Body.String(), "Poteti")
}

func TestDeleteItem(t *testing.T) {
	resetItems()
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/items/1", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 2, len(items))
}
