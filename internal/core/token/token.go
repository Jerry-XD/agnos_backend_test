// Package token owns the JWT payload and sign/parse logic. It lives in a
// neutral package (no gin, no HTTP) so both the service layer (which signs
// tokens) and the transport layer (which parses them) can depend on it without
// pulling in the web framework.
package token

import (
	"errors"
	"strconv"
	"time"

	jwt "github.com/golang-jwt/jwt/v4"
)

var ErrInvalid = errors.New("invalid token")

// Claims — Subject is the staff id; HospitalID scopes patient search; Hospital
// (code) routes to the right HIS.
type Claims struct {
	HospitalID uint   `json:"hospital_id"`
	Hospital   string `json:"hospital"`
	jwt.RegisteredClaims
}

func Generate(secret string, ttl time.Duration, staffID, hospitalID uint, hospitalCode string) (string, error) {
	now := time.Now()
	claims := Claims{
		HospitalID: hospitalID,
		Hospital:   hospitalCode,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(staffID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func Parse(secret, tokenString string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalid
		}
		return []byte(secret), nil
	})
	if err != nil || !tok.Valid {
		return nil, ErrInvalid
	}
	return claims, nil
}
