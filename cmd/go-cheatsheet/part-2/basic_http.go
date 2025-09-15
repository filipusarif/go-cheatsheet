package main

import (
    "fmt"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Halo Dunia! Ini API Go!")
}

func main() {
    http.HandleFunc("/", helloHandler)
    fmt.Println("Server jalan di :8080")
    http.ListenAndServe(":8080", nil)
}
