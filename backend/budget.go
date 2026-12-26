package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultUserBudgetPaise   = 2000  // ₹20.00 per user per window (~60+ live voice turns = 5 min across all 4 modules)
	defaultGlobalBudgetPaise = 90000 // ₹900.00 safety floor inside ₹1000 hackathon credit
	defaultBudgetWindowHours = 24
	quotaCookieName          = "v_quota"
)

type budgetEntry struct {
	spentPaise int
	resetAt    int64
}

type ttsCacheEntry struct {
	audio   []byte
	speaker string
	lang    string
}

var (
	budgetMu     sync.Mutex
	ipLedger     = make(map[string]budgetEntry)
	globalLedger = budgetEntry{}

	ttsCacheMu sync.RWMutex
	ttsCache   = make(map[string]ttsCacheEntry)
)

func readPositiveEnvInt(name string, fallback int) int {
	if raw := strings.TrimSpace(os.Getenv(name)); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			return v
		}
	}
	return fallback
}

func userBudgetLimitPaise() int {
	return readPositiveEnvInt("USER_BUDGET_PAISE", defaultUserBudgetPaise)
}

func globalBudgetLimitPaise() int {
	return readPositiveEnvInt("GLOBAL_BUDGET_PAISE", defaultGlobalBudgetPaise)
}

func budgetWindowSeconds() int64 {
	return int64(readPositiveEnvInt("BUDGET_WINDOW_HOURS", defaultBudgetWindowHours)) * 3600
}

func budgetHMACSecret() []byte {
	secret := strings.TrimSpace(os.Getenv("QUOTA_SECRET"))
	if secret == "" {
		secret = sarvamKey()
	}
	if secret == "" {
		secret = "vartalaap-local-dev-quota-secret"
	}
	h := sha256.Sum256([]byte("vartalaap-quota-v1:" + secret))
	return h[:]
}

func signQuotaValue(spent int, resetAt int64) string {
	payload := fmt.Sprintf("%d.%d", spent, resetAt)
	mac := hmac.New(sha256.New, budgetHMACSecret())
	_, _ = mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))[:24]
	return payload + "." + sig
}

func verifyQuotaCookie(val string, nowUnix int64) (int, int64, bool) {
	parts := strings.Split(strings.TrimSpace(val), ".")
	if len(parts) != 3 {
		return 0, 0, false
	}
	spent, err1 := strconv.Atoi(parts[0])
	resetAt, err2 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil || spent < 0 || resetAt <= nowUnix {
		return 0, 0, false
	}
	expected := signQuotaValue(spent, resetAt)
	if len(val) != len(expected) || subtle.ConstantTimeCompare([]byte(val), []byte(expected)) != 1 {
		return 0, 0, false
	}
	return spent, resetAt, true
}

func clientIPKey(r *http.Request) string {
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func pruneExpiredIPsLocked(nowUnix int64) {
	if len(ipLedger) < 2000 {
		return
	}
	for k, v := range ipLedger {
		if v.resetAt <= nowUnix {
			delete(ipLedger, k)
		}
	}
}

// snapshotUserBudget reads the maximum active spend across HMAC cookie & IP ledger.
func snapshotUserBudget(r *http.Request) (spentPaise int, resetAt int64, ipKey string) {
	nowUnix := time.Now().Unix()
	resetAt = nowUnix + budgetWindowSeconds()
	ipKey = clientIPKey(r)

	if c, err := r.Cookie(quotaCookieName); err == nil {
		if cSpent, cReset, ok := verifyQuotaCookie(c.Value, nowUnix); ok {
			spentPaise = cSpent
			resetAt = cReset
		}
	}

	budgetMu.Lock()
	defer budgetMu.Unlock()

	if entry, ok := ipLedger[ipKey]; ok && entry.resetAt > nowUnix {
		if entry.spentPaise > spentPaise {
			spentPaise = entry.spentPaise
		}
		if entry.resetAt > resetAt {
			resetAt = entry.resetAt
		}
	}

	return spentPaise, resetAt, ipKey
}

func setBudgetHeaders(w http.ResponseWriter, spentPaise int) {
	limit := userBudgetLimitPaise()
	rem := limit - spentPaise
	if rem < 0 {
		rem = 0
	}
	w.Header().Set("X-Vartalaap-Budget-Spent-INR", fmt.Sprintf("%.2f", float64(spentPaise)/100.0))
	w.Header().Set("X-Vartalaap-Budget-Limit-INR", fmt.Sprintf("%.2f", float64(limit)/100.0))
	w.Header().Set("X-Vartalaap-Budget-Remaining-INR", fmt.Sprintf("%.2f", float64(rem)/100.0))
}

func writeQuotaCookie(w http.ResponseWriter, r *http.Request, spent int, resetAt int64) {
	isHTTPS := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     quotaCookieName,
		Value:    signQuotaValue(spent, resetAt),
		Path:     "/",
		MaxAge:   int(budgetWindowSeconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS,
	})
}

func checkSarvamBudget(w http.ResponseWriter, r *http.Request, estCostPaise int) bool {
	if sarvamKey() == "" {
		return true
	}
	nowUnix := time.Now().Unix()
	userLimit := userBudgetLimitPaise()
	globalLimit := globalBudgetLimitPaise()

	spent, resetAt, _ := snapshotUserBudget(r)

	budgetMu.Lock()
	if globalLedger.resetAt <= nowUnix {
		globalLedger = budgetEntry{spentPaise: 0, resetAt: nowUnix + budgetWindowSeconds()}
	}
	globalBlocked := globalLedger.spentPaise+estCostPaise > globalLimit
	budgetMu.Unlock()

	if spent+estCostPaise > userLimit || globalBlocked {
		setBudgetHeaders(w, spent)
		writeQuotaCookie(w, r, spent, resetAt)
		msg := fmt.Sprintf("Free ₹%.2f demo limit reached for this session so credits stay safe for the live demo. Please retry tomorrow or self-host with your own Sarvam API key.", float64(userLimit)/100.0)
		if globalBlocked && spent < userLimit {
			msg = "Public demo pool paused to preserve credits for the live hackathon demo. Please check back soon or self-host with your own Sarvam API key."
		}
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error":        msg,
			"code":         "quota_exceeded",
			"spentPaise":   spent,
			"limitPaise":   userLimit,
			"spentInr":     math.Round(float64(spent)) / 100.0,
			"limitInr":     math.Round(float64(userLimit)) / 100.0,
			"remainingInr": math.Max(0, math.Round(float64(userLimit-spent))/100.0),
		})
		return false
	}

	return true
}

func debitSarvamBudget(w http.ResponseWriter, r *http.Request, actualCostPaise int) {
	if actualCostPaise <= 0 || sarvamKey() == "" {
		return
	}
	nowUnix := time.Now().Unix()
	spent, resetAt, ipKey := snapshotUserBudget(r)
	newSpent := spent + actualCostPaise

	budgetMu.Lock()
	pruneExpiredIPsLocked(nowUnix)
	ipLedger[ipKey] = budgetEntry{spentPaise: newSpent, resetAt: resetAt}
	if globalLedger.resetAt <= nowUnix {
		globalLedger = budgetEntry{spentPaise: 0, resetAt: nowUnix + budgetWindowSeconds()}
	}
	globalLedger.spentPaise += actualCostPaise
	budgetMu.Unlock()

	if w != nil {
		setBudgetHeaders(w, newSpent)
		writeQuotaCookie(w, r, newSpent, resetAt)
	}
}

// WebSocket session helpers share the same IP + global ledger without overwriting HTTP response headers mid-stream.
func wsCanSpendPaise(ipKey string, currentSessionSpent int, estCostPaise int) (bool, int) {
	if sarvamKey() == "" {
		return true, currentSessionSpent
	}
	nowUnix := time.Now().Unix()
	userLimit := userBudgetLimitPaise()
	globalLimit := globalBudgetLimitPaise()

	budgetMu.Lock()
	defer budgetMu.Unlock()

	effective := currentSessionSpent
	if entry, ok := ipLedger[ipKey]; ok && entry.resetAt > nowUnix && entry.spentPaise > effective {
		effective = entry.spentPaise
	}
	if globalLedger.resetAt <= nowUnix {
		globalLedger = budgetEntry{spentPaise: 0, resetAt: nowUnix + budgetWindowSeconds()}
	}
	if effective+estCostPaise > userLimit || globalLedger.spentPaise+estCostPaise > globalLimit {
		return false, effective
	}
	return true, effective
}

func wsDebitPaise(ipKey string, currentSessionSpent int, resetAt int64, costPaise int) int {
	if costPaise <= 0 || sarvamKey() == "" {
		return currentSessionSpent
	}
	nowUnix := time.Now().Unix()
	if resetAt <= nowUnix {
		resetAt = nowUnix + budgetWindowSeconds()
	}

	budgetMu.Lock()
	defer budgetMu.Unlock()
	pruneExpiredIPsLocked(nowUnix)

	effective := currentSessionSpent
	if entry, ok := ipLedger[ipKey]; ok && entry.resetAt > nowUnix && entry.spentPaise > effective {
		effective = entry.spentPaise
	}
	newSpent := effective + costPaise
	ipLedger[ipKey] = budgetEntry{spentPaise: newSpent, resetAt: resetAt}

	if globalLedger.resetAt <= nowUnix {
		globalLedger = budgetEntry{spentPaise: 0, resetAt: nowUnix + budgetWindowSeconds()}
	}
	globalLedger.spentPaise += costPaise
	return newSpent
}

func handleUsage(w http.ResponseWriter, r *http.Request) {
	limit := userBudgetLimitPaise()
	spent, _, _ := snapshotUserBudget(r)
	rem := limit - spent
	if rem < 0 {
		rem = 0
	}
	setBudgetHeaders(w, spent)
	writeJSON(w, http.StatusOK, map[string]any{
		"spentPaise":   spent,
		"limitPaise":   limit,
		"spentInr":     float64(spent) / 100.0,
		"limitInr":     float64(limit) / 100.0,
		"remainingInr": float64(rem) / 100.0,
	})
}

// Conservative cost estimators in paise (₹0.01) matching Sarvam API tiers.
func calcTTSCostPaise(text string) int {
	n := len([]rune(strings.TrimSpace(text)))
	if n == 0 {
		return 0
	}
	c := (n*22 + 99) / 100 // ~₹2.00/1000 chars + slight buffer -> ~0.22p/char
	if c < 4 {
		return 4
	}
	return c
}

func calcSTTCostPaise(audioBytes int) int {
	if audioBytes <= 0 {
		return 0
	}
	c := audioBytes/2500 + 3 // ₹0.49/min (~0.82p/s); conservative 4-10p per turn
	if c < 4 {
		return 4
	}
	return c
}

func calcTurnBaseCostPaise(req TurnRequest) int {
	// sarvam-prism (~2p) + sarvam-105b-conversations (~5p)
	return 7
}

func calcTranslateCostPaise(text string) int {
	n := len([]rune(strings.TrimSpace(text)))
	if n == 0 {
		return 0
	}
	c := (n*50 + 999) / 1000
	if c < 5 {
		return 5
	}
	return c
}

func getCachedTTS(cacheKey string) (ttsCacheEntry, bool) {
	ttsCacheMu.RLock()
	defer ttsCacheMu.RUnlock()
	entry, ok := ttsCache[cacheKey]
	return entry, ok
}

func putCachedTTS(cacheKey string, entry ttsCacheEntry) {
	if len(entry.audio) == 0 || len(entry.audio) > 256*1024 {
		return
	}
	ttsCacheMu.Lock()
	defer ttsCacheMu.Unlock()
	if len(ttsCache) >= 48 {
		for k := range ttsCache {
			delete(ttsCache, k)
			break
		}
	}
	ttsCache[cacheKey] = entry
}
