package handlers

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"todo-desktop/models"
)

type TaskHandler struct{ DB *gorm.DB }

type taskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Priority    string `json:"priority"`
	DueAt       string `json:"due_at"`
}

func (h TaskHandler) List(c *fiber.Ctx) error {
	var tasks []models.Task
	query := h.DB.Order("completed ASC").Order("due_at ASC")
	if status := c.Query("status"); status == "active" {
		query = query.Where("completed = ?", false)
	} else if status == "completed" {
		query = query.Where("completed = ?", true)
	}
	if err := query.Find(&tasks).Error; err != nil {
		return fiber.NewError(500, "Gagal mengambil tugas")
	}
	return c.JSON(tasks)
}

func parseInput(c *fiber.Ctx) (taskInput, time.Time, error) {
	var in taskInput
	if err := c.BodyParser(&in); err != nil {
		return in, time.Time{}, fiber.NewError(400, "Format data tidak valid")
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return in, time.Time{}, fiber.NewError(400, "Judul tugas wajib diisi")
	}
	if in.Priority == "" {
		in.Priority = "Sedang"
	}
	if in.Category == "" {
		in.Category = "Umum"
	}
	var due time.Time
	if in.DueAt != "" {
		parsed, err := time.ParseInLocation("2006-01-02T15:04", in.DueAt, time.Local)
		if err != nil {
			return in, due, fiber.NewError(400, "Format deadline tidak valid")
		}
		due = parsed
	}
	return in, due, nil
}

func (h TaskHandler) Create(c *fiber.Ctx) error {
	in, due, err := parseInput(c)
	if err != nil {
		return err
	}
	task := models.Task{Title: in.Title, Description: in.Description, Category: in.Category, Priority: in.Priority, DueAt: due}
	if err := h.DB.Create(&task).Error; err != nil {
		return fiber.NewError(500, "Gagal menyimpan tugas")
	}
	return c.Status(201).JSON(task)
}

func (h TaskHandler) Update(c *fiber.Ctx) error {
	var task models.Task
	if err := h.DB.First(&task, c.Params("id")).Error; err != nil {
		return fiber.NewError(404, "Tugas tidak ditemukan")
	}
	in, due, err := parseInput(c)
	if err != nil {
		return err
	}
	task.Title, task.Description, task.Category, task.Priority, task.DueAt = in.Title, in.Description, in.Category, in.Priority, due
	task.ReminderSent = false
	if err := h.DB.Save(&task).Error; err != nil {
		return fiber.NewError(500, "Gagal memperbarui tugas")
	}
	return c.JSON(task)
}

func (h TaskHandler) Toggle(c *fiber.Ctx) error {
	var task models.Task
	if err := h.DB.First(&task, c.Params("id")).Error; err != nil {
		return fiber.NewError(404, "Tugas tidak ditemukan")
	}
	task.Completed = !task.Completed
	if err := h.DB.Save(&task).Error; err != nil {
		return fiber.NewError(500, "Gagal mengubah status")
	}
	return c.JSON(task)
}

func (h TaskHandler) Delete(c *fiber.Ctx) error {
	result := h.DB.Delete(&models.Task{}, c.Params("id"))
	if result.Error != nil {
		return fiber.NewError(500, "Gagal menghapus tugas")
	}
	if result.RowsAffected == 0 {
		return fiber.NewError(404, "Tugas tidak ditemukan")
	}
	return c.SendStatus(204)
}

func (h TaskHandler) Stats(c *fiber.Ctx) error {
	var total, done, active int64
	h.DB.Model(&models.Task{}).Count(&total)
	h.DB.Model(&models.Task{}).Where("completed = ?", true).Count(&done)
	h.DB.Model(&models.Task{}).Where("completed = ?", false).Count(&active)
	return c.JSON(fiber.Map{"total": total, "completed": done, "active": active})
}