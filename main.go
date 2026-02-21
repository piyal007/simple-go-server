package main

import (
    "fmt"
    "log"
    "net/http"
    "os"

    "github.com/joho/godotenv"
)

func main() {
    // Load .env file (only works locally, ignored on Render)
    err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found")
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, World!")
    })

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    fmt.Println("Server starting on port", port)
    http.ListenAndServe(":"+port, nil)
}
