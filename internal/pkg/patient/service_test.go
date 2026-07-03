package patient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"agnos_backend_test/internal/core/apperror"
	"agnos_backend_test/internal/core/token"
	"agnos_backend_test/internal/handlers/middlewares"
	"agnos_backend_test/internal/pkg/hospital"

	"github.com/gin-gonic/gin"
)

const (
	testHospitalID   uint = 1
	testHospitalCode      = hospital.CodeHospitalA
)

type mockRepository struct {
	search func(ctx context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error)
}

func (m *mockRepository) Search(ctx context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error) {
	return m.search(ctx, hospitalID, req)
}

type mockHIS struct {
	fetch func(ctx context.Context, id string) (*HISPatient, error)
}

func (m *mockHIS) FetchPatient(ctx context.Context, id string) (*HISPatient, error) {
	return m.fetch(ctx, id)
}

func TestGetFromHIS_Success(t *testing.T) {
	svc := NewService(
		&mockRepository{},
		&mockHIS{fetch: func(_ context.Context, id string) (*HISPatient, error) {
			return &HISPatient{PatientHN: "HN001", FirstNameEN: "John", NationalID: id, Gender: "M"}, nil
		}},
	)

	p, err := svc.GetFromHIS(context.Background(), "1103700000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.NationalID != "1103700000001" || p.FirstNameEN != "John" {
		t.Fatalf("unexpected patient: %+v", p)
	}
}

func TestGetFromHIS_NotFound(t *testing.T) {
	svc := NewService(
		&mockRepository{},
		&mockHIS{fetch: func(_ context.Context, id string) (*HISPatient, error) {
			return nil, apperror.ErrNotFound
		}},
	)

	_, err := svc.GetFromHIS(context.Background(), "unknown")
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestMockHISClient_ReturnsThreeRecords(t *testing.T) {
	client := NewMockHISClient()

	// Known national_id.
	if _, err := client.FetchPatient(context.Background(), "1103700000001"); err != nil {
		t.Fatalf("expected national_id hit, got %v", err)
	}
	// Known passport_id.
	if _, err := client.FetchPatient(context.Background(), "AA1234567"); err != nil {
		t.Fatalf("expected passport hit, got %v", err)
	}
	// Unknown id.
	if _, err := client.FetchPatient(context.Background(), "does-not-exist"); !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
	if len(mockHISPatients) != 3 {
		t.Fatalf("expected 3 mock records, got %d", len(mockHISPatients))
	}
}

func TestSearch_ForwardsHospitalID(t *testing.T) {
	var gotHospitalID uint
	svc := NewService(
		&mockRepository{search: func(_ context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error) {
			gotHospitalID = hospitalID
			return []Patient{{HospitalID: hospitalID, PatientHN: "HN001"}}, nil
		}},
		&mockHIS{},
	)

	res, err := svc.Search(context.Background(), 2, &SearchRequest{LastName: "smith"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotHospitalID != 2 {
		t.Fatalf("search hospital_id=%d, want 2 (staff's own)", gotHospitalID)
	}
	if len(res) != 1 {
		t.Fatalf("got %d patients, want 1", len(res))
	}
}

func TestHISRoute_HTTP_NoAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := NewService(&mockRepository{}, NewMockHISClient())
	r := gin.New()
	RegisterHISRoutes(r, NewEndpoint(svc))

	// Known id, no Authorization header -> 200.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/his/patients/1103700000001", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s, want 200", w.Code, w.Body.String())
	}

	// Unknown id -> 404.
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/his/patients/0000000000000", nil))
	if w2.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404", w2.Code)
	}
}

func TestPatientSearch_HTTP_RequiresLogin(t *testing.T) {
	const secret = "topsecret"
	gin.SetMode(gin.TestMode)

	var gotHospitalID uint
	svc := NewService(
		&mockRepository{search: func(_ context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error) {
			gotHospitalID = hospitalID
			return []Patient{}, nil
		}},
		&mockHIS{},
	)
	r := gin.New()
	RegisterRoutes(r, NewEndpoint(svc), middlewares.Auth(secret))

	// No token -> 401.
	wNo := httptest.NewRecorder()
	r.ServeHTTP(wNo, httptest.NewRequest(http.MethodGet, "/patient/search?last_name=smith", nil))
	if wNo.Code != http.StatusUnauthorized {
		t.Fatalf("no-token status=%d, want 401", wNo.Code)
	}

	// Valid token -> 200, and the hospital id from the token reaches the repo.
	tok, err := token.Generate(secret, time.Hour, 1, testHospitalID, testHospitalCode)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	authed := httptest.NewRequest(http.MethodGet, "/patient/search?last_name=smith", nil)
	authed.Header.Set("Authorization", "Bearer "+tok)
	wOk := httptest.NewRecorder()
	r.ServeHTTP(wOk, authed)
	if wOk.Code != http.StatusOK {
		t.Fatalf("authed status=%d body=%s, want 200", wOk.Code, wOk.Body.String())
	}
	if gotHospitalID != testHospitalID {
		t.Fatalf("repo got hospital_id=%d, want %d (from token)", gotHospitalID, testHospitalID)
	}
}
