package database

import (
    "context"
    "testing"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "prFlowers/models"
)

func TestOrderCRUD(t *testing.T) {
    // Создаём временную базу данных
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})

    if err != nil {
        t.Fatal(err)
    }

    sqlDB, err := db.DB()

    if err != nil {
        t.Fatal(err)
    }

    defer sqlDB.Close()

    sqlDB.SetMaxOpenConns(1)

    err = db.AutoMigrate(&models.Bouquet{}, &models.Order{})

    if err != nil {
        t.Fatal(err)
    }

    store := OrderStore{DB: db}
    ctx := context.Background()

    bouquet := models.Bouquet{
        Name: "Розы",
        Price: 1000,
        InStock: true,
    }

    if err := db.Create(&bouquet).Error; err != nil {
        t.Fatal(err)
    }

    // Создание заказа
    order := models.Order{
        BouquetID: bouquet.ID,
        Quantity: 1,
        Address: "Тестовый адрес",
        PaymentMethod: "cash",
        Status: models.StatusNew,
    }

    err = store.Create(ctx, &order)

    if err != nil || order.ID == 0 {
        t.Fatal("Ошибка создания заказа:", err)
    }

    // Получение заказов
    orders, err := store.All(ctx)

    if err != nil || len(orders) != 1 {
        t.Fatal("Ошибка получения заказов:", err)
    }

    // Изменение заказа
    order.Quantity = 2

    err = store.Update(ctx, &order)

    if err != nil {
        t.Fatal(err)
    }

    found, err := store.Find(ctx, order.ID)

    if err != nil || found.Quantity != 2 {
        t.Fatal("Ошибка изменения заказа:", err)
    }

    // Удаление заказа
    err = store.Delete(ctx, order.ID)

    if err != nil {
        t.Fatal(err)
    }

    orders, err = store.All(ctx)

    if err != nil || len(orders) != 0 {
        t.Fatal("Ошибка удаления заказа:", err)
    }
}