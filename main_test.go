package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		// пока сравнивать не будем, а просто выведем ответы
		// удалите потом этот вывод
		fmt.Println(response.Body.String())
	}
}

func TestCafeWhenBadRequest(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	type testCase struct {
		url      string
		wantCode int
		wantBody string
	}

	tests := []testCase{
		{
			url:      "/cafe",
			wantCode: http.StatusBadRequest,
			wantBody: "unknown city",
		},
		{
			url:      "/cafe?city=omsk",
			wantCode: http.StatusBadRequest,
			wantBody: "unknown city",
		},
		{
			url:      "/cafe?city=tula&count=na",
			wantCode: http.StatusBadRequest,
			wantBody: "incorrect count",
		},
	}

	for _, v := range tests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.url, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, v.wantCode, response.Code)
		assert.Equal(t, v.wantBody, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"
	total := len(cafeList[city])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(total, 100)},
	}

	for _, v := range requests {
		url := "/cafe?city=" + city + "&count=" + strconv.Itoa(v.count)

		resp := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, url, nil)

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		body := strings.TrimSpace(resp.Body.String())

		var got int
		if body == "" {
			got = 0
		} else {
			got = len(strings.Split(body, ","))
		}

		assert.Equal(t, v.want, got)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, v := range requests {
		url := "/cafe?city=moscow&search=" + v.search

		resp := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, url, nil)

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		body := strings.TrimSpace(resp.Body.String())

		var cafes []string
		if body == "" {
			cafes = []string{}
		} else {
			cafes = strings.Split(body, ",")
		}

		assert.Equal(t, v.wantCount, len(cafes))

		for _, cafe := range cafes {
			assert.True(t,
				strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)),
			)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
