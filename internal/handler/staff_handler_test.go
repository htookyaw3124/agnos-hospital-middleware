package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agnos/hospital-middleware/internal/handler"
	"github.com/agnos/hospital-middleware/internal/model"
	"github.com/agnos/hospital-middleware/internal/repository"
	"github.com/agnos/hospital-middleware/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const testJWTSecret = "test-secret-key"

// setupTestDB creates an in-memory SQLite database for testing.
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&model.Staff{}, &model.Patient{})
	require.NoError(t, err)

	return db
}

// setupStaffRouter creates a Gin router with staff handlers for testing.
func setupStaffRouter(db *gorm.DB) (*gin.Engine, *handler.StaffHandler) {
	gin.SetMode(gin.TestMode)

	staffRepo := repository.NewStaffRepository(db)
	staffService := service.NewStaffService(staffRepo, testJWTSecret)
	staffHandler := handler.NewStaffHandler(staffService)

	r := gin.New()
	r.POST("/staff/create", staffHandler.Create)
	r.POST("/staff/login", staffHandler.Login)

	return r, staffHandler
}

// --- Staff Create Tests ---

func TestCreateStaff_Success(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	body := model.StaffCreateRequest{
		Username: "nurse_a",
		Password: "securepassword123",
		Hospital: "hospital-a",
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp model.StaffCreateResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "nurse_a", resp.Username)
	assert.Equal(t, "hospital-a", resp.Hospital)
	assert.NotEmpty(t, resp.ID)
}

func TestCreateStaff_MissingUsername(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	body := map[string]string{
		"password": "securepassword123",
		"hospital": "hospital-a",
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateStaff_MissingPassword(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	body := map[string]string{
		"username": "nurse_a",
		"hospital": "hospital-a",
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateStaff_MissingHospital(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	body := map[string]string{
		"username": "nurse_a",
		"password": "securepassword123",
	}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateStaff_DuplicateUsername(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	body := model.StaffCreateRequest{
		Username: "nurse_a",
		Password: "securepassword123",
		Hospital: "hospital-a",
	}
	jsonBody, _ := json.Marshal(body)

	// Create the first staff member
	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Attempt to create a duplicate
	jsonBody, _ = json.Marshal(body)
	req = httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestCreateStaff_EmptyBody(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Staff Login Tests ---

func TestLogin_Success(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	// First, create a staff member
	createBody := model.StaffCreateRequest{
		Username: "nurse_a",
		Password: "securepassword123",
		Hospital: "hospital-a",
	}
	jsonBody, _ := json.Marshal(createBody)
	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	// Login with correct credentials
	loginBody := model.StaffLoginRequest{
		Username: "nurse_a",
		Password: "securepassword123",
	}
	jsonBody, _ = json.Marshal(loginBody)
	req = httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp model.StaffLoginResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
}

func TestLogin_WrongPassword(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	// Create a staff member
	createBody := model.StaffCreateRequest{
		Username: "nurse_a",
		Password: "securepassword123",
		Hospital: "hospital-a",
	}
	jsonBody, _ := json.Marshal(createBody)
	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	// Login with wrong password
	loginBody := model.StaffLoginRequest{
		Username: "nurse_a",
		Password: "wrongpassword",
	}
	jsonBody, _ = json.Marshal(loginBody)
	req = httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogin_NonExistentUser(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	loginBody := model.StaffLoginRequest{
		Username: "nonexistent",
		Password: "securepassword123",
	}
	jsonBody, _ := json.Marshal(loginBody)
	req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogin_MissingFields(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupStaffRouter(db)

	// Missing password
	loginBody := map[string]string{
		"username": "nurse_a",
	}
	jsonBody, _ := json.Marshal(loginBody)
	req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
