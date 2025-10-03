package main

import (
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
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

	city := "moscow"
	totalCafes := len(cafeList[city])

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(totalCafes, 100)},
	}

	for _, v := range requests {
		reqUrl := "/cafe?city=" + city + "&count=" + strconv.Itoa(v.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqUrl, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)

		respBody := strings.TrimSpace(response.Body.String())

		var actual int

		if respBody == "" {
			actual = 0
		} else {
			cafes := strings.Split(respBody, ",")
			actual = len(cafes)
		}

		assert.Equal(t, v.want, actual)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, re := range requests {
		reqUrl := "/cafe?city=" + city + "&search=" + url.QueryEscape(re.search)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqUrl, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)

		respBody := strings.TrimSpace(response.Body.String())

		var cafes []string

		if respBody == "" {
			cafes = []string{}
		} else {
			cafes = strings.Split(respBody, ",")
		}

		assert.Equal(t, re.wantCount, len(cafes))

		for _, v := range cafes {
			cafeLower := strings.ToLower(strings.TrimSpace(v))
			searchLower := strings.ToLower(strings.TrimSpace(re.search))

			if !strings.Contains(cafeLower, searchLower) {
				t.Errorf("cafe %q doesn't contain %q", v, re.search)
			}
		}
	}
}
