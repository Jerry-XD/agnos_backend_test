// Package appcontext wraps *gin.Context with request binding/validation and
// typed access to auth claims. It is a transport-layer helper used by handlers
// only — services never receive it, so business logic stays free of gin.
package appcontext

import (
	"net/http"
	"reflect"
	"strconv"

	"agnos_backend_test/internal/core/apperror"
	"agnos_backend_test/internal/core/token"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

const (
	pathTag            = "path"
	compositeFormDepth = 3

	UserKey = "user" // gin context key for the auth claims
	LangKey = "lang" // gin context key for the resolved locale
)

var validate = validator.New()

// Context is the request-scoped wrapper used by handlers.
type Context struct {
	*gin.Context
}

func New(c *gin.Context) *Context {
	return &Context{c}
}

// Bind parses query (GET) or JSON body (others), path params, then validates.
func (c *Context) Bind(i interface{}) error {
	if c.Request.Method == http.MethodGet {
		_ = c.ShouldBindQuery(i)
	} else {
		_ = c.ShouldBindJSON(i)
	}

	c.parsePath(i, 1)

	if err := validate.Struct(i); err != nil {
		return apperror.ErrBadRequest.WithMessage(err.Error(), err.Error())
	}
	return nil
}

func (c *Context) Locale() string {
	if lang := c.GetString(LangKey); lang != "" {
		return lang
	}
	return "th"
}

// Claims returns the auth claims, or nil when unauthenticated.
func (c *Context) Claims() *token.Claims {
	v, ok := c.Get(UserKey)
	if !ok {
		return nil
	}
	claims, _ := v.(*token.Claims)
	return claims
}

func (c *Context) UserID() (uint, error) {
	claims := c.Claims()
	if claims == nil {
		return 0, apperror.ErrUnauthorized
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil {
		return 0, apperror.ErrUnauthorized
	}
	return uint(id), nil
}

func (c *Context) Hospital() (string, error) {
	claims := c.Claims()
	if claims == nil || claims.Hospital == "" {
		return "", apperror.ErrUnauthorized
	}
	return claims.Hospital, nil
}

func (c *Context) HospitalID() (uint, error) {
	claims := c.Claims()
	if claims == nil || claims.HospitalID == 0 {
		return 0, apperror.ErrUnauthorized
	}
	return claims.HospitalID, nil
}

func (c *Context) parsePath(i interface{}, depth int) {
	v := reflect.ValueOf(i)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	t := v.Type()
	for idx := 0; idx < t.NumField(); idx++ {
		field := v.Field(idx)
		if !field.IsValid() {
			continue
		}
		if depth < compositeFormDepth && field.Kind() == reflect.Struct && field.CanAddr() {
			c.parsePath(field.Addr().Interface(), depth+1)
		}
		if tag := t.Field(idx).Tag.Get(pathTag); tag != "" {
			setValue(field, c.Param(tag))
		}
	}
}

func setValue(field reflect.Value, value string) {
	if !field.IsValid() || !field.CanSet() || value == "" {
		return
	}
	switch field.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if n, err := strconv.ParseUint(value, 10, 64); err == nil {
			field.SetUint(n)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n, err := strconv.ParseInt(value, 10, 64); err == nil {
			field.SetInt(n)
		}
	case reflect.String:
		field.SetString(value)
	}
}
