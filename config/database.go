package config

import (
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"todo-desktop/models"
)

func Connect() *gorm.DB {
	dataDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	appDir := filepath.Join(dataDir, "todo-desktop")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(appDir, "todo.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal membuka database: ", err)
	}
	if err := db.AutoMigrate(&models.Task{}); err != nil {
		log.Fatal("gagal migrasi database: ", err)
	}
	log.Println("Database:", dbPath)
	return db
}
