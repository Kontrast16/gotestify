package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//TestMainHandlerSuccess - Проверка на успешный запрос и тело ответа не пустое
func TestMainHandlerSuccess(t *testing.T) {

	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=2", nil)
	rr := httptest.NewRecorder()

    handler := http.HandlerFunc(mainHandle) 
    handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.NotEmpty(t, rr.Body.String())

    
}

//TestMainHandlerCityNotSupported - Проверка на случай, если город который передается не поддерживается
func TestMainHandlerCityNotSupported(t *testing.T) {

	req := httptest.NewRequest("GET", "/cafe?city=bali&count=2", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(mainHandle) 
    handler.ServeHTTP(rr, req)
    
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, "wrong city value", rr.Body.String())

}

//TestMainHandlerWhenCountMoreThanTotal - Если в "count" указано больше, чем есть всего кафе
func TestMainHandlerWhenCountMoreThanTotal(t *testing.T) {

	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=10", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(mainHandle) 
    handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	res := strings.Split(rr.Body.String(), ",")
	assert.Len(t, res, 4)
}

//TestMainHandleWhenCountEqualNull - Что если "count" пустой
func TestMainHandleWhenCountEqualNull(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(mainHandle) 
    handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, "count missing", rr.Body.String())

}
