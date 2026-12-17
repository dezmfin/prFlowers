package main

import (
    "context"
    "errors"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "prFlowers/database"
    "prFlowers/handlers"
    "prFlowers/models"
)

func main() {
    if err := run(); err != nil {
        log.Fatal(err)
    }
}

func run() error {
    // Подключение к базе данных
    db, err := database.ConnectDB()

    if err != nil {
        return err
    }

    sqlDB, err := db.DB()

    if err != nil {
        return err
    }

    defer sqlDB.Close()

    // Создание таблиц
    err = db.AutoMigrate(
        &models.User{},
        &models.Bouquet{},
        &models.Order{},
    )

    if err != nil {
        return err
    }

    // Добавление начальных букетов
    err = database.AddBouquets(db)

    if err != nil {
        return err
    }

    store := &database.OrderStore{
        DB: db,
    }

    orders := handlers.OrderHandler{
        Store: store,
    }

    // Регистрация страниц и обработчиков
    mux := http.NewServeMux()

    mux.HandleFunc("GET /", handlers.HomeHandler)
    mux.HandleFunc("GET /bouquets", handlers.CatalogHandler(db))

    mux.HandleFunc("GET /orders", orders.Page)
    mux.HandleFunc("POST /orders/save", orders.Save)
    mux.HandleFunc("POST /orders/delete", orders.Delete)

    // Создание HTTP-сервера
    server := &http.Server{
        Addr:              "127.0.0.1:8080",
        Handler:           handlers.LogRequests(mux),
        ReadHeaderTimeout: 5 * time.Second,
    }

    // Канал для сигналов операционной системы
    stop := make(chan os.Signal, 1)

    signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
    defer signal.Stop(stop)

    // Канал для ошибок сервера
    serverErrors := make(chan error, 1)

    // Запуск сервера в отдельной горутине
    go func() {
        log.Println("Flower Delivery запущен")
        log.Println("http://localhost:8080")

        serverErrors <- server.ListenAndServe()
    }()

    // Ожидание сигнала или ошибки
    select {
    case sig := <-stop:
        log.Println("Получен сигнал:", sig)

    case err := <-serverErrors:
        if !errors.Is(err, http.ErrServerClosed) {
            return err
        }

        return nil
    }

    // Создание контекста с ограничением времени
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )

    defer cancel()

    // Корректное завершение работы сервера
    err = server.Shutdown(ctx)

    if err != nil {
        server.Close()
        return err
    }

    log.Println("Сервер остановлен")

    return nil
}