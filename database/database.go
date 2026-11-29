package database

import (
    "fmt"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func ConnectDB() (*gorm.DB, error) {

    db, err := gorm.Open(sqlite.Open("flower.db"), &gorm.Config{})

    if err != nil {
        return nil, fmt.Errorf("ошибка подключения к базе: %w", err)
    }

    fmt.Println("База данных успешно подключена!")

    return db, nil
}