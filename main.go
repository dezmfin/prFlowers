package main

import (
    "fmt"
    "log"

    "prFlowers/database"
    "prFlowers/models"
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
    if err != nil {
        log.Fatal(err)
    }

    // CREATE: создаём букет

    bouquet := models.Bouquet{
        Name:        "Розовые розы",
        Description: "Букет из 15 роз",
        Price:       3500,
        Image:       "roses.jpg",
        InStock:     true,
    }

    result := db.Create(&bouquet)

    if result.Error != nil {
        log.Fatal(result.Error)
    }

    fmt.Println("Букет добавлен!")

    // READ: получаем список букетов

    var bouquets []models.Bouquet

    result = db.Find(&bouquets)

    if result.Error != nil {
        log.Fatal(result.Error)
    }

    fmt.Println("Список букетов:")

    for _, item := range bouquets {
        fmt.Println(item.ID, item.Name, item.Price)
    }

    // UPDATE: изменяем цену

    result = db.Model(&bouquet).Update("Price", 3900)

    if result.Error != nil {
        log.Fatal(result.Error)
    }

    fmt.Println("Цена букета изменена!")

    // DELETE: удаляем букет

    result = db.Delete(&bouquet)

    if result.Error != nil {
        log.Fatal(result.Error)
    }

    fmt.Println("Букет удалён!")
}