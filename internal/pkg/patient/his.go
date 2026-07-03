package patient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"agnos_backend_test/internal/core/apperror"
)

// HISPatient is the raw response body from the HIS: GET /patient/search/{id}.
type HISPatient struct {
	FirstNameTH  string `json:"first_name_th"`
	MiddleNameTH string `json:"middle_name_th"`
	LastNameTH   string `json:"last_name_th"`
	FirstNameEN  string `json:"first_name_en"`
	MiddleNameEN string `json:"middle_name_en"`
	LastNameEN   string `json:"last_name_en"`
	DateOfBirth  string `json:"date_of_birth"`
	PatientHN    string `json:"patient_hn"`
	NationalID   string `json:"national_id"`
	PassportID   string `json:"passport_id"`
	PhoneNumber  string `json:"phone_number"`
	Email        string `json:"email"`
	Gender       string `json:"gender"`
}

type HISClient interface {
	FetchPatient(ctx context.Context, id string) (*HISPatient, error)
}

type httpHISClient struct {
	baseURL string
	client  *http.Client
}

// NewHTTPHISClient is the real client — kept for when the upstream HIS is live
// (the app currently uses the mock).
func NewHTTPHISClient(baseURL string, timeout time.Duration) HISClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &httpHISClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: timeout},
	}
}

func (h *httpHISClient) FetchPatient(ctx context.Context, id string) (*HISPatient, error) {
	endpoint := fmt.Sprintf("%s/patient/search/%s", h.baseURL, url.PathEscape(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, apperror.ErrInternal
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, apperror.ErrInternal
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var p HISPatient
		if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
			return nil, apperror.ErrInternal
		}
		return &p, nil
	case http.StatusNotFound:
		return nil, apperror.ErrNotFound
	default:
		return nil, apperror.ErrInternal
	}
}
