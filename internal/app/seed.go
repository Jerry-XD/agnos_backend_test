package app

import (
	"time"

	"agnos_backend_test/internal/models"
	"agnos_backend_test/internal/pkg/hospital"
	"agnos_backend_test/internal/pkg/patient"
	"agnos_backend_test/internal/pkg/staff"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// mustDate parses a "YYYY-MM-DD" string into a UTC-midnight time.Time.
func mustDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// Fixed hospital ids for convenience in seeded/test data.
const (
	hospitalAID uint = 1
	hospitalBID uint = 2
)

// Seed inserts hospitals (with fixed ids), sample staff, and sample patients for
// local testing. It is idempotent — existing rows are left untouched — so it is
// safe to run repeatedly. Requires migrations to have been applied first.
func Seed(db *gorm.DB) error {
	if err := seedHospitals(db); err != nil {
		return err
	}
	if err := seedStaff(db); err != nil {
		return err
	}
	return seedPatients(db)
}

func seedHospitals(db *gorm.DB) error {
	hospitals := []hospital.Hospital{
		{Model: models.Model{ID: hospitalAID}, Code: hospital.CodeHospitalA, Name: "Hospital A"},
		{Model: models.Model{ID: hospitalBID}, Code: hospital.CodeHospitalB, Name: "Hospital B"},
	}
	for i := range hospitals {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&hospitals[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedStaff(db *gorm.DB) error {
	// password for every seeded staff member is "secret1".
	creds := []struct {
		username   string
		password   string
		hospitalID uint
	}{
		{"alice", "secret1", hospitalAID},
		{"bob", "secret1", hospitalBID},
	}

	for _, c := range creds {
		hash, err := bcrypt.GenerateFromPassword([]byte(c.password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		s := &staff.Staff{Username: c.username, Password: string(hash), HospitalID: c.hospitalID}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(s).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedPatients(db *gorm.DB) error {
	patients := []patient.Patient{
		{
			HospitalID: hospitalAID, PatientHN: "HN-A-001",
			FirstNameTH: "ธนวัฒน์", LastNameTH: "ใจดี",
			FirstNameEN: "Thanawat", LastNameEN: "Jaidee",
			DateOfBirth: mustDate("1990-05-14"), NationalID: "1103700000001",
			PhoneNumber: "0811111111", Email: "thanawat@example.com", Gender: "M",
		},
		{
			HospitalID: hospitalAID, PatientHN: "HN-A-002",
			FirstNameTH: "เจน", LastNameTH: "สมิธ",
			FirstNameEN: "Jane", LastNameEN: "Smith",
			DateOfBirth: mustDate("1985-11-02"), PassportID: "AA1234567",
			PhoneNumber: "0822222222", Email: "jane@example.com", Gender: "F",
		},
		{
			HospitalID: hospitalAID, PatientHN: "HN-A-003",
			FirstNameEN: "John", LastNameEN: "Smith",
			DateOfBirth: mustDate("1978-03-21"), NationalID: "1103700000003",
			PhoneNumber: "0833333333", Email: "john@example.com", Gender: "M",
		},
		{
			// Different hospital — proves search scoping (alice must NOT see this).
			HospitalID: hospitalBID, PatientHN: "HN-B-001",
			FirstNameEN: "Somchai", LastNameEN: "Prasert",
			DateOfBirth: mustDate("1982-07-30"), NationalID: "1109900000001",
			PhoneNumber: "0844444444", Email: "somchai@example.com", Gender: "M",
		},
	}

	for i := range patients {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&patients[i]).Error; err != nil {
			return err
		}
	}
	return nil
}
