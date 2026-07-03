package staff

import "agnos_backend_test/internal/models"

// Staff belongs to exactly one hospital (HospitalID); username is unique per hospital.
type Staff struct {
	models.Model
	HospitalID uint   `json:"hospital_id"`
	Username   string `json:"username"`
	Password   string `json:"-"` // bcrypt hash
}
