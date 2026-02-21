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

	countCafes := len(cafeList["tula"])

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, countCafes)},
	}

	for _, v := range requests {
		t.Run(fmt.Sprintf("count=%d", v.count), func(t *testing.T) {
			req := httptest.NewRequest("GET", "/?count="+strconv.Itoa(v.count)+"&city=tula", nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)

			if response.Code != http.StatusOK {
				t.Errorf("got the status %v", response.Code)
			}

			body := response.Body.String()
			var cafes []string
			if body == "" {
				cafes = []string{}
			} else {
				cafes = strings.Split(body, ",")
			}

			got := len(cafes)
			if got != v.want {
				t.Errorf("for count=%d expected %d cafes, but got %d", v.count, v.want, got)
			}
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
		status    int
	}{
		{"фасоль", 0, http.StatusOK},
		{"кофе", 2, http.StatusOK},
		{"вилка", 1, http.StatusOK},
	}

	for _, v := range requests {
		t.Run(v.search, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/cafe?city=moscow&search="+v.search, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)

			require.Equal(t, v.status, response.Code)

			body := response.Body.String()
			var cafes []string
			if len(body) != 0 {
				body = strings.TrimSpace(body)
				cafes = strings.Split(body, ",")
			}

			require.Equal(t, v.wantCount, len(cafes))

			if v.wantCount > 0 {
				searchLower := strings.ToLower(v.search)
				for _, c := range cafes {
					cafeLower := strings.ToLower(c)
					require.True(t, strings.Contains(cafeLower, searchLower),
						"cafe '%s' doesn't have '%s'", c, v.search)
				}
			}
		})

	}
}
