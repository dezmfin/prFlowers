package main

import (
    "fmt"
    "prFlowers/models"
)

func calculateTotal(
    bouquets []models.Bouquet,
    cart map[uint]int,
) float64 {

    total := 0.0

    for _, bouquet := range bouquets {
        quantity := cart[bouquet.ID]

        if quantity > 0 && bouquet.InStock {
            total += bouquet.Price * float64(quantity)
        }
    }

    return total
}

func main() {

    bouquets := []models.Bouquet{
        {
            ID: 1,
            Name: "Красные розы",
            Price: 3500,
            InStock: true,
        },
        {
            ID: 2,
            Name: "Белые тюльпаны",
            Price: 2500,
            InStock: true,
        },
        {
            ID: 3,
            Name: "Ромашки",
            Price: 1500,
            InStock: false,
        },
    }

    cart := map[uint]int{
        1: 2,
        2: 1,
    }

    fmt.Println("Магазин Flower Delivery")
    fmt.Println("Наши букеты:")

    for _, bouquet := range bouquets {
        if bouquet.IsAvailable() {
            fmt.Println(bouquet.Name, "-", bouquet.Price, "руб.")
        }
    }

    total := calculateTotal(bouquets, cart)

    fmt.Println("Сумма заказа:", total, "руб.")

    user := models.User{
        Name: "Анна",
        Role: "admin",
    }

    if user.IsAdmin() {
        fmt.Println("Пользователь является администратором")
    }

    order := models.Order{
        ID: 1,
        Status: models.StatusNew,
    }

    err := order.SetStatus(models.StatusAccepted)

    if err != nil {
        fmt.Println("Ошибка:", err)
    } else {
        fmt.Println("Статус заказа:", order.Status)
    }
}