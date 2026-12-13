package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

// count=0 — не возвращается ни одного кафе;
// count=1 — возвращается одно кафе;
// count=2 — возвращается два кафе;
// count=100 — возвращается минимум из общего количества кафе и 100.
func TestCafeCount(t *testing.T) {
	var city string = "tula"
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{
			count: 0,
			want:  0,
		},
		{
			count: 1,
			want:  1,
		},
		{
			count: 2,
			want:  2,
		},
		{
			count: 100,
			want:  min(len(cafeList[city]), 100),
		},
	}
	for _, v := range requests {
		handler := http.HandlerFunc(mainHandle)

		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&count=%d", city, v.count), nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		currentCount := 0
		responseString := strings.TrimSpace(response.Body.String())
		if responseString != "" {
			responseParts := strings.Split(responseString, ",")
			currentCount = len(responseParts)
		}
		assert.Equal(t, v.want, currentCount)
	}

}
func TestCafeSearch(t *testing.T) {
	var city string = "moscow"
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{
			search:    "фасоль",
			wantCount: 0,
		},
		{
			search:    "кофе",
			wantCount: 2,
		},
		{
			search:    "вилка",
			wantCount: 1,
		},
	}

	for _, v := range requests {
		handler := http.HandlerFunc(mainHandle)
		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search), nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		currentCount := 0
		responseString := strings.TrimSpace(response.Body.String())
		if responseString != "" {
			responseParts := strings.Split(responseString, ",")
			wantLower := strings.ToLower(v.search)

			for _, k := range responseParts {
				valueLower := strings.ToLower(k)
				isOk := strings.Contains(valueLower, wantLower)
				assert.True(t, isOk)
			}
			currentCount = len(responseParts)
		}
		assert.Equal(t, v.wantCount, currentCount)

	}

}
