package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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

type playgroundSnapshot struct {
	Users   map[string]PlaygroundUser    `json:"users"`
	Bubbles map[string]GDBubble          `json:"bubbles"`
	Turns   map[string][]GDBubbleTurnEntry `json:"turns"`
	Scores  map[string]map[string]int    `json:"scores"`
}

type playgroundStore struct {
	mu           sync.RWMutex
	seq          int64
	lastSyncUnix int64
	users        map[string]PlaygroundUser
	bubbles      map[string]GDBubble
	turns        map[string][]GDBubbleTurnEntry
	scores       map[string]map[string]int
}

const upstashPlaygroundKey = "vartalaap:playground:v1"

var globalPlayground = newPlaygroundStore()

func playgroundStateFilePath() string {
	if p := strings.TrimSpace(os.Getenv("PLAYGROUND_STATE_FILE")); p != "" {
		return p
	}
	return filepath.Join(os.TempDir(), "vartalaap_playground_state.json")
}

func newPlaygroundStore() *playgroundStore {
	s := &playgroundStore{
		users:   make(map[string]PlaygroundUser),
		bubbles: make(map[string]GDBubble),
		turns:   make(map[string][]GDBubbleTurnEntry),
		scores:  make(map[string]map[string]int),
	}
	if flag.Lookup("test.v") == nil {
		s.loadSnapshot()
	}
	return s
}

func (s *playgroundStore) exportSnapshotLocked() playgroundSnapshot {
	return playgroundSnapshot{
		Users:   s.users,
		Bubbles: s.bubbles,
		Turns:   s.turns,
		Scores:  s.scores,
	}
}

func (s *playgroundStore) applySnapshotLocked(snap playgroundSnapshot) {
	if snap.Users != nil {
		for k, v := range snap.Users {
			if prev, ok := s.users[k]; !ok || v.LastSeenAt.After(prev.LastSeenAt) || v.GDPoints > prev.GDPoints {
				s.users[k] = v
			}
		}
	}
	if snap.Bubbles != nil {
		for k, v := range snap.Bubbles {
			if _, ok := s.bubbles[k]; !ok {
				s.bubbles[k] = v
			}
		}
	}
	if snap.Turns != nil {
		for k, v := range snap.Turns {
			if len(v) > len(s.turns[k]) {
				s.turns[k] = v
			}
		}
	}
	if snap.Scores != nil {
		for k, v := range snap.Scores {
			if s.scores[k] == nil {
				s.scores[k] = make(map[string]int)
			}
			for speaker, pts := range v {
				if pts > s.scores[k][speaker] {
					s.scores[k][speaker] = pts
				}
			}
		}
	}
}

func upstashCredentials() (string, string) {
	return strings.TrimRight(os.Getenv("UPSTASH_REDIS_REST_URL"), "/"), strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_TOKEN"))
}

func (s *playgroundStore) loadSnapshot() {
	// 1. Load local JSON snapshot if running on a single persistent host (localhost / VPS / Moto C Plus)
	if raw, err := os.ReadFile(playgroundStateFilePath()); err == nil && len(raw) > 2 {
		var snap playgroundSnapshot
		if json.Unmarshal(raw, &snap) == nil {
			s.mu.Lock()
			s.applySnapshotLocked(snap)
			s.mu.Unlock()
		}
	}
	// 2. Pull shared Upstash Redis snapshot if configured
	s.pullUpstashIfConfigured(true)
}

func (s *playgroundStore) pullUpstashIfConfigured(force bool) {
	if flag.Lookup("test.v") != nil {
		return
	}
	url, tok := upstashCredentials()
	if url == "" || tok == "" {
		return
	}
	now := time.Now().Unix()
	last := atomic.LoadInt64(&s.lastSyncUnix)
	if !force && now-last < 3 {
		return
	}
	atomic.StoreInt64(&s.lastSyncUnix, now)

	body, _ := json.Marshal([]any{"GET", upstashPlaygroundKey})
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 {
		return
	}
	var out struct {
		Result string `json:"result"`
	}
	if json.Unmarshal(raw, &out) == nil && out.Result != "" {
		var snap playgroundSnapshot
		if json.Unmarshal([]byte(out.Result), &snap) == nil {
			s.mu.Lock()
			s.applySnapshotLocked(snap)
			s.mu.Unlock()
		}
	}
}

func (s *playgroundStore) persistSnapshot() {
	if flag.Lookup("test.v") != nil {
		return
	}
	s.mu.RLock()
	raw, err := json.Marshal(s.exportSnapshotLocked())
	s.mu.RUnlock()
	if err != nil {
		return
	}

	_ = os.WriteFile(playgroundStateFilePath(), raw, 0600)

	url, tok := upstashCredentials()
	if url == "" || tok == "" {
		return
	}
	go func(payloadBytes []byte) {
		body, _ := json.Marshal([]any{"SET", upstashPlaygroundKey, string(payloadBytes), "EX", 604800})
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
	}(raw)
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

func (s *playgroundStore) upsertUser(u PlaygroundUser) PlaygroundUser {
	s.mu.Lock()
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
	s.mu.Unlock()

	s.persistSnapshot()
	return u
}

func (s *playgroundStore) addGDPoints(guestID, name, city string, delta int) {
	if delta <= 0 {
		return
	}
	s.mu.Lock()
	key := strings.TrimSpace(guestID)
	if key == "" && strings.TrimSpace(name) != "" {
		key = "name-" + strings.ToLower(strings.TrimSpace(name))
	}
	if key == "" {
		s.mu.Unlock()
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
	s.mu.Unlock()

	s.persistSnapshot()
}

func (s *playgroundStore) getPresence(city string) map[string]any {
	s.pullUpstashIfConfigured(false)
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

	peakHour := 20
	bestCnt := 0
	for hr, cnt := range hourCounts {
		if cnt > bestCnt {
			bestCnt = cnt
			peakHour = hr
		}
	}
	peakLabel := "No peak yet"
	if bestCnt > 0 {
		peakLabel = formatISTHour(peakHour)
	}

	return map[string]any{
		"city":          targetCity,
		"onlineCount":   len(onlineUsers),
		"offlineCount":  offlineCount,
		"peakHourLabel": peakLabel,
		"onlineUsers":   onlineUsers,
	}
}

func (s *playgroundStore) listBubbles(city, targetLang string) []GDBubble {
	s.pullUpstashIfConfigured(false)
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
	return custom
}

func (s *playgroundStore) createBubble(b GDBubble) GDBubble {
	s.mu.Lock()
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
	s.mu.Unlock()

	s.persistSnapshot()
	return b
}

func (s *playgroundStore) appendTurn(entry GDBubbleTurnEntry) {
	if entry.BubbleID == "" {
		return
	}
	s.mu.Lock()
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
	s.mu.Unlock()

	s.persistSnapshot()
}

func (s *playgroundStore) getBubbleTurns(bubbleID string) ([]GDBubbleTurnEntry, map[string]int) {
	s.pullUpstashIfConfigured(false)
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
	s.pullUpstashIfConfigured(false)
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
