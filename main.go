package main

import (
	"embed"
	"html/template"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

//go:embed templates/*
var templatesFS embed.FS

// Wish model
type Wish struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Text      string    `gorm:"size:500;not null" json:"text"`
	CoinType  string    `gorm:"size:20;default:'gold'" json:"coin_type"`
	CreatedAt time.Time `json:"created_at"`
}

var db *gorm.DB

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("wishes.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&Wish{})

	// Seed with some initial wishes if empty
	var count int64
	db.Model(&Wish{}).Count(&count)
	if count == 0 {
		seeds := []Wish{
			{Text: "May everyone find their inner peace", CoinType: "gold"},
			{Text: "Hoping for a world with more kindness", CoinType: "silver"},
			{Text: "Wishing health and happiness to all families", CoinType: "copper"},
			{Text: "May your dreams come true this year", CoinType: "gold"},
			{Text: "Peace and prosperity for all nations", CoinType: "silver"},
		}
		db.Create(&seeds)
		log.Println("Database seeded with initial wishes")
	}
}

func main() {
	initDB()

	app := fiber.New(fiber.Config{
		Views: nil, // We'll handle templates manually
	})

	app.Use(logger.New())

	// Parse templates
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))

	// Main page
	app.Get("/", func(c *fiber.Ctx) error {
		var totalWishes int64
		db.Model(&Wish{}).Count(&totalWishes)

		c.Set("Content-Type", "text/html")
		var buf strings.Builder
		err := tmpl.ExecuteTemplate(&buf, "index.html", fiber.Map{
			"TotalWishes": totalWishes,
		})
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		return c.SendString(buf.String())
	})

	// Add new wish
	app.Post("/api/wish", func(c *fiber.Ctx) error {
		type WishInput struct {
			Text     string `json:"text"`
			CoinType string `json:"coin_type"`
		}

		var input WishInput
		if err := c.BodyParser(&input); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid request format",
			})
		}

		// Validation
		text := strings.TrimSpace(input.Text)
		if len(text) < 3 {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"error":   "Wish must be at least 3 characters",
			})
		}
		if len(text) > 500 {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"error":   "Wish cannot exceed 500 characters",
			})
		}

		coinType := input.CoinType
		if coinType != "gold" && coinType != "silver" && coinType != "copper" {
			coinType = "gold"
		}

		wish := Wish{
			Text:     text,
			CoinType: coinType,
		}

		if err := db.Create(&wish).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"error":   "Failed to save wish",
			})
		}

		var totalWishes int64
		db.Model(&Wish{}).Count(&totalWishes)

		return c.JSON(fiber.Map{
			"success":     true,
			"wish":        wish,
			"totalWishes": totalWishes,
		})
	})

	// Get random wish
	app.Get("/api/random", func(c *fiber.Ctx) error {
		var wishes []Wish
		db.Find(&wishes)

		if len(wishes) == 0 {
			return c.Status(404).JSON(fiber.Map{
				"success": false,
				"error":   "No wishes in the well yet",
			})
		}

		randomWish := wishes[rand.Intn(len(wishes))]
		return c.JSON(fiber.Map{
			"success": true,
			"wish":    randomWish,
		})
	})

	// Get stats
	app.Get("/api/stats", func(c *fiber.Ctx) error {
		var total int64
		var goldCount, silverCount, copperCount int64

		db.Model(&Wish{}).Count(&total)
		db.Model(&Wish{}).Where("coin_type = ?", "gold").Count(&goldCount)
		db.Model(&Wish{}).Where("coin_type = ?", "silver").Count(&silverCount)
		db.Model(&Wish{}).Where("coin_type = ?", "copper").Count(&copperCount)

		return c.JSON(fiber.Map{
			"total":  total,
			"gold":   goldCount,
			"silver": silverCount,
			"copper": copperCount,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Wishing Well running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
