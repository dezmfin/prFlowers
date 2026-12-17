package handlers

import (
	"html/template"
	"log"
	"net/http"
	"gorm.io/gorm"
	"prFlowers/models"
)

func CatalogHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var bouquets []models.Bouquet

		result := db.WithContext(r.Context()).Find(&bouquets)
		if result.Error != nil {
			log.Println("Ошибка загрузки букетов из базы данных:", result.Error)
			http.Error(w, "Ошиюка загрузки каталога", http.StatusInternalServerError)
			return
		}

		page, err := template.ParseFiles("templates/catalog.html")
		if err != nil {
			log.Println("Ошибка загрузки шаблона:", err)
			http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		err = page.Execute(w, bouquets)
		if err != nil {
			log.Println("Ошибка отображения каталога:", err)
		}
	}
}