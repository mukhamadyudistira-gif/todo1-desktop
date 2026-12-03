package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os/exec"
	"runtime"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"gorm.io/gorm"

	"todo-desktop/config"
	"todo-desktop/handlers"
	"todo-desktop/models"
)

//go:embed frontend/* frontend/public/* frontend/public/css/* frontend/public/js/*
var embeddedFiles embed.FS

var apiServer *fiber.App

func main() {
	db := config.Connect()
	apiServer = newAPIServer(db)
	go func() {
		if err := apiServer.Listen("127.0.0.1:37891"); err != nil {
			log.Println("API server berhenti:", err)
		}
	}()
	go reminderLoop(db)

	frontend, err := fs.Sub(embeddedFiles, "frontend")
	if err != nil {
		log.Fatal("gagal membaca frontend:", err)
	}

	err = wails.Run(&options.App{
		Title:       "Daylist - Todo Desktop",
		Width:       1150,
		Height:      760,
		MinWidth:    760,
		MinHeight:   560,
		AssetServer: &assetserver.Options{Assets: frontend},
		OnShutdown: func(ctx context.Context) {
			if apiServer != nil {
				_ = apiServer.Shutdown()
			}
		},
	})
	if err != nil {
		log.Fatal("gagal menjalankan aplikasi:", err)
	}
}

func newAPIServer(db *gorm.DB) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "Daylist API", ErrorHandler: func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}
		return c.Status(code).JSON(fiber.Map{"error": err.Error()})
	}})
	app.Use(recover.New(), logger.New(), cors.New(cors.Config{AllowOrigins: "*"}))
	h := handlers.TaskHandler{DB: db}
	api := app.Group("/api")
	api.Get("/tasks", h.List)
	api.Post("/tasks", h.Create)
	api.Put("/tasks/:id", h.Update)
	api.Patch("/tasks/:id/toggle", h.Toggle)
	api.Delete("/tasks/:id", h.Delete)
	api.Get("/stats", h.Stats)
	return app
}

func reminderLoop(db *gorm.DB) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		var tasks []models.Task
		db.Where("completed = ? AND reminder_sent = ? AND due_at <> ? AND due_at > ? AND due_at <= ?", false, false, time.Time{}, now.Add(-1*time.Minute), now.Add(10*time.Minute)).Find(&tasks)
		for _, task := range tasks {
			notify("Pengingat Daylist", task.Title+" — deadline "+task.DueAt.Format("15:04"))
			db.Model(&task).Update("reminder_sent", true)
		}
	}
}

func notify(title, message string) {
	if runtime.GOOS == "linux" {
		_ = exec.Command("notify-send", title, message).Start()
	}
}
