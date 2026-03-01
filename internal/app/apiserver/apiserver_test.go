package apiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
)

func TestAPIServer_Orders(t *testing.T) {
	s := NewServer("")
	rec := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/orders", nil)
	s.handleOrders().ServeHTTP(rec, req)
	assert.Equal(t, "Orders endpoint", rec.Body.String())
}
