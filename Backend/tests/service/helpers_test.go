package service_test

import (
	"fraud-detection-engine/config"
)

// getTestAdminConfig returns test admin configuration
func getTestAdminConfig() *config.AdminConfig {
	return &config.AdminConfig{
		ID:       "00000000-0000-0000-0000-000000000001",
		Email:    "admin@test.com",
		Name:     "Test Admin",
		Password: "Admin@123",
		Role:     "admin",
	}
}
