package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dispatch-server/internal/models"
	"dispatch-server/internal/repository"
)

func TestLeavePolicyMatchAndAIJudgeSafetyValves(t *testing.T) {
	var mode atomic.Value
	mode.Store("exempt")

	mockOllama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch mode.Load().(string) {
		case "exempt":
			_, _ = w.Write([]byte(`{"model":"qwen3.5:2b","message":{"role":"assistant","content":"{\"is_exception_granted\":true,\"exception_category\":\"medical_appointment\",\"requires_proof_document\":true,\"confidence\":0.94,\"reasoning\":\"Dental surgery follow-up qualifies as a medical appointment exemption.\"}"}}`))
		case "low_conf":
			_, _ = w.Write([]byte(`{"model":"qwen3.5:2b","message":{"role":"assistant","content":"{\"is_exception_granted\":true,\"exception_category\":\"unclear\",\"requires_proof_document\":false,\"confidence\":0.62,\"reasoning\":\"Reason is too vague to verify.\"}"}}`))
		case "soft_reject":
			_, _ = w.Write([]byte(`{"model":"qwen3.5:2b","message":{"role":"assistant","content":"{\"is_exception_granted\":false,\"exception_category\":\"none\",\"requires_proof_document\":false,\"confidence\":0.95,\"reasoning\":\"Personal vacation is not an allowed exemption during February staffing shortage.\"}"}}`))
		case "error":
			http.Error(w, "upstream failure", http.StatusInternalServerError)
		}
	}))
	defer mockOllama.Close()

	t.Setenv("OLLAMA_BASE_URL", mockOllama.URL)
	t.Setenv("OLLAMA_MODEL", "qwen3.5:2b")

	dispatchRepo := repository.NewMemoryDispatchRepository()
	empRepo := repository.NewMemoryEmployeeRepository()
	routeRepo := repository.NewMemoryRouteRepository()
	concierge := NewOfficeConciergeService(dispatchRepo, empRepo, routeRepo)

	_, err := dispatchRepo.SaveLeavePolicy(context.Background(), &models.LeavePolicy{
		PolicyName:      "2026 Feb Staffing Shortage",
		StartDate:       "2026-02-01",
		EndDate:         "2026-02-28",
		ApplyToRole:     "ALL",
		RulePrompt:      "No time off in February except jury duty, medical/dental appointments, emergency, or bereavement.",
		ActionOnDefault: "BLOCK_OR_ESCALATE",
		RequireProof:    true,
		Priority:        10,
		Enabled:         true,
	}, "admin-1", "Admin")
	if err != nil {
		t.Fatalf("failed to seed leave policy: %v", err)
	}

	t.Run("ExemptWithProof_AutoRequestsDocumentAnd24hDeadline", func(t *testing.T) {
		mode.Store("exempt")
		rec, err := dispatchRepo.CreateTimeOffRequest(context.Background(), &models.CreateTimeOffRequestPayload{
			EmployeeID:   "drv-feb-1",
			EmployeeName: "Driver One",
			LeaveType:    models.LeaveTypeSickLeave,
			StartDate:    "2026-02-10",
			EndDate:      "2026-02-10",
			ShiftType:    "ALL",
			Comments:     "root canal at dentist",
		})
		if err != nil {
			t.Fatalf("create request failed: %v", err)
		}
		j := concierge.ApplyLeavePolicyJudgmentToRequest(context.Background(), rec)
		if j == nil || j.RecommendedAction != "PROCEED_WITH_COVER_SEARCH" || !j.IsExceptionGranted {
			t.Fatalf("expected PROCEED_WITH_COVER_SEARCH, got %+v", j)
		}
		if !rec.ProofRequired || rec.ProofStatus != "pending_upload" || rec.ProofDeadline == nil {
			t.Fatalf("expected proofRequired + pending_upload + deadline, got %+v", rec)
		}
		msgs := concierge.GetEmployeeMessages("drv-feb-1")
		if len(msgs) == 0 || !strings.Contains(msgs[len(msgs)-1].Text, "Supporting Document Required") {
			t.Fatalf("expected auto-sent proof request chat message, got %+v", msgs)
		}
	})

	t.Run("LowConfidence_EscalatesToOnHold", func(t *testing.T) {
		mode.Store("low_conf")
		rec, _ := dispatchRepo.CreateTimeOffRequest(context.Background(), &models.CreateTimeOffRequestPayload{
			EmployeeID:   "drv-feb-2",
			EmployeeName: "Driver Two",
			LeaveType:    models.LeaveTypePersonalDays,
			StartDate:    "2026-02-12",
			EndDate:      "2026-02-12",
			ShiftType:    "ALL",
			Comments:     "personal urgent matter",
		})
		j := concierge.ApplyLeavePolicyJudgmentToRequest(context.Background(), rec)
		if j == nil || j.RecommendedAction != "ESCALATE_TO_HUMAN" {
			t.Fatalf("expected ESCALATE_TO_HUMAN, got %+v", j)
		}
		if rec.Status != models.TimeOffStatusOnHold {
			t.Fatalf("expected status on_hold, got %s", rec.Status)
		}
	})

	t.Run("NonExempt_SoftRejectDraftOnHold", func(t *testing.T) {
		mode.Store("soft_reject")
		rec, _ := dispatchRepo.CreateTimeOffRequest(context.Background(), &models.CreateTimeOffRequestPayload{
			EmployeeID:   "drv-feb-3",
			EmployeeName: "Driver Three",
			LeaveType:    models.LeaveTypeVacation,
			StartDate:    "2026-02-14",
			EndDate:      "2026-02-15",
			ShiftType:    "ALL",
			Comments:     "Hawaii family vacation",
		})
		j := concierge.ApplyLeavePolicyJudgmentToRequest(context.Background(), rec)
		if j == nil || j.RecommendedAction != "SOFT_REJECT_DRAFT" {
			t.Fatalf("expected SOFT_REJECT_DRAFT, got %+v", j)
		}
		if rec.Status != models.TimeOffStatusOnHold {
			t.Fatalf("expected soft-reject to place request on_hold, got %s", rec.Status)
		}
	})

	t.Run("OllamaError_EscalatesAndLogsSystemError", func(t *testing.T) {
		mode.Store("error")
		rec, _ := dispatchRepo.CreateTimeOffRequest(context.Background(), &models.CreateTimeOffRequestPayload{
			EmployeeID:   "drv-feb-4",
			EmployeeName: "Driver Four",
			LeaveType:    models.LeaveTypeSickLeave,
			StartDate:    "2026-02-18",
			EndDate:      "2026-02-18",
			ShiftType:    "ALL",
			Comments:     "court summons",
		})
		j := concierge.ApplyLeavePolicyJudgmentToRequest(context.Background(), rec)
		if j == nil || j.RecommendedAction != "ESCALATE_TO_HUMAN" || rec.Status != models.TimeOffStatusOnHold {
			t.Fatalf("expected error fallback to ESCALATE_TO_HUMAN + on_hold, got %+v (%s)", j, rec.Status)
		}
		errLogs, _ := dispatchRepo.ListClientOperationErrors(context.Background(), 10, "leave_policy_judge")
		if len(errLogs) == 0 {
			t.Fatalf("expected leave_policy_judge error to be logged in error_logs")
		}
	})

	t.Run("OverdueProof24h_EscalatesToOnHold", func(t *testing.T) {
		past := time.Now().UTC().Add(-2 * time.Hour)
		rec, _ := dispatchRepo.CreateTimeOffRequest(context.Background(), &models.CreateTimeOffRequestPayload{
			EmployeeID:   "drv-feb-5",
			EmployeeName: "Driver Five",
			LeaveType:    models.LeaveTypeSickLeave,
			StartDate:    "2026-02-20",
			EndDate:      "2026-02-20",
			ShiftType:    "ALL",
			Comments:     "dentist appointment",
		})
		rec.ProofRequired = true
		rec.ProofStatus = "pending_upload"
		rec.ProofDeadline = &past
		_, _ = dispatchRepo.SaveTimeOffRequest(context.Background(), rec)

		count, err := concierge.RunPreApprovedAutoFinalizationSweep(context.Background(), time.Now().UTC())
		if err != nil || count < 1 {
			t.Fatalf("expected overdue proof sweep to escalate >=1 request, got count=%d err=%v", count, err)
		}
		updated, _ := dispatchRepo.GetTimeOffRequestByID(context.Background(), rec.ID)
		if updated.ProofStatus != "overdue" || updated.Status != models.TimeOffStatusOnHold {
			t.Fatalf("expected proofStatus=overdue and status=on_hold, got %s / %s", updated.ProofStatus, updated.Status)
		}
	})
}
