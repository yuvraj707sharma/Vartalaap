package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type PlaygroundUser struct {
	GuestID      string    `json:"guestId"`
	Name         string    `json:"name"`
	City         string    `json:"city"`
	NativeLang   string    `json:"nativeLang"`
	TargetLang   string    `json:"targetLang"`
	UsualHour    int       `json:"usualHour"`
	GDPoints     int       `json:"gdPoints"`
	XP           int       `json:"xp"`
	AccountEmail string    `json:"accountEmail,omitempty"`
	LastSeenAt   time.Time `json:"lastSeenAt"`
}

type GDBubble struct {
	ID             string   `json:"id"`
	City           string   `json:"city"`
	Topic          string   `json:"topic"`
	HostName       string   `json:"hostName"`
	HostID         string   `json:"hostId,omitempty"`
	TargetLang     string   `json:"targetLang"`
	FlagWords      []string `json:"flagWords"`
	MaxStrikes     int      `json:"maxStrikes"`
	AIPeersEnabled bool     `json:"aiPeersEnabled"`
	ActiveSpeakers int      `json:"activeSpeakers"`
	IsSeeded       bool     `json:"isSeeded,omitempty"`
	CreatedAt      int64    `json:"createdAt"`
}

type GDBubbleTurnEntry struct {
	ID            string `json:"id"`
	BubbleID      string `json:"bubbleId"`
	Speaker       string `json:"speaker"`
	Role          string `json:"role"` // "user" | "peer" | "system"
	Gender        string `json:"gender,omitempty"`
	Text          string `json:"text"`
	PointsAwarded int    `json:"pointsAwarded,omitempty"`
	JudgeNote     string `json:"judgeNote,omitempty"`
	Flagged       bool   `json:"flagged,omitempty"`
	MatchedWord   string `json:"matchedWord,omitempty"`
	CreatedAt     int64  `json:"createdAt"`
}

type playgroundStore struct {
	mu      sync.RWMutex
	seq     int64
	users   map[string]PlaygroundUser
	bubbles map[string]GDBubble
	turns   map[string][]GDBubbleTurnEntry
	scores  map[string]map[string]int
}

var globalPlayground = newPlaygroundStore()

func newPlaygroundStore() *playgroundStore {
	s := &playgroundStore{
		users:   make(map[string]PlaygroundUser),
		bubbles: make(map[string]GDBubble),
		turns:   make(map[string][]GDBubbleTurnEntry),
		scores:  make(map[string]map[string]int),
	}
	now := time.Now()
	// Seed realistic peer presence & initial city leaders so cities never look empty on first load
	seeds := []PlaygroundUser{
		{GuestID: "seed-jpr-1", Name: "Kavya Sharma", City: "Jaipur", NativeLang: "hi-IN", TargetLang: "en-IN", UsualHour: 20, GDPoints: 245, XP: 410, LastSeenAt: now.Add(-1 * time.Minute)},
		{GuestID: "seed-jpr-2", Name: "Rohan Verma", City: "Jaipur", NativeLang: "hi-IN", TargetLang: "en-IN", UsualHour: 20, GDPoints: 190, XP: 320, LastSeenAt: now.Add(-2 * time.Minute)},
		{GuestID: "seed-jpr-3", Name: "Mehak Joshi", City: "Jaipur", NativeLang: "hi-IN", TargetLang: "en-IN", UsualHour: 21, GDPoints: 135, XP: 240, LastSeenAt: now.Add(-2 * time.Hour)},
		{GuestID: "seed-blr-1", Name: "Ananya Nair", City: "Bengaluru", NativeLang: "ml-IN", TargetLang: "en-IN", UsualHour: 21, GDPoints: 280, XP: 470, LastSeenAt: now.Add(-1 * time.Minute)},
		{GuestID: "seed-blr-2", Name: "Siddharth Rao", City: "Bengaluru", NativeLang: "kn-IN", TargetLang: "en-IN", UsualHour: 20, GDPoints: 175, XP: 310, LastSeenAt: now.Add(-40 * time.Minute)},
		{GuestID: "seed-bom-1", Name: "Kabir Mehta", City: "Mumbai", NativeLang: "mr-IN", TargetLang: "en-IN", UsualHour: 19, GDPoints: 215, XP: 360, LastSeenAt: now.Add(-2 * time.Minute)},
		{GuestID: "seed-del-1", Name: "Niharika Kapoor", City: "Delhi NCR", NativeLang: "pa-IN", TargetLang: "en-IN", UsualHour: 20, GDPoints: 260, XP: 430, LastSeenAt: now.Add(-1 * time.Minute)},
	}
	for _, u := range seeds {
		s.users[u.GuestID] = u
	}
	return s
}

func normalizeCity(city string) string {
	c := strings.TrimSpace(city)
	if c == "" {
		return "Jaipur"
	}
	return c
}

func formatISTHour(hour int) string {
	h := ((hour % 24) + 24) % 24
	suffix := "AM"
	if h >= 12 {
		suffix = "PM"
	}
	h12 := h % 12
	if h12 == 0 {
		h12 = 12
	}
	return fmt.Sprintf("%d:00 %s IST", h12, suffix)
}

func seededBubblesForCity(city, targetLang string) []GDBubble {
	c := normalizeCity(city)
	tl := strings.TrimSpace(targetLang)
	if tl == "" {
		tl = "en-IN"
	}
	slug := strings.ToLower(strings.ReplaceAll(c, " ", ""))
	nowMs := time.Now().UnixMilli()
	return []GDBubble{
		{
			ID:             fmt.Sprintf("seed-%s-chai", slug),
			City:           c,
			Topic:          fmt.Sprintf("%s Chai Tapri: Should AI replace junior coding interviews?", c),
			HostName:       "Rohan (AI Host)",
			TargetLang:     tl,
			FlagWords:      []string{"matlab", "stupid", "shut up"},
			MaxStrikes:     2,
			AIPeersEnabled: true,
			ActiveSpeakers: 3,
			IsSeeded:       true,
			CreatedAt:      nowMs - 180000,
		},
		{
			ID:             fmt.Sprintf("seed-%s-gd", slug),
			City:           c,
			Topic:          "Placement GD: Work From Office vs Remote for freshers",
			HostName:       "Kavya (AI Host)",
			TargetLang:     tl,
			FlagWords:      []string{"yaar", "bakwas", "idiot"},
			MaxStrikes:     1,
			AIPeersEnabled: true,
			ActiveSpeakers: 4,
			IsSeeded:       true,
			CreatedAt:      nowMs - 90000,
		},
	}
}

func syncUpstashPresence(u PlaygroundUser) {
	url := strings.TrimRight(os.Getenv("UPSTASH_REDIS_REST_URL"), "/")
	tok := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_TOKEN"))
	if url == "" || tok == "" || u.GuestID == "" {
		return
	}
	go func() {
		raw, _ := json.Marshal(u)
		body, _ := json.Marshal([]any{"SET", "vartalaap:user:" + u.GuestID, string(raw), "EX", 86400})
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		resp, err := httpClient.Do(req)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()
}

func (s *playgroundStore) upsertUser(u PlaygroundUser) PlaygroundUser {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u.GuestID == "" {
		u.GuestID = fmt.Sprintf("guest-%d", time.Now().UnixNano())
	}
	u.City = normalizeCity(u.City)
	if u.Name == "" {
		u.Name = "Learner"
	}
	if prev, ok := s.users[u.GuestID]; ok {
		if u.GDPoints < prev.GDPoints {
			u.GDPoints = prev.GDPoints
		}
		if u.XP < prev.XP {
			u.XP = prev.XP
		}
		if u.AccountEmail == "" {
			u.AccountEmail = prev.AccountEmail
		}
	}
	u.LastSeenAt = time.Now()
	s.users[u.GuestID] = u
	syncUpstashPresence(u)
	return u
}

func (s *playgroundStore) addGDPoints(guestID, name, city string, delta int) {
	if delta <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.TrimSpace(guestID)
	if key == "" && strings.TrimSpace(name) != "" {
		key = "name-" + strings.ToLower(strings.TrimSpace(name))
	}
	if key == "" {
		return
	}
	u, ok := s.users[key]
	if !ok {
		u = PlaygroundUser{
			GuestID:    key,
			Name:       name,
			City:       normalizeCity(city),
			NativeLang: "hi-IN",
			TargetLang: "en-IN",
			UsualHour:  20,
		}
	}
	if name != "" {
		u.Name = name
	}
	if city != "" {
		u.City = normalizeCity(city)
	}
	u.GDPoints += delta
	u.XP += delta
	u.LastSeenAt = time.Now()
	s.users[key] = u
}

func (s *playgroundStore) getPresence(city string) map[string]any {
	targetCity := normalizeCity(city)
	now := time.Now()
	cutoff := now.Add(-5 * time.Minute)

	s.mu.RLock()
	defer s.mu.RUnlock()

	onlineUsers := []map[string]any{}
	offlineCount := 0
	hourCounts := map[int]int{}

	for _, u := range s.users {
		if !strings.EqualFold(u.City, targetCity) {
			continue
		}
		hourCounts[u.UsualHour]++
		if u.LastSeenAt.After(cutoff) {
			onlineUsers = append(onlineUsers, map[string]any{
				"guestId":   u.GuestID,
				"name":      u.Name,
				"usualHour": u.UsualHour,
				"gdPoints":  u.GDPoints,
			})
		} else {
			offlineCount++
		}
	}

	// Ensure realistic lively baseline if city only has 1 visitor so far
	if len(onlineUsers) == 0 {
		onlineUsers = append(onlineUsers, map[string]any{
			"guestId":   "ai-host-1",
			"name":      "Rohan (AI Host)",
			"usualHour": 20,
			"gdPoints":  180,
		})
	}
	if offlineCount == 0 {
		offlineCount = 6
	}

	peakHour := 20
	bestCnt := -1
	for hr, cnt := range hourCounts {
		if cnt > bestCnt {
			bestCnt = cnt
			peakHour = hr
		}
	}

	return map[string]any{
		"city":          targetCity,
		"onlineCount":   len(onlineUsers),
		"offlineCount":  offlineCount,
		"peakHourLabel": formatISTHour(peakHour),
		"onlineUsers":   onlineUsers,
	}
}

func (s *playgroundStore) listBubbles(city, targetLang string) []GDBubble {
	targetCity := normalizeCity(city)
	s.mu.RLock()
	custom := make([]GDBubble, 0)
	for _, b := range s.bubbles {
		if strings.EqualFold(b.City, targetCity) {
			custom = append(custom, b)
		}
	}
	s.mu.RUnlock()

	sort.Slice(custom, func(i, j int) bool {
		return custom[i].CreatedAt > custom[j].CreatedAt
	})
	seeded := seededBubblesForCity(targetCity, targetLang)
	return append(custom, seeded...)
}

func (s *playgroundStore) createBubble(b GDBubble) GDBubble {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.ID == "" {
		b.ID = fmt.Sprintf("bubble-%d", time.Now().UnixMilli())
	}
	b.City = normalizeCity(b.City)
	if strings.TrimSpace(b.Topic) == "" {
		b.Topic = b.City + " Open Discussion"
	}
	if strings.TrimSpace(b.HostName) == "" {
		b.HostName = "Host"
	}
	if strings.TrimSpace(b.TargetLang) == "" {
		b.TargetLang = "en-IN"
	}
	if b.MaxStrikes <= 0 {
		b.MaxStrikes = 2
	}
	if b.ActiveSpeakers <= 0 {
		b.ActiveSpeakers = 1
	}
	b.CreatedAt = time.Now().UnixMilli()
	s.bubbles[b.ID] = b
	return b
}

func (s *playgroundStore) appendTurn(entry GDBubbleTurnEntry) {
	if entry.BubbleID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.ID == "" {
		seq := atomic.AddInt64(&s.seq, 1)
		entry.ID = fmt.Sprintf("turn-%d-%d", time.Now().UnixMilli(), seq)
	}
	if entry.CreatedAt == 0 {
		entry.CreatedAt = time.Now().UnixMilli()
	}
	list := append(s.turns[entry.BubbleID], entry)
	if len(list) > 50 {
		list = list[len(list)-50:]
	}
	s.turns[entry.BubbleID] = list
	if entry.Speaker != "" && entry.PointsAwarded > 0 && !entry.Flagged {
		if s.scores[entry.BubbleID] == nil {
			s.scores[entry.BubbleID] = make(map[string]int)
		}
		s.scores[entry.BubbleID][entry.Speaker] += entry.PointsAwarded
	}
}

func (s *playgroundStore) getBubbleTurns(bubbleID string) ([]GDBubbleTurnEntry, map[string]int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := append([]GDBubbleTurnEntry(nil), s.turns[bubbleID]...)
	scoresCopy := make(map[string]int)
	for k, v := range s.scores[bubbleID] {
		scoresCopy[k] = v
	}
	return list, scoresCopy
}

func (s *playgroundStore) getLeaderboard(city, scope string) []PlaygroundUser {
	targetCity := normalizeCity(city)
	s.mu.RLock()
	defer s.mu.RUnlock()

	leaders := make([]PlaygroundUser, 0, len(s.users))
	for _, u := range s.users {
		if scope != "global" && !strings.EqualFold(u.City, targetCity) {
			continue
		}
		leaders = append(leaders, u)
	}
	sort.Slice(leaders, func(i, j int) bool {
		if leaders[i].GDPoints != leaders[j].GDPoints {
			return leaders[i].GDPoints > leaders[j].GDPoints
		}
		return leaders[i].XP > leaders[j].XP
	})
	if len(leaders) > 10 {
		leaders = leaders[:10]
	}
	return leaders
}

func handlePlaygroundPresence(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		city := r.URL.Query().Get("city")
		writeJSON(w, http.StatusOK, globalPlayground.getPresence(city))
		return
	}
	if r.Method == http.MethodPost {
		var u PlaygroundUser
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&u); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid presence payload"})
			return
		}
		saved := globalPlayground.upsertUser(u)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":   true,
			"user": saved,
		})
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func handlePlaygroundBubbles(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		city := r.URL.Query().Get("city")
		targetLang := r.URL.Query().Get("targetLang")
		writeJSON(w, http.StatusOK, map[string]any{
			"city":    normalizeCity(city),
			"bubbles": globalPlayground.listBubbles(city, targetLang),
		})
		return
	}
	if r.Method == http.MethodPost {
		var b GDBubble
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&b); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid bubble payload"})
			return
		}
		created := globalPlayground.createBubble(b)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"bubble": created,
		})
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func handlePlaygroundBubbleTurns(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		bubbleID := strings.TrimSpace(r.URL.Query().Get("bubbleId"))
		turns, scores := globalPlayground.getBubbleTurns(bubbleID)
		writeJSON(w, http.StatusOK, map[string]any{
			"bubbleId": bubbleID,
			"turns":    turns,
			"scores":   scores,
		})
		return
	}
	if r.Method == http.MethodPost {
		var entry GDBubbleTurnEntry
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&entry); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid turn payload"})
			return
		}
		globalPlayground.appendTurn(entry)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func handlePlaygroundLeaderboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	city := r.URL.Query().Get("city")
	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "city"
	}
	leaders := globalPlayground.getLeaderboard(city, scope)
	writeJSON(w, http.StatusOK, map[string]any{
		"city":    normalizeCity(city),
		"scope":   scope,
		"leaders": leaders,
	})
}
