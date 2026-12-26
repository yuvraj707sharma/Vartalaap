package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestUserTwentyRupeeBudgetCapAndCookieTamper(t *testing.T) {
	t.Setenv("SARVAM_API_KEY", "test_dummy_key_for_budget_unit_test")
	os.Unsetenv("USER_BUDGET_PAISE")

	budgetMu.Lock()
	ipLedger = make(map[string]budgetEntry)
	globalLedger = budgetEntry{}
	budgetMu.Unlock()

	if limit := userBudgetLimitPaise(); limit != 2000 {
		t.Fatalf("expected 2000 paise (Rs 20.00) default limit, got %d", limit)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/turn", nil)
	req.RemoteAddr = "203.0.113.10:54321"
	rec := httptest.NewRecorder()

	// Spending ₹18.50 (1850 paise) succeeds and issues signed quota cookie.
	if !checkSarvamBudget(rec, req, 150) {
		t.Fatalf("expected first 150p check to pass")
	}
	debitSarvamBudget(rec, req, 1850)

	var cookieHeader string
	for _, c := range rec.Result().Cookies() {
		if c.Name == quotaCookieName {
			cookieHeader = c.String()
		}
	}
	if cookieHeader == "" {
		t.Fatalf("expected %s cookie to be set", quotaCookieName)
	}

	// Same IP + another 210 paise (total 2060p > 2000p) must return 429 quota_exceeded.
	req2 := httptest.NewRequest(http.MethodPost, "/api/doc-parse", nil)
	req2.RemoteAddr = "203.0.113.10:54322"
	rec2 := httptest.NewRecorder()
	if checkSarvamBudget(rec2, req2, 210) {
		t.Fatalf("expected 2060p spend to fail ₹20.00 cap")
	}
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected HTTP 429, got %d", rec2.Code)
	}
	var errPayload map[string]any
	if err := json.Unmarshal(rec2.Body.Bytes(), &errPayload); err != nil {
		t.Fatalf("invalid 429 json: %v", err)
	}
	if errPayload["code"] != "quota_exceeded" {
		t.Fatalf("expected code=quota_exceeded, got %v", errPayload["code"])
	}

	// Cookie carried to a brand-new IP (simulating mobile IP switch / serverless cold start) also enforces ₹20.00 cap.
	req3 := httptest.NewRequest(http.MethodPost, "/api/tts", nil)
	req3.RemoteAddr = "198.51.100.99:4000"
	req3.Header.Set("Cookie", cookieHeader)
	rec3 := httptest.NewRecorder()
	if checkSarvamBudget(rec3, req3, 210) {
		t.Fatalf("expected HMAC quota cookie on new IP to enforce ₹20.00 cap")
	}
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected HTTP 429 across IP switch, got %d", rec3.Code)
	}

	// Tampered cookie is rejected and falls back cleanly without panicking.
	if _, _, ok := verifyQuotaCookie("0.9999999999.deadbeefdeadbeefdeadbeef", 1); ok {
		t.Fatalf("tampered quota cookie should not verify")
	}
}
