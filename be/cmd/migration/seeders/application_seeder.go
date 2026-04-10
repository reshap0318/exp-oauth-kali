package seeders

import (
	"fmt"
	"log"

	"github.com/reshap0318/go-boilerplate/internal/models"
	"gorm.io/gorm"
)

// SeedApplications inserts default application data
func SeedApplications(db *gorm.DB) map[string]uint {
	fmt.Println("Seeding applications...")

	applications := []struct {
		Name        string
		Description string
		URL         string
	}{
		{
			Name:        "App1",
			Description: "Application One",
			URL:         "http://localhost:5174",
		},
		{
			Name:        "App2",
			Description: "Application Two",
			URL:         "http://localhost:5175",
		},
		{
			Name:        "App3",
			Description: "Application Three",
			URL:         "http://localhost:5176",
		},
	}

	resultMap := make(map[string]uint)

	for _, appData := range applications {
		var existing models.Application
		err := db.Where("name = ?", appData.Name).First(&existing).Error
		if err == nil {
			resultMap[appData.Name] = existing.ID
			fmt.Printf("  ⊘ Application %s already exists, skipping\n", appData.Name)
			continue
		}

		app := models.Application{
			Name:        appData.Name,
			Description: strPtr(appData.Description),
			URL:         strPtr(appData.URL),
		}

		if err := db.Create(&app).Error; err != nil {
			log.Printf("Failed to create application %s: %v", appData.Name, err)
		} else {
			resultMap[appData.Name] = app.ID
		}
	}

	fmt.Printf("✓ Seeded %d applications\n", len(resultMap))
	return resultMap
}

func strPtr(s string) *string {
	return &s
}
