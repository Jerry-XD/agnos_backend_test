package patient

import (
	"time"

	"agnos_backend_test/internal/models"
)

// Gender — only M or F are valid.
type Gender string

const (
	GenderMale   Gender = "M"
	GenderFemale Gender = "F"
)

func (g Gender) Valid() bool {
	return g == GenderMale || g == GenderFemale
}

// Patient belongs to exactly one hospital (HospitalID); (hospital_id, patient_hn) is unique.
type Patient struct {
	models.Model
	HospitalID   uint      `json:"hospital_id"`
	FirstNameTH  string    `json:"first_name_th"`
	MiddleNameTH string    `json:"middle_name_th"`
	LastNameTH   string    `json:"last_name_th"`
	FirstNameEN  string    `json:"first_name_en"`
	MiddleNameEN string    `json:"middle_name_en"`
	LastNameEN   string    `json:"last_name_en"`
	DateOfBirth  time.Time `json:"date_of_birth" gorm:"type:date"`
	PatientHN    string    `json:"patient_hn"`
	NationalID   string    `json:"national_id"` // 13-digit Thai national id (may be empty)
	PassportID   string    `json:"passport_id"`
	PhoneNumber  string    `json:"phone_number"`
	Email        string    `json:"email"`
	Gender       Gender    `json:"gender"` // M or F
}
