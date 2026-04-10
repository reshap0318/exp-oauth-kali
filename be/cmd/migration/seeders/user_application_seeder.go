package seeders

import (
	"fmt"
	"log"

	"github.com/reshap0318/go-boilerplate/internal/models"
	"gorm.io/gorm"
)

// SeedUserApplications maps users to applications
func SeedUserApplications(db *gorm.DB, userEmails map[string]uint, appIDs map[string]uint) {
	fmt.Println("Seeding user applications...")

	// Super Admin: all apps (app1, app2, app3)
	// user01: 2 apps (app1, app2)
	// user02: 1 app (app1)
	userApps := map[string][]string{
		"suAdmin@app.com":  {"app1", "app2", "app3"},
		"user01@app.com":  {"app1", "app2"},
		"user02@app.com":  {"app1"},
	}

	count := 0
	for email, appNames := range userApps {
		userID, userOK := userEmails[email]
		if !userOK {
			log.Printf("User %s not found, skipping", email)
			continue
		}

		for _, appName := range appNames {
			appID, appOK := appIDs[appName]
			if !appOK {
				log.Printf("Application %s not found, skipping", appName)
				continue
			}

			var existing models.UserHasApplication
			err := db.Where("user_id = ? AND application_id = ?", userID, appID).First(&existing).Error
			if err == nil {
				fmt.Printf("  ⊘ User application %s-%s already exists, skipping\n", email, appName)
				continue
			}

			ua := models.UserHasApplication{
				UserID:        userID,
				ApplicationID: appID,
			}

			if err := db.Create(&ua).Error; err != nil {
				log.Printf("Failed to create user_application for %s-%s: %v", email, appName, err)
			} else {
				count++
			}
		}
	}

	fmt.Printf("✓ Seeded %d user applications\n", count)
}
