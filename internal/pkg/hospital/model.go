package hospital

import "agnos_backend_test/internal/models"

// Well-known hospital codes (match the seeded fixed ids).
const (
	CodeHospitalA = "hospital-a"
	CodeHospitalB = "hospital-b"
)

type Hospital struct {
	models.Model
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"name"`
}
