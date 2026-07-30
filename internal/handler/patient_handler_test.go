package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agnos/hospital-middleware/internal/handler"
	"github.com/agnos/hospital-middleware/internal/middleware"
	"github.com/agnos/hospital-middleware/internal/model"
	"github.com/agnos/hospital-middleware/internal/repository"
	"github.com/agnos/hospital-middleware/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setupPatientRouter creates a full router with staff and patient handlers for testing.
func setupPatientRouter(db *gorm.DB) (*gin.Engine, *service.StaffService) {
	gin.SetMode(gin.TestMode)

	staffRepo := repository.NewStaffRepository(db)
	patientRepo := repository.NewPatientRepository(db)
	staffService := service.NewStaffService(staffRepo, testJWTSecret)
	patientService := service.NewPatientService(patientRepo, nil)
	patientHandler := handler.NewPatientHandler(patientService)

	r := gin.New()

	// Staff routes for creating users and logging in
	staffHandler := handler.NewStaffHandler(staffService)
	r.POST("/staff/create", staffHandler.Create)
	r.POST("/staff/login", staffHandler.Login)

	// Patient routes with auth middleware
	patientGroup := r.Group("/patient")
	patientGroup.Use(middleware.AuthMiddleware(testJWTSecret))
	{
		patientGroup.GET("/search", patientHandler.Search)
	}

	return r, staffService
}

// createStaffAndLogin is a helper that creates a staff member and returns their JWT token.
func createStaffAndLogin(t *testing.T, r *gin.Engine, username, password, hospital string) string {
	// Create staff
	createBody := model.StaffCreateRequest{
		Username: username,
		Password: password,
		Hospital: hospital,
	}
	jsonBody, _ := json.Marshal(createBody)
	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	// Login
	loginBody := model.StaffLoginRequest{
		Username: username,
		Password: password,
	}
	jsonBody, _ = json.Marshal(loginBody)
	req = httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var resp model.StaffLoginResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp.Token
}

// seedPatients inserts test patients into the database.
func seedPatients(t *testing.T, db *gorm.DB) {
	patients := []model.Patient{
		{
			ID:          uuid.New(),
			FirstNameTH: "สมชาย",
			LastNameTH:  "ใจดี",
			FirstNameEN: "Somchai",
			LastNameEN:  "Jaidee",
			NationalID:  "1234567890123",
			PassportID:  "AA1234567",
			DateOfBirth: "1990-01-15",
			PatientHN:   "HN001",
			PhoneNumber: "0812345678",
			Email:       "somchai@example.com",
			Gender:      "M",
			Hospital:    "hospital-a",
		},
		{
			ID:          uuid.New(),
			FirstNameTH: "สมหญิง",
			LastNameTH:  "รักดี",
			FirstNameEN: "Somying",
			LastNameEN:  "Rakdee",
			NationalID:  "9876543210987",
			PassportID:  "BB9876543",
			DateOfBirth: "1985-06-20",
			PatientHN:   "HN002",
			PhoneNumber: "0898765432",
			Email:       "somying@example.com",
			Gender:      "F",
			Hospital:    "hospital-a",
		},
		{
			ID:          uuid.New(),
			FirstNameTH: "วิชัย",
			LastNameTH:  "มั่งมี",
			FirstNameEN: "Wichai",
			LastNameEN:  "Mangmee",
			NationalID:  "1111111111111",
			DateOfBirth: "1995-03-10",
			PatientHN:   "HN003",
			PhoneNumber: "0855555555",
			Email:       "wichai@example.com",
			Gender:      "M",
			Hospital:    "hospital-b",
		},
	}

	for _, p := range patients {
		err := db.Create(&p).Error
		require.NoError(t, err)
	}
}

// --- Patient Search Tests ---

func TestPatientSearch_WithValidToken(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	token := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=1234567890123", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp["patients"], 1)
	assert.Equal(t, "Somchai", resp["patients"][0].FirstNameEN)
}

func TestPatientSearch_WithoutToken(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=1234567890123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPatientSearch_WithInvalidToken(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=1234567890123", nil)
	req.Header.Set("Authorization", "Bearer invalid-token-here")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPatientSearch_HospitalScopeIsolation(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	// Staff from hospital-a should NOT see hospital-b patients
	tokenA := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=1111111111111", nil)
	req.Header.Set("Authorization", "Bearer "+tokenA)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	// Should return empty because patient 1111111111111 belongs to hospital-b
	assert.Len(t, resp["patients"], 0)
}

func TestPatientSearch_HospitalBCanSeeOwnPatients(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	// Staff from hospital-b should see hospital-b patients
	tokenB := createStaffAndLogin(t, r, "nurse_b", "password123", "hospital-b")

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=1111111111111", nil)
	req.Header.Set("Authorization", "Bearer "+tokenB)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp["patients"], 1)
	assert.Equal(t, "Wichai", resp["patients"][0].FirstNameEN)
}

func TestPatientSearch_NoMatchingCriteria(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	token := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=0000000000000", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp["patients"], 0)
}

func TestPatientSearch_AllPatientsInHospital(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	token := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	// Search with no criteria should return all patients in hospital-a
	req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	// hospital-a has 2 patients
	assert.Len(t, resp["patients"], 2)
}

func TestPatientSearch_ByEmail(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	token := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	req := httptest.NewRequest(http.MethodGet, "/patient/search?email=somying@example.com", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp["patients"], 1)
	assert.Equal(t, "Somying", resp["patients"][0].FirstNameEN)
}

func TestPatientSearch_ByName(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	token := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	req := httptest.NewRequest(http.MethodGet, "/patient/search?first_name=Somchai", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string][]model.PatientSearchResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp["patients"], 1)
	assert.Equal(t, "1234567890123", resp["patients"][0].NationalID)
}

func TestPatientSearch_MalformedAuthHeader(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
	req.Header.Set("Authorization", "NotBearer some-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPatientSearch_InvalidNationalID(t *testing.T) {
	db := setupTestDB(t)
	r, _ := setupPatientRouter(db)
	seedPatients(t, db)

	token := createStaffAndLogin(t, r, "nurse_a", "password123", "hospital-a")

	// Search with an invalid national_id (less than 13 digits)
	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=123", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	
	// Search with non-numeric national_id
	req2 := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=abcdefghijklm", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)
}
