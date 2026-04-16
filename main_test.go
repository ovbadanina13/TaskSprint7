package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	totalCafes := len(cafeList["moscow"])

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, totalCafes)},
	}
	for _, r := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", r.count)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		// статус ответа
		assert.Equal(t, http.StatusOK, response.Code)

		// разбираем ответ
		body := strings.TrimSpace(response.Body.String())
		var resultCount int
		if body != "" {
			resultCount = len(strings.Split(body, ","))
		} else {
			resultCount = 0
		}

		// сравниваем фактическое и ожидаемое количество
		assert.Equal(t, r.want, resultCount, "count=%d : expected %d cafes, got %d", r.count, r.want, resultCount)

	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, r := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", r.search)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		// статус ответа
		assert.Equal(t, http.StatusOK, response.Code)
		// разбиваем строку на слайс кафе
		body := strings.TrimSpace(response.Body.String())
		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}
		// проверяем количество найденных кафе
		assert.Equal(t, r.wantCount, len(cafes), "search=%s: expected %d cafes, got %d", r.search, r.wantCount, len(cafes))
		// проверяем, что каждое кафе содержит строку поиска ( не учитываем регистр)
		searchLower := strings.ToLower(r.search)
		for _, cafe := range cafes {
			cafeLower := strings.ToLower(cafe)
			assert.True(t, strings.Contains(cafeLower, searchLower), "cafe '%s' does not containt search '%s'", cafe, r.search)

		}
	}
}
