package main

import (
    "fmt"
    "net/http"

    "github.com/filipusarif/go-cheatsheet/internal/handler"
)

func main() {
    http.HandleFunc("/", handler.HelloHandler)
    fmt.Println("Server jalan di :8080")
    http.ListenAndServe(":8080", nil)
}
