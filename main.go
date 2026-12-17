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

    users := &database.UserStore{
        DB: db,
    }

    auth := handlers.AuthHandler{
        Users: users,
    }
    
    admin := handlers.AdminHandler{
        DB:     db,
        Orders: store,
    }

    // Регистрация страниц и обработчиков
   mux := http.NewServeMux()
   
   // Общие страницы
   mux.HandleFunc("GET /", handlers.HomeHandler)
   mux.HandleFunc("GET /bouquets", handlers.CatalogHandler(db))
   
   // Регистрация и авторизация
   mux.HandleFunc("GET /register", auth.RegisterPage)
   mux.HandleFunc("POST /register", auth.Register)
   
   mux.HandleFunc("GET /login", auth.LoginPage)
   mux.HandleFunc("POST /login", auth.Login)
   
   mux.HandleFunc("POST /logout", auth.RequireLogin(auth.Logout))
   
   // Личный кабинет
   mux.HandleFunc("GET /account", auth.RequireLogin(auth.Account))
   
   // Заказы покупателей 
   mux.HandleFunc("GET /orders", auth.RequireLogin(orders.Page))
   mux.HandleFunc("POST /orders/save", auth.RequireLogin(orders.Save))
   mux.HandleFunc("POST /orders/delete", auth.RequireLogin(orders.Delete))
   
   // Панель администратора 
   mux.HandleFunc("GET /admin", auth.RequireAdmin(admin.Page))
   
   mux.HandleFunc(
        "POST /admin/bouquets/create",
        auth.RequireAdmin(admin.CreateBouquet),
    )
    
    mux.HandleFunc(
        "POST /admin/bouquets/update",
        auth.RequireAdmin(admin.UpdateBouquet),
    )
    
    mux.HandleFunc(
        "POST /admin/orders/status",
        auth.RequireAdmin(admin.ChangeStatus),
    )

    // Создание HTTP-сервера
    server := &http.Server{
        Addr:              "127.0.0.1:8080",
        Handler: handlers.LogRequests(handlers.ProtectForms(mux)),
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