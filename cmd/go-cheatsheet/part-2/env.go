package main

import (
    "fmt"
    "log"
    "net/http"
    "os"

    "github.com/joho/godotenv"
)

func main() {
    godotenv.Load()

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "Server dengan port", port)
    })

    fmt.Println("Server jalan di :" + port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}
