package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"dispatch-server/internal/auth"
	"dispatch-server/internal/models"
	"dispatch-server/internal/repository"
	"dispatch-server/internal/services"
)

// AssistantHandler serves voice assistant and mobile shortcut endpoints
// (iOS Siri Shortcuts, Android HTTP Shortcuts / MacroDroid / Tasker).
type AssistantHandler struct {
	dispatchRepo repository.DispatchRepository
	aiService    *services.AIService
	nowFunc      func() time.Time
}

// NewAssistantHandler creates a new AssistantHandler.
func NewAssistantHandler(dispatchRepo repository.DispatchRepository, aiService *services.AIService) *AssistantHandler {
	return &AssistantHandler{
		dispatchRepo: dispatchRepo,
		aiService:    aiService,
		nowFunc:      time.Now,
	}
}

// AssistantShiftItem is a compact representation of a shift for personal voice summaries.
type AssistantShiftItem struct {
	ID            string `json:"id"`
	RouteNo       string `json:"routeNo"`
	ShiftType     string `json:"shiftType"`
	FirstStopTime string `json:"firstStopTime,omitempty"`
	UnitNumber    string `json:"unitNumber,omitempty"`
	RoleOnShift   string `json:"roleOnShift"`
	CheckedIn     bool   `json:"checkedIn"`
	Health        string `json:"health,omitempty"`
}

// AssistantShiftSummary contains structured counts alongside the TTS-ready reply.
type AssistantShiftSummary struct {
	Date            string               `json:"date"`
	Scope           string               `json:"scope"` // "fleet" or "personal"
	Role            string               `json:"role"`
	Total           int                  `json:"total"`
	AMCount         int                  `json:"amCount"`
	MiddayCount     int                  `json:"middayCount"`
	PMCount         int                  `json:"pmCount"`
	OtherCount      int                  `json:"otherCount,omitempty"`
	UnassignedCount int                  `json:"unassignedCount,omitempty"`
	CheckedInCount  int                  `json:"checkedInCount"`
	RedCount        int                  `json:"redCount,omitempty"`
	YellowCount     int                  `json:"yellowCount,omitempty"`
	GreenCount      int                  `json:"greenCount,omitempty"`
	Shifts          []AssistantShiftItem `json:"shifts,omitempty"`
}

// AssistantResponse is returned by both structured and chat voice endpoints.
// Top-level "reply" matches the Siri Shortcuts / Android HTTP Shortcuts contract.
type AssistantResponse struct {
	Reply   string                 `json:"reply"`
	Summary *AssistantShiftSummary `json:"summary,omitempty"`
	Source  string                 `json:"source"` // "direct" or "ai"
	Lang    string                 `json:"lang"`
	Date    string                 `json:"date"`
}

// AssistantChatRequest accepts spoken or typed queries from Siri / Android shortcuts.
type AssistantChatRequest struct {
	Text    string `json:"text"`
	Message string `json:"message"`
	Date    string `json:"date,omitempty"`
	Lang    string `json:"lang,omitempty"`
	Scope   string `json:"scope,omitempty"`
}

var (
	dateISOShortRegex   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	markdownLinkRegex   = regexp.MustCompile(`\[([^\]]+)\]\([^\)]+\)`)
	markdownSymbolRegex = regexp.MustCompile("[*_`#~>]+")
	multiSpaceRegex     = regexp.MustCompile(`[ \t]{2,}`)
	multiNewlineRegex   = regexp.MustCompile(`\n{2,}`)
)

func (h *AssistantHandler) operationalNow() time.Time {
	now := time.Now()
	if h.nowFunc != nil {
		now = h.nowFunc()
	}
	loc, err := time.LoadLocation("America/Toronto")
	if err == nil {
		return now.In(loc)
	}
	return now
}

func resolveAssistantLang(explicitLang string, r *http.Request) string {
	l := strings.ToLower(strings.TrimSpace(explicitLang))
	if strings.HasPrefix(l, "fr") {
		return "fr"
	}
	if strings.HasPrefix(l, "en") {
		return "en"
	}
	if r != nil {
		accept := strings.ToLower(r.Header.Get("Accept-Language"))
		if strings.HasPrefix(accept, "fr") {
			return "fr"
		}
	}
	return "en"
}

func (h *AssistantHandler) resolveTargetDate(explicitDate string, spokenText string) (string, string) {
	now := h.operationalNow()
	clean := strings.TrimSpace(explicitDate)
	if dateISOShortRegex.MatchString(clean) {
		return clean, "date"
	}

	lower := strings.ToLower(spokenText)
	if strings.Contains(lower, "tomorrow") || strings.Contains(lower, "demain") {
		return now.AddDate(0, 0, 1).Format("2006-01-02"), "tomorrow"
	}
	if strings.Contains(lower, "yesterday") || strings.Contains(lower, "hier") {
		return now.AddDate(0, 0, -1).Format("2006-01-02"), "yesterday"
	}
	return now.Format("2006-01-02"), "today"
}

// GetTodayShifts handles GET /api/assistant/shifts/today and GET /api/assistant/shifts.
// It returns a permission-scoped, TTS-ready spoken summary and structured counts with zero AI latency.
func (h *AssistantHandler) GetTodayShifts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	user := auth.GetUser(r.Context())
	if user == nil {
		http.Error(w, `{"error":"authentication required","reply":"Authentication is required to access dispatch shifts."}`, http.StatusUnauthorized)
		return
	}

	lang := resolveAssistantLang(r.URL.Query().Get("lang"), r)
	targetDate, dayKind := h.resolveTargetDate(r.URL.Query().Get("date"), "")
	requestedScope := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("scope")))

	resp, statusCode, errMsg := h.buildShiftSummaryResponse(r.Context(), user, targetDate, dayKind, lang, requestedScope)
	if statusCode != http.StatusOK {
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": errMsg,
			"reply": resp.Reply,
		})
		return
	}

	_ = json.NewEncoder(w).Encode(resp)
}

// Chat handles POST /api/assistant/chat for Siri Shortcuts and Android voice triggers.
// Shift-count queries take a fast deterministic path; broader operational queries use AI Copilot with RBAC.
func (h *AssistantHandler) Chat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	user := auth.GetUser(r.Context())
	if user == nil {
		http.Error(w, `{"error":"authentication required","reply":"Authentication is required to use the voice assistant."}`, http.StatusUnauthorized)
		return
	}

	var req AssistantChatRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	spoken := strings.TrimSpace(req.Text)
	if spoken == "" {
		spoken = strings.TrimSpace(req.Message)
	}

	lang := resolveAssistantLang(req.Lang, r)
	if req.Lang == "" && looksFrench(spoken) {
		lang = "fr"
	}

	targetDate, dayKind := h.resolveTargetDate(req.Date, spoken)
	requestedScope := strings.ToLower(strings.TrimSpace(req.Scope))
	if requestedScope == "" && asksForPersonalScope(spoken) {
		requestedScope = "mine"
	}

	// Fast path: empty prompt or shift-count/schedule question executes deterministically without AI quota cost.
	if spoken == "" || isShiftCountIntent(spoken) {
		resp, statusCode, errMsg := h.buildShiftSummaryResponse(r.Context(), user, targetDate, dayKind, lang, requestedScope)
		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": errMsg,
				"reply": resp.Reply,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	// Crew members (driver/helper) without fleet dispatch view permission are strictly scoped to their own shifts.
	canViewFleet := services.CanViewDispatch(user.Role, user.PagePermissions)
	if !canViewFleet {
		normRole := services.NormalizeRole(user.Role)
		if normRole == "driver" || normRole == "helper" {
			resp, statusCode, errMsg := h.buildShiftSummaryResponse(r.Context(), user, targetDate, dayKind, lang, "mine")
			if statusCode != http.StatusOK {
				w.WriteHeader(statusCode)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": errMsg,
					"reply": resp.Reply,
				})
				return
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		reply := "You do not have permission to query dispatch operations."
		if lang == "fr" {
			reply = "Vous n'avez pas l'autorisation de consulter les opérations de régulation."
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "forbidden: insufficient permissions",
			"reply": reply,
		})
		return
	}

	if h.aiService == nil {
		resp, statusCode, errMsg := h.buildShiftSummaryResponse(r.Context(), user, targetDate, dayKind, lang, requestedScope)
		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": errMsg,
				"reply": resp.Reply,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	operatorName := user.Email
	if operatorName == "" {
		operatorName = user.FullName
	}
	if operatorName == "" {
		operatorName = "Dispatcher"
	}
	operatorID := user.UID
	if user.EmployeeID != "" {
		operatorID = user.EmployeeID
	}

	aiReq := &models.AIChatRequest{
		Message:         spoken,
		Date:            targetDate,
		OperatorName:    operatorName,
		OperatorID:      operatorID,
		UserRole:        user.Role,
		PagePermissions: user.PagePermissions,
		Lang:            lang,
	}

	aiResp, err := h.aiService.ProcessChat(r.Context(), aiReq)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		reply := "Sorry, I could not process that request right now."
		if lang == "fr" {
			reply = "Désolé, je n'ai pas pu traiter votre demande pour le moment."
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "ai request failed",
			"reply": reply,
		})
		return
	}

	_ = json.NewEncoder(w).Encode(AssistantResponse{
		Reply:  sanitizeForSpeech(aiResp.Reply),
		Source: "ai",
		Lang:   lang,
		Date:   targetDate,
	})
}

func (h *AssistantHandler) buildShiftSummaryResponse(
	ctx context.Context,
	user *auth.AuthUser,
	targetDate string,
	dayKind string,
	lang string,
	requestedScope string,
) (AssistantResponse, int, string) {
	normRole := services.NormalizeRole(user.Role)
	canViewFleet := services.CanViewDispatch(user.Role, user.PagePermissions)
	isCrewRole := normRole == "driver" || normRole == "helper"

	if !canViewFleet && !isCrewRole {
		reply := "You do not have permission to view dispatch shifts."
		if lang == "fr" {
			reply = "Vous n'avez pas l'autorisation de consulter les quarts de travail."
		}
		return AssistantResponse{Reply: reply, Source: "direct", Lang: lang, Date: targetDate}, http.StatusForbidden, "forbidden: insufficient permissions"
	}

	if h.dispatchRepo == nil {
		reply := "Dispatch data service is currently unavailable."
		if lang == "fr" {
			reply = "Le service de données de régulation est temporairement indisponible."
		}
		return AssistantResponse{Reply: reply, Source: "direct", Lang: lang, Date: targetDate}, http.StatusServiceUnavailable, "dispatch repository unavailable"
	}

	allShifts, err := h.dispatchRepo.ListShifts(ctx, targetDate, repository.DispatchFilter{})
	if err != nil {
		reply := "Failed to retrieve shifts right now. Please try again."
		if lang == "fr" {
			reply = "Impossible de récupérer les quarts pour le moment. Veuillez réessayer."
		}
		return AssistantResponse{Reply: reply, Source: "direct", Lang: lang, Date: targetDate}, http.StatusInternalServerError, "failed to list shifts"
	}

	usePersonalScope := !canViewFleet || requestedScope == "mine" || requestedScope == "personal"

	if usePersonalScope {
		summary := buildPersonalShiftSummary(allShifts, user, targetDate, normRole)
		reply := formatPersonalShiftReply(summary, dayKind, lang)
		return AssistantResponse{
			Reply:   reply,
			Summary: summary,
			Source:  "direct",
			Lang:    lang,
			Date:    targetDate,
		}, http.StatusOK, ""
	}

	summary := buildFleetShiftSummary(allShifts, targetDate, normRole)
	reply := formatFleetShiftReply(summary, dayKind, lang)
	return AssistantResponse{
		Reply:   reply,
		Summary: summary,
		Source:  "direct",
		Lang:    lang,
		Date:    targetDate,
	}, http.StatusOK, ""
}

func buildFleetShiftSummary(shifts []*models.DispatchShift, targetDate string, normRole string) *AssistantShiftSummary {
	summary := &AssistantShiftSummary{
		Date:  targetDate,
		Scope: "fleet",
		Role:  normRole,
	}

	for _, s := range shifts {
		if s == nil {
			continue
		}
		summary.Total++
		switch strings.ToUpper(strings.TrimSpace(s.ShiftType)) {
		case "AM":
			summary.AMCount++
		case "PM":
			summary.PMCount++
		case "MIDDAY", "NOON", "MD":
			summary.MiddayCount++
		default:
			summary.OtherCount++
		}

		if strings.TrimSpace(s.DriverID) == "" && strings.TrimSpace(s.DriverName) == "" {
			summary.UnassignedCount++
		}
		if s.IsDriverCheckedIn {
			summary.CheckedInCount++
		}

		switch s.Health {
		case models.HealthRed:
			summary.RedCount++
		case models.HealthYellow:
			summary.YellowCount++
		case models.HealthGreen:
			summary.GreenCount++
		}
	}

	return summary
}

func buildPersonalShiftSummary(shifts []*models.DispatchShift, user *auth.AuthUser, targetDate string, normRole string) *AssistantShiftSummary {
	summary := &AssistantShiftSummary{
		Date:  targetDate,
		Scope: "personal",
		Role:  normRole,
	}

	empID := strings.TrimSpace(user.EmployeeID)
	fullName := strings.TrimSpace(user.FullName)

	var matched []AssistantShiftItem
	for _, s := range shifts {
		if s == nil {
			continue
		}

		roleOnShift := ""
		checkedIn := false
		if empID != "" {
			switch {
			case strings.EqualFold(strings.TrimSpace(s.DriverID), empID):
				roleOnShift = "driver"
				checkedIn = s.IsDriverCheckedIn
			case strings.EqualFold(strings.TrimSpace(s.AttendantID), empID):
				roleOnShift = "attendant"
				checkedIn = s.IsAttendantCheckedIn
			case strings.EqualFold(strings.TrimSpace(s.NurseID), empID):
				roleOnShift = "nurse"
			}
		} else if fullName != "" {
			switch {
			case strings.EqualFold(strings.TrimSpace(s.DriverName), fullName):
				roleOnShift = "driver"
				checkedIn = s.IsDriverCheckedIn
			case strings.EqualFold(strings.TrimSpace(s.AttendantName), fullName):
				roleOnShift = "attendant"
				checkedIn = s.IsAttendantCheckedIn
			case strings.EqualFold(strings.TrimSpace(s.NurseName), fullName):
				roleOnShift = "nurse"
			}
		}

		if roleOnShift == "" {
			continue
		}

		summary.Total++
		switch strings.ToUpper(strings.TrimSpace(s.ShiftType)) {
		case "AM":
			summary.AMCount++
		case "PM":
			summary.PMCount++
		case "MIDDAY", "NOON", "MD":
			summary.MiddayCount++
		default:
			summary.OtherCount++
		}
		if checkedIn {
			summary.CheckedInCount++
		}

		matched = append(matched, AssistantShiftItem{
			ID:            s.ID,
			RouteNo:       s.RouteNo,
			ShiftType:     s.ShiftType,
			FirstStopTime: s.FirstStopTime,
			UnitNumber:    s.UnitNumber,
			RoleOnShift:   roleOnShift,
			CheckedIn:     checkedIn,
			Health:        string(s.Health),
		})
	}

	sort.Slice(matched, func(i, j int) bool {
		if matched[i].FirstStopTime != matched[j].FirstStopTime {
			return matched[i].FirstStopTime < matched[j].FirstStopTime
		}
		return matched[i].RouteNo < matched[j].RouteNo
	})

	summary.Shifts = matched
	return summary
}

func formatDayLabel(targetDate string, dayKind string, lang string) string {
	if lang == "fr" {
		switch dayKind {
		case "today":
			return "aujourd'hui"
		case "tomorrow":
			return "demain"
		case "yesterday":
			return "hier"
		default:
			return "le " + targetDate
		}
	}
	switch dayKind {
	case "today":
		return "today"
	case "tomorrow":
		return "tomorrow"
	case "yesterday":
		return "yesterday"
	default:
		return "on " + targetDate
	}
}

func formatFleetShiftReply(s *AssistantShiftSummary, dayKind string, lang string) string {
	dayLabel := formatDayLabel(s.Date, dayKind, lang)

	if lang == "fr" {
		if s.Total == 0 {
			return fmt.Sprintf("Il n'y a aucun quart de travail planifié %s (%s).", dayLabel, s.Date)
		}
		parts := []string{}
		if s.AMCount > 0 {
			parts = append(parts, fmt.Sprintf("%d AM", s.AMCount))
		}
		if s.MiddayCount > 0 {
			parts = append(parts, fmt.Sprintf("%d midi", s.MiddayCount))
		}
		if s.PMCount > 0 {
			parts = append(parts, fmt.Sprintf("%d PM", s.PMCount))
		}
		if s.OtherCount > 0 {
			parts = append(parts, fmt.Sprintf("%d autres", s.OtherCount))
		}
		breakdown := ""
		if len(parts) > 0 {
			breakdown = " : " + strings.Join(parts, ", ")
		}
		msg := fmt.Sprintf("Il y a %d quarts de travail %s%s.", s.Total, dayLabel, breakdown)
		if s.UnassignedCount > 0 {
			msg += fmt.Sprintf(" %d quarts ne sont pas assignés.", s.UnassignedCount)
		} else {
			msg += " Tous les quarts ont un chauffeur assigné."
		}
		if s.CheckedInCount > 0 {
			msg += fmt.Sprintf(" %d chauffeurs ont pointé leur arrivée.", s.CheckedInCount)
		}
		if s.RedCount > 0 {
			msg += fmt.Sprintf(" %d quarts sont en alerte rouge.", s.RedCount)
		}
		return msg
	}

	if s.Total == 0 {
		return fmt.Sprintf("There are no dispatch shifts scheduled %s (%s).", dayLabel, s.Date)
	}
	parts := []string{}
	if s.AMCount > 0 {
		parts = append(parts, fmt.Sprintf("%d AM", s.AMCount))
	}
	if s.MiddayCount > 0 {
		parts = append(parts, fmt.Sprintf("%d Midday", s.MiddayCount))
	}
	if s.PMCount > 0 {
		parts = append(parts, fmt.Sprintf("%d PM", s.PMCount))
	}
	if s.OtherCount > 0 {
		parts = append(parts, fmt.Sprintf("%d other", s.OtherCount))
	}
	breakdown := ""
	if len(parts) > 0 {
		breakdown = ": " + strings.Join(parts, ", ")
	}
	shiftWord := "shifts"
	if s.Total == 1 {
		shiftWord = "shift"
	}
	msg := fmt.Sprintf("There are %d %s %s%s.", s.Total, shiftWord, dayLabel, breakdown)
	if s.Total == 1 {
		msg = fmt.Sprintf("There is 1 shift %s%s.", dayLabel, breakdown)
	}
	if s.UnassignedCount > 0 {
		if s.UnassignedCount == 1 {
			msg += " 1 shift is unassigned."
		} else {
			msg += fmt.Sprintf(" %d shifts are unassigned.", s.UnassignedCount)
		}
	} else {
		msg += " All shifts have a driver assigned."
	}
	if s.CheckedInCount > 0 {
		if s.CheckedInCount == 1 {
			msg += " 1 driver has checked in."
		} else {
			msg += fmt.Sprintf(" %d drivers have checked in.", s.CheckedInCount)
		}
	}
	if s.RedCount > 0 {
		if s.RedCount == 1 {
			msg += " 1 shift has a red alert."
		} else {
			msg += fmt.Sprintf(" %d shifts have red alerts.", s.RedCount)
		}
	}
	return msg
}

func formatPersonalShiftReply(s *AssistantShiftSummary, dayKind string, lang string) string {
	dayLabel := formatDayLabel(s.Date, dayKind, lang)

	if lang == "fr" {
		if s.Total == 0 {
			return fmt.Sprintf("Vous n'avez aucun quart de travail assigné %s (%s).", dayLabel, s.Date)
		}
		header := fmt.Sprintf("Vous avez %d quarts de travail %s : ", s.Total, dayLabel)
		if s.Total == 1 {
			header = fmt.Sprintf("Vous avez 1 quart de travail %s : ", dayLabel)
		}
		limit := len(s.Shifts)
		if limit > 4 {
			limit = 4
		}
		items := make([]string, 0, limit)
		for i := 0; i < limit; i++ {
			sh := s.Shifts[i]
			desc := fmt.Sprintf("%s route %s", sh.ShiftType, sh.RouteNo)
			if sh.FirstStopTime != "" {
				desc += " à " + sh.FirstStopTime
			}
			if sh.UnitNumber != "" {
				desc += ", unité " + sh.UnitNumber
			}
			items = append(items, desc)
		}
		msg := header + strings.Join(items, " ; ")
		if len(s.Shifts) > limit {
			msg += fmt.Sprintf(" ; et %d autres", len(s.Shifts)-limit)
		}
		return msg + "."
	}

	if s.Total == 0 {
		return fmt.Sprintf("You have no shifts assigned %s (%s).", dayLabel, s.Date)
	}
	header := fmt.Sprintf("You have %d shifts %s: ", s.Total, dayLabel)
	if s.Total == 1 {
		header = fmt.Sprintf("You have 1 shift %s: ", dayLabel)
	}
	limit := len(s.Shifts)
	if limit > 4 {
		limit = 4
	}
	items := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		sh := s.Shifts[i]
		desc := fmt.Sprintf("%s route %s", sh.ShiftType, sh.RouteNo)
		if sh.FirstStopTime != "" {
			desc += " at " + sh.FirstStopTime
		}
		if sh.UnitNumber != "" {
			desc += ", unit " + sh.UnitNumber
		}
		items = append(items, desc)
	}
	msg := header + strings.Join(items, "; ")
	if len(s.Shifts) > limit {
		msg += fmt.Sprintf("; and %d more", len(s.Shifts)-limit)
	}
	return msg + "."
}

func isShiftCountIntent(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return true
	}

	// Exclude complex queries that should go to AI Copilot (e.g. assigning drivers, specific route details, payroll).
	excludeKeywords := []string{
		"assign", "reassign", "unassigned", "payroll", "salary", "wage", "expense",
		"time off", "leave", "defect", "incident", "hazard", "student", "parent",
		"assigner", "paie", "salaire", "congé", "incident", "élève",
	}
	for _, kw := range excludeKeywords {
		if strings.Contains(lower, kw) {
			return false
		}
	}

	shiftKeywords := []string{
		"shift", "shifts", "schedule", "quart", "quarts", "horaire",
	}
	hasShiftWord := false
	for _, kw := range shiftKeywords {
		if strings.Contains(lower, kw) {
			hasShiftWord = true
			break
		}
	}
	if !hasShiftWord {
		return false
	}

	countOrDayKeywords := []string{
		"how many", "count", "total", "today", "tomorrow", "yesterday", "my ",
		"combien", "aujourd", "demain", "hier", "mes ", "mon ",
	}
	for _, kw := range countOrDayKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func asksForPersonalScope(text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range []string{"my shift", "my shifts", "my schedule", "mes quarts", "mon quart", "mon horaire"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func looksFrench(text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range []string{"combien", "quart", "aujourd", "demain", "hier", "bonjour", "chauffeur", "horaire"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func sanitizeForSpeech(md string) string {
	s := markdownLinkRegex.ReplaceAllString(md, "$1")
	s = markdownSymbolRegex.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	cleanLines := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimLeft(trimmed, "-• ")
		if trimmed != "" {
			cleanLines = append(cleanLines, trimmed)
		}
	}
	joined := strings.Join(cleanLines, ". ")
	joined = strings.ReplaceAll(joined, "..", ".")
	joined = multiNewlineRegex.ReplaceAllString(joined, " ")
	joined = multiSpaceRegex.ReplaceAllString(joined, " ")
	return strings.TrimSpace(joined)
}
