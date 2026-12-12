package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dispatch-server/internal/auth"
	"dispatch-server/internal/models"
	"dispatch-server/internal/repository"
)

func seedAssistantTestShifts(t *testing.T, repo *repository.MemoryDispatchRepository, date string) {
	t.Helper()
	shifts := []*models.DispatchShift{
		{
			ID:                "DS-" + date + "-R001-AM",
			DispatchDate:      date,
			RouteNo:           "R001",
			ShiftType:         "AM",
			DriverID:          "EMP-DRV-1",
			DriverName:        "Alice Driver",
			UnitNumber:        "101",
			FirstStopTime:     "07:15",
			IsDriverCheckedIn: true,
			Health:            models.HealthGreen,
		},
		{
			ID:            "DS-" + date + "-R001-PM",
			DispatchDate:  date,
			RouteNo:       "R001",
			ShiftType:     "PM",
			DriverID:      "EMP-DRV-1",
			DriverName:    "Alice Driver",
			AttendantID:   "EMP-ATT-1",
			AttendantName: "Bob Helper",
			UnitNumber:    "101",
			FirstStopTime: "15:00",
			Health:        models.HealthYellow,
		},
		{
			ID:            "DS-" + date + "-R002-AM",
			DispatchDate:  date,
			RouteNo:       "R002",
			ShiftType:     "AM",
			DriverID:      "",
			DriverName:    "",
			UnitNumber:    "202",
			FirstStopTime: "07:30",
			Health:        models.HealthRed,
		},
		{
			ID:            "DS-" + date + "-R003-MD",
			DispatchDate:  date,
			RouteNo:       "R003",
			ShiftType:     "Midday",
			DriverID:      "EMP-DRV-2",
			DriverName:    "Charlie Driver",
			UnitNumber:    "303",
			FirstStopTime: "11:45",
			Health:        models.HealthGreen,
		},
	}

	for _, s := range shifts {
		repo.AddShift(s)
	}
}

func withAuthUser(req *http.Request, user *auth.AuthUser) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), auth.UserContextKey, user))
}

func TestAssistantGetTodayShifts_DispatcherFleetScope(t *testing.T) {
	repo := repository.NewMemoryDispatchRepository()
	targetDate := "2026-12-12"
	seedAssistantTestShifts(t, repo, targetDate)

	h := NewAssistantHandler(repo, nil)
	h.nowFunc = func() time.Time {
		loc, _ := time.LoadLocation("America/Toronto")
		return time.Date(2026, 12, 12, 8, 0, 0, 0, loc)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/assistant/shifts/today", nil)
	req = withAuthUser(req, &auth.AuthUser{
		UID:        "u-disp",
		Email:      "disp@example.com",
		Role:       "dispatcher",
		EmployeeID: "EMP-DISP-1",
	})
	rec := httptest.NewRecorder()

	h.GetTodayShifts(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp AssistantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Summary == nil {
		t.Fatal("expected non-nil summary")
	}
	if resp.Summary.Scope != "fleet" {
		t.Errorf("expected fleet scope, got %q", resp.Summary.Scope)
	}
	if resp.Summary.Total != 4 || resp.Summary.AMCount != 2 || resp.Summary.PMCount != 1 || resp.Summary.MiddayCount != 1 {
		t.Errorf("unexpected shift counts: %+v", resp.Summary)
	}
	if resp.Summary.UnassignedCount != 1 || resp.Summary.CheckedInCount != 1 || resp.Summary.RedCount != 1 {
		t.Errorf("unexpected operational counts: %+v", resp.Summary)
	}
	if !strings.Contains(resp.Reply, "4 shifts today") || !strings.Contains(resp.Reply, "1 shift is unassigned") {
		t.Errorf("unexpected English reply: %q", resp.Reply)
	}
}

func TestAssistantGetTodayShifts_FrenchFleetScope(t *testing.T) {
	repo := repository.NewMemoryDispatchRepository()
	targetDate := "2026-12-12"
	seedAssistantTestShifts(t, repo, targetDate)

	h := NewAssistantHandler(repo, nil)
	h.nowFunc = func() time.Time {
		loc, _ := time.LoadLocation("America/Toronto")
		return time.Date(2026, 12, 12, 8, 0, 0, 0, loc)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/assistant/shifts/today?lang=fr", nil)
	req = withAuthUser(req, &auth.AuthUser{
		UID:  "u-admin",
		Role: "admin",
	})
	rec := httptest.NewRecorder()

	h.GetTodayShifts(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp AssistantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Lang != "fr" {
		t.Errorf("expected fr lang, got %q", resp.Lang)
	}
	if !strings.Contains(resp.Reply, "4 quarts de travail aujourd'hui") {
		t.Errorf("unexpected French reply: %q", resp.Reply)
	}
}

func TestAssistantGetTodayShifts_DriverPersonalScopeOnly(t *testing.T) {
	repo := repository.NewMemoryDispatchRepository()
	targetDate := "2026-12-12"
	seedAssistantTestShifts(t, repo, targetDate)

	h := NewAssistantHandler(repo, nil)
	h.nowFunc = func() time.Time {
		loc, _ := time.LoadLocation("America/Toronto")
		return time.Date(2026, 12, 12, 8, 0, 0, 0, loc)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/assistant/shifts/today", nil)
	req = withAuthUser(req, &auth.AuthUser{
		UID:        "u-drv-1",
		Role:       "driver",
		EmployeeID: "EMP-DRV-1",
		FullName:   "Alice Driver",
	})
	rec := httptest.NewRecorder()

	h.GetTodayShifts(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp AssistantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Summary == nil || resp.Summary.Scope != "personal" {
		t.Fatalf("expected personal scope, got %+v", resp.Summary)
	}
	if resp.Summary.Total != 2 || len(resp.Summary.Shifts) != 2 {
		t.Fatalf("expected 2 personal shifts for driver, got %+v", resp.Summary)
	}
	if strings.Contains(resp.Reply, "R002") || strings.Contains(resp.Reply, "R003") {
		t.Errorf("driver reply leaked other routes: %q", resp.Reply)
	}
	if !strings.Contains(resp.Reply, "You have 2 shifts today") || !strings.Contains(resp.Reply, "R001") {
		t.Errorf("unexpected driver reply: %q", resp.Reply)
	}
}

func TestAssistantGetTodayShifts_AttendantPersonalScope(t *testing.T) {
	repo := repository.NewMemoryDispatchRepository()
	targetDate := "2026-12-12"
	seedAssistantTestShifts(t, repo, targetDate)

	h := NewAssistantHandler(repo, nil)
	h.nowFunc = func() time.Time {
		loc, _ := time.LoadLocation("America/Toronto")
		return time.Date(2026, 12, 12, 8, 0, 0, 0, loc)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/assistant/shifts/today", nil)
	req = withAuthUser(req, &auth.AuthUser{
		UID:        "u-att-1",
		Role:       "helper",
		EmployeeID: "EMP-ATT-1",
		FullName:   "Bob Helper",
	})
	rec := httptest.NewRecorder()

	h.GetTodayShifts(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp AssistantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Summary == nil || resp.Summary.Total != 1 || resp.Summary.Shifts[0].RoleOnShift != "attendant" {
		t.Fatalf("expected 1 attendant shift, got %+v", resp.Summary)
	}
}

func TestAssistantGetTodayShifts_UnauthorizedRoleForbidden(t *testing.T) {
	repo := repository.NewMemoryDispatchRepository()
	h := NewAssistantHandler(repo, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/assistant/shifts/today", nil)
	req = withAuthUser(req, &auth.AuthUser{
		UID:  "u-guest",
		Role: "guest",
	})
	rec := httptest.NewRecorder()

	h.GetTodayShifts(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for guest role, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAssistantChat_FastPathAndDriverIsolation(t *testing.T) {
	repo := repository.NewMemoryDispatchRepository()
	seedAssistantTestShifts(t, repo, "2026-12-12")
	seedAssistantTestShifts(t, repo, "2026-12-13")

	h := NewAssistantHandler(repo, nil)
	h.nowFunc = func() time.Time {
		loc, _ := time.LoadLocation("America/Toronto")
		return time.Date(2026, 12, 12, 8, 0, 0, 0, loc)
	}

	// 1. Dispatcher asking "How many shifts tomorrow?"
	body := bytes.NewBufferString(`{"text":"How many shifts tomorrow?"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/assistant/chat", body)
	req = withAuthUser(req, &auth.AuthUser{UID: "u-disp", Role: "dispatcher"})
	rec := httptest.NewRecorder()

	h.Chat(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp AssistantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Date != "2026-12-13" || resp.Source != "direct" || resp.Summary == nil || resp.Summary.Total != 4 {
		t.Errorf("unexpected tomorrow fast-path response: %+v", resp)
	}

	// 2. Driver asking a fleet-wide question must still be isolated to personal scope
	body2 := bytes.NewBufferString(`{"text":"Show me all unassigned shifts across the fleet"}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/assistant/chat", body2)
	req2 = withAuthUser(req2, &auth.AuthUser{
		UID:        "u-drv-1",
		Role:       "driver",
		EmployeeID: "EMP-DRV-1",
	})
	rec2 := httptest.NewRecorder()

	h.Chat(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec2.Code, rec2.Body.String())
	}
	var resp2 AssistantResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp2.Summary == nil || resp2.Summary.Scope != "personal" || resp2.Summary.Total != 2 {
		t.Errorf("expected personal-scoped summary for driver, got %+v", resp2)
	}
}
