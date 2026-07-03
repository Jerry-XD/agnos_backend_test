package staff

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"agnos_backend_test/internal/core/apperror"
	"agnos_backend_test/internal/core/token"
	"agnos_backend_test/internal/models"
	"agnos_backend_test/internal/pkg/hospital"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type mockRepository struct {
	create func(ctx context.Context, s *Staff) error
	find   func(ctx context.Context, username string, hospitalID uint) (*Staff, error)
}

func (m *mockRepository) Create(ctx context.Context, s *Staff) error { return m.create(ctx, s) }
func (m *mockRepository) FindByUsernameAndHospitalID(ctx context.Context, u string, hospitalID uint) (*Staff, error) {
	return m.find(ctx, u, hospitalID)
}

type mockHospitalRepo struct {
	findByCode func(ctx context.Context, code string) (*hospital.Hospital, error)
}

func (m *mockHospitalRepo) FindByCode(ctx context.Context, code string) (*hospital.Hospital, error) {
	return m.findByCode(ctx, code)
}

// hospitalA returns a stub hospital repo that resolves "hospital-a" to id 1.
func hospitalA() *mockHospitalRepo {
	return &mockHospitalRepo{findByCode: func(_ context.Context, code string) (*hospital.Hospital, error) {
		if code != hospital.CodeHospitalA {
			return nil, gorm.ErrRecordNotFound
		}
		return &hospital.Hospital{Model: models.Model{ID: 1}, Code: code, Name: "Hospital A"}, nil
	}}
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	return string(h)
}

func TestCreate_Success(t *testing.T) {
	var saved *Staff
	svc := NewService(&mockRepository{
		create: func(_ context.Context, s *Staff) error { saved = s; return nil },
	}, hospitalA(), "secret", time.Hour)

	err := svc.Create(context.Background(), &CreateRequest{Username: "alice", Password: "secret1", Hospital: "hospital-a"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.HospitalID != 1 {
		t.Fatalf("hospital_id=%d, want 1", saved.HospitalID)
	}
	if bcrypt.CompareHashAndPassword([]byte(saved.Password), []byte("secret1")) != nil {
		t.Fatal("password must be stored as a matching bcrypt hash")
	}
}

func TestCreate_UnknownHospital(t *testing.T) {
	svc := NewService(&mockRepository{
		create: func(_ context.Context, s *Staff) error { return nil },
	}, hospitalA(), "secret", time.Hour)

	err := svc.Create(context.Background(), &CreateRequest{Username: "alice", Password: "secret1", Hospital: "no-such-hospital"})
	if !errors.Is(err, apperror.ErrBadRequest) {
		t.Fatalf("got %v, want ErrBadRequest", err)
	}
}

func TestCreate_DuplicateUsername(t *testing.T) {
	// Simulate the raw Postgres unique-violation the driver returns.
	svc := NewService(&mockRepository{
		create: func(_ context.Context, s *Staff) error {
			return &pgconn.PgError{Code: "23505", ConstraintName: "idx_staffs_hospital_username"}
		},
	}, hospitalA(), "secret", time.Hour)

	err := svc.Create(context.Background(), &CreateRequest{Username: "alice", Password: "secret1", Hospital: "hospital-a"})
	if !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("got %v, want ErrConflict", err)
	}
}

func TestLogin_Success(t *testing.T) {
	svc := NewService(&mockRepository{
		find: func(_ context.Context, u string, hospitalID uint) (*Staff, error) {
			return &Staff{Model: models.Model{ID: 7}, Username: u, Password: mustHash(t, "secret1"), HospitalID: hospitalID}, nil
		},
	}, hospitalA(), "topsecret", time.Hour)

	res, err := svc.Login(context.Background(), &LoginRequest{Username: "alice", Password: "secret1", Hospital: "hospital-a"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Token == "" {
		t.Fatal("expected a token")
	}

	claims, err := token.Parse("topsecret", res.Token)
	if err != nil {
		t.Fatalf("token parse: %v", err)
	}
	if claims.HospitalID != 1 || claims.Hospital != "hospital-a" {
		t.Fatalf("token hospital_id=%d code=%q, want 1/hospital-a", claims.HospitalID, claims.Hospital)
	}
	if claims.Subject != "7" {
		t.Fatalf("token subject=%q, want 7", claims.Subject)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := NewService(&mockRepository{
		find: func(_ context.Context, u string, hospitalID uint) (*Staff, error) {
			return &Staff{Model: models.Model{ID: 1}, Username: u, Password: mustHash(t, "correct"), HospitalID: hospitalID}, nil
		},
	}, hospitalA(), "topsecret", time.Hour)

	_, err := svc.Login(context.Background(), &LoginRequest{Username: "alice", Password: "wrong", Hospital: "hospital-a"})
	if !errors.Is(err, apperror.ErrUnauthorized) {
		t.Fatalf("got %v, want ErrUnauthorized", err)
	}
}

func TestLogin_UnknownUser(t *testing.T) {
	svc := NewService(&mockRepository{
		find: func(_ context.Context, u string, hospitalID uint) (*Staff, error) { return nil, gorm.ErrRecordNotFound },
	}, hospitalA(), "topsecret", time.Hour)

	_, err := svc.Login(context.Background(), &LoginRequest{Username: "nobody", Password: "secret1", Hospital: "hospital-a"})
	if !errors.Is(err, apperror.ErrUnauthorized) {
		t.Fatalf("got %v, want ErrUnauthorized", err)
	}
}

func newTestRouter(svc Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(r, NewEndpoint(svc))
	return r
}

func TestCreate_HTTP_ValidationError(t *testing.T) {
	r := newTestRouter(NewService(&mockRepository{
		create: func(_ context.Context, s *Staff) error { return nil },
	}, hospitalA(), "secret", time.Hour))

	// Missing password + hospital.
	req := httptest.NewRequest(http.MethodPost, "/staff/create", strings.NewReader(`{"username":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s, want 400", w.Code, w.Body.String())
	}
}

func TestLogin_HTTP_SuccessAndFailure(t *testing.T) {
	svc := NewService(&mockRepository{
		find: func(_ context.Context, u string, hospitalID uint) (*Staff, error) {
			if u != "alice" {
				return nil, gorm.ErrRecordNotFound
			}
			return &Staff{Model: models.Model{ID: 1}, Username: u, Password: mustHash(t, "secret1"), HospitalID: hospitalID}, nil
		},
	}, hospitalA(), "topsecret", time.Hour)
	r := newTestRouter(svc)

	// Success.
	okReq := httptest.NewRequest(http.MethodPost, "/staff/login",
		strings.NewReader(`{"username":"alice","password":"secret1","hospital":"hospital-a"}`))
	okReq.Header.Set("Content-Type", "application/json")
	okW := httptest.NewRecorder()
	r.ServeHTTP(okW, okReq)
	if okW.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s, want 200", okW.Code, okW.Body.String())
	}
	var body LoginResponse
	_ = json.Unmarshal(okW.Body.Bytes(), &body)
	if body.Token == "" {
		t.Fatal("expected token in response")
	}

	// Wrong password.
	badReq := httptest.NewRequest(http.MethodPost, "/staff/login",
		strings.NewReader(`{"username":"alice","password":"nope","hospital":"hospital-a"}`))
	badReq.Header.Set("Content-Type", "application/json")
	badW := httptest.NewRecorder()
	r.ServeHTTP(badW, badReq)
	if badW.Code != http.StatusUnauthorized {
		t.Fatalf("bad login status=%d, want 401", badW.Code)
	}
}
