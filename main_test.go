package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

// Renamed from TestMain to TestHomePage
func TestHomePage(t *testing.T) {
    // Changed "/home" to "/" to match your main.go route
    req, err := http.NewRequest("GET", "/", nil)
    if err != nil {
        t.Fatal(err)
    }

    rr := httptest.NewRecorder()
    handler := http.HandlerFunc(homePage)

    handler.ServeHTTP(rr, req)

    // Check the status code
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the Content-Type
    expected := "text/html; charset=utf-8"
    if contentType := rr.Header().Get("Content-Type"); contentType != expected {
        t.Errorf("handler returned unexpected content type: got %v want %v",
            contentType, expected)
    }
}
