package main

import (
    "log"
    "os"
    "strings"

    "prFlowers/database"
    "prFlowers/models"
)

func main() {
    if len(os.Args) != 2 {
        log.Fatal("Укажите почту пользователя")
    }

    email := strings.ToLower(strings.TrimSpace(os.Args[1]))

    db, err := database.ConnectDB()

    if err != nil {
        log.Fatal(err)
    }

    result := db.Model(&models.User{}).
        Where("email = ?", email).
        Update("role", models.RoleAdmin)

    if result.Error != nil {
        log.Fatal(result.Error)
    }

    if result.RowsAffected == 0 {
        log.Fatal("Пользователь не найден")
    }

    log.Println("Пользователь назначен администратором")
}