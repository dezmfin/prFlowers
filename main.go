package main

import (
    "fmt"
    "log"
    "net/http"
    "os/exec"

    "prFlowers/database"
    "prFlowers/models"
    "prFlowers/handlers"
)

func main() {
    db, err := database.ConnectDB()
    if err != nil {
        log.Fatal(err)
    }

    err = db.AutoMigrate(
        &models.User{},
        &models.Bouquet{},
        &models.Order{},
    )

    http.HandleFunc("/", handlers.HomeHandler)

    fmt.Println("Flower Delivery запущен")
    // fmt.Println("Открой http://localhost:8080")
    err = exec.Command("cmd", "/c", "start", "http://localhost:8080").Start()
    if err != nil {
        log.Println("Не удалось открыть браузер", err)
    }

    err = http.ListenAndServe(":8080", nil)
    if err != nil {
        log.Fatal(err)
    }
}
