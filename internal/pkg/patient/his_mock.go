package patient

import (
	"context"

	"agnos_backend_test/internal/core/apperror"
)

// mockHISClient serves canned HIS data until the real HIS is available.
type mockHISClient struct {
	byID map[string]*HISPatient
}

// mockHISPatients — 3 sample records, looked up by national_id or passport_id.
var mockHISPatients = []HISPatient{
	{
		FirstNameTH: "ธนวัฒน์", LastNameTH: "ใจดี",
		FirstNameEN: "Thanawat", LastNameEN: "Jaidee",
		DateOfBirth: "1990-05-14", PatientHN: "HN-A-001",
		NationalID:  "1103700000001",
		PhoneNumber: "0811111111", Email: "thanawat@example.com", Gender: "M",
	},
	{
		FirstNameTH: "สุดา", LastNameTH: "รักดี",
		FirstNameEN: "Suda", LastNameEN: "Rakdee",
		DateOfBirth: "1988-09-02", PatientHN: "HN-A-002",
		NationalID:  "1234567890123",
		PhoneNumber: "0822222222", Email: "suda@example.com", Gender: "F",
	},
	{
		FirstNameEN: "John", LastNameEN: "Doe",
		DateOfBirth: "1980-01-20", PatientHN: "HN-A-003",
		PassportID:  "AA1234567",
		PhoneNumber: "0833333333", Email: "john.doe@example.com", Gender: "M",
	},
}

func NewMockHISClient() HISClient {
	byID := make(map[string]*HISPatient, len(mockHISPatients)*2)
	for i := range mockHISPatients {
		p := &mockHISPatients[i]
		if p.NationalID != "" {
			byID[p.NationalID] = p
		}
		if p.PassportID != "" {
			byID[p.PassportID] = p
		}
	}
	return &mockHISClient{byID: byID}
}

func (c *mockHISClient) FetchPatient(_ context.Context, id string) (*HISPatient, error) {
	if p, ok := c.byID[id]; ok {
		return p, nil
	}
	return nil, apperror.ErrNotFound
}
