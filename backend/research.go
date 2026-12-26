package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type TopicBriefRequest struct {
	SceneID    string `json:"sceneId"`
	Topic      string `json:"topic"`
	NativeLang string `json:"nativeLang,omitempty"`
	TargetLang string `json:"targetLang,omitempty"`
}

type TopicBriefResponse struct {
	Topic         string   `json:"topic"`
	LiveContext   string   `json:"liveContext"`
	Bullets       []string `json:"bullets"`
	OpeningLine   string   `json:"openingLine"`
	SuggestedHook string   `json:"suggestedHook"`
	Goal          string   `json:"goal"`
	SpeakerName   string   `json:"speakerName"`
	SpeakerGender string   `json:"speakerGender"`
	SpeakerRole   string   `json:"speakerRole"`
	Engine        string   `json:"engine"`
	LatencyMs     int64    `json:"latencyMs"`
}

type rssFeed struct {
	Channel struct {
		Items []struct {
			Title   string `xml:"title"`
			PubDate string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func fetchWikipediaContext(ctx context.Context, topic string) []string {
	cleaned := strings.TrimSpace(topic)
	if cleaned == "" {
		return nil
	}
	searchURL := "https://en.wikipedia.org/w/api.php?action=opensearch&search=" +
		url.QueryEscape(cleaned) + "&limit=2&namespace=0&format=json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "VartalaapSkillGym/2.0 (educational-voice-app)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	resp.Body.Close()

	var opensearch []json.RawMessage
	if err := json.Unmarshal(raw, &opensearch); err != nil || len(opensearch) < 2 {
		return nil
	}
	var titles []string
	if err := json.Unmarshal(opensearch[1], &titles); err != nil || len(titles) == 0 {
		return nil
	}

	title := strings.ReplaceAll(strings.TrimSpace(titles[0]), " ", "_")
	sumURL := "https://en.wikipedia.org/api/rest_v1/page/summary/" + url.PathEscape(title)
	sReq, err := http.NewRequestWithContext(ctx, http.MethodGet, sumURL, nil)
	if err != nil {
		return nil
	}
	sReq.Header.Set("User-Agent", "VartalaapSkillGym/2.0 (educational-voice-app)")
	sResp, err := httpClient.Do(sReq)
	if err != nil {
		return nil
	}
	sRaw, _ := io.ReadAll(io.LimitReader(sResp.Body, 256*1024))
	sResp.Body.Close()

	var summary struct {
		Title   string `json:"title"`
		Extract string `json:"extract"`
	}
	if err := json.Unmarshal(sRaw, &summary); err != nil || strings.TrimSpace(summary.Extract) == "" {
		return nil
	}
	extract := strings.TrimSpace(summary.Extract)
	if len(extract) > 360 {
		extract = extract[:360] + "..."
	}
	return []string{fmt.Sprintf("Background (%s): %s", summary.Title, extract)}
}

func fetchGoogleNewsContext(ctx context.Context, topic string) []string {
	cleaned := strings.TrimSpace(topic)
	if cleaned == "" {
		return nil
	}
	rssURL := "https://news.google.com/rss/search?q=" + url.QueryEscape(cleaned) + "&hl=en-IN&gl=IN&ceid=IN:en"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rssURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "VartalaapSkillGym/2.0 (educational-voice-app)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	resp.Body.Close()

	var feed rssFeed
	if err := xml.Unmarshal(raw, &feed); err != nil || len(feed.Channel.Items) == 0 {
		return nil
	}
	var out []string
	for i, item := range feed.Channel.Items {
		if i >= 3 {
			break
		}
		t := strings.TrimSpace(item.Title)
		if t != "" {
			out = append(out, "Recent News: "+t)
		}
	}
	return out
}

func gatherLiveTopicBullets(parent context.Context, topic string) ([]string, string) {
	ctx, cancel := context.WithTimeout(parent, 2500*time.Millisecond)
	defer cancel()

	var (
		wg         sync.WaitGroup
		wikiLines  []string
		newsLines  []string
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		wikiLines = fetchWikipediaContext(ctx, topic)
	}()
	go func() {
		defer wg.Done()
		newsLines = fetchGoogleNewsContext(ctx, topic)
	}()
	wg.Wait()

	bullets := make([]string, 0, len(wikiLines)+len(newsLines))
	bullets = append(bullets, wikiLines...)
	bullets = append(bullets, newsLines...)
	joined := strings.Join(bullets, "\n")
	if len(joined) > 950 {
		joined = joined[:950]
	}
	return bullets, joined
}

func handleTopicBrief(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	start := time.Now()
	var reqData TopicBriefRequest
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid topic request"})
		return
	}

	topic := strings.TrimSpace(reqData.Topic)
	if topic == "" {
		switch reqData.SceneID {
		case "debate":
			topic = "Should AI tutors be allowed inside every classroom?"
		case "learn_skill":
			topic = "How UPI works behind the scenes"
		default:
			topic = "Building confidence to speak in real life"
		}
	}

	nativeSpec := resolveCoachLanguage(reqData.NativeLang)
	targetSpec := resolveLanguage(reqData.TargetLang, "en-IN")
	bullets, liveContext := gatherLiveTopicBullets(r.Context(), topic)

	// Default first speaker metadata per module
	speakerName, speakerGender, speakerRole := "Aarav", "female", "moderator"
	switch reqData.SceneID {
	case "debate":
		speakerName, speakerGender, speakerRole = "Ananya · Moderator", "female", "moderator"
	case "public_speaking":
		speakerName, speakerGender, speakerRole = "Ishita · Stage Host", "female", "moderator"
	case "learn_skill":
		speakerName, speakerGender, speakerRole = "Golu · Kid Tutor", "female", "desi_tutor"
	}

	key := sarvamKey()
	if key == "" {
		opening, hook, goal := fallbackTopicBrief(reqData.SceneID, topic, nativeSpec, targetSpec)
		writeJSON(w, http.StatusOK, TopicBriefResponse{
			Topic:         topic,
			LiveContext:   liveContext,
			Bullets:       bullets,
			OpeningLine:   opening,
			SuggestedHook: hook,
			Goal:          goal,
			SpeakerName:   speakerName,
			SpeakerGender: speakerGender,
			SpeakerRole:   speakerRole,
			Engine:        "local",
			LatencyMs:     time.Since(start).Milliseconds(),
		})
		return
	}

	const briefCost = 5
	if !checkSarvamBudget(w, r, briefCost) {
		return
	}

	var rolePrompt string
	switch reqData.SceneID {
	case "debate":
		rolePrompt = fmt.Sprintf(
			`You are %s kicking off a lively multi-turn debate in %s (use %s script) on the topic %q. Ground your opening in these real-world facts if relevant: %q. Ask the learner for their opening stand in 1-2 crisp, inviting sentences. Also provide a 1-sentence suggestedHook in %s they could start with, and a short 6-10 word goal.`,
			speakerName, targetSpec.Name, targetSpec.Name, topic, liveContext, targetSpec.Name,
		)
	case "learn_skill":
		rolePrompt = fmt.Sprintf(
			`You are %s, a super fun Indian kid-to-kid ELI5 buddy teaching %q to a friend in %s (writing %s words in native script, weaving key %s terms cleanly). Use these real facts if helpful: %q. Start with a warm playful 2-sentence hook using a desi analogy (like Aloo ke Parathe, Chole Bhature, Chai Tapri, or Gully Cricket) and ask what part they want to explore first! Also provide a short suggestedHook in %s and a 6-10 word goal.`,
			speakerName, topic, nativeSpec.Name, nativeSpec.Name, targetSpec.Name, liveContext, nativeSpec.Name,
		)
	default:
		rolePrompt = fmt.Sprintf(
			`You are %s welcoming a speaker onto the Public Speaking Stage to talk about %q in %s (use %s script). Real-world context: %q. Welcome them warmly in 1-2 energetic sentences and invite their opening pitch. Also provide a crisp 1-sentence suggestedHook in %s and a 6-10 word goal.`,
			speakerName, topic, targetSpec.Name, targetSpec.Name, liveContext, targetSpec.Name,
		)
	}

	sys := rolePrompt + "\nReturn ONLY valid JSON: {\"openingLine\":\"...\",\"suggestedHook\":\"...\",\"goal\":\"...\"}"
	raw, err := callSarvamChat(key, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": "Topic: " + topic},
	}, 260)

	opening, hook, goal := fallbackTopicBrief(reqData.SceneID, topic, nativeSpec, targetSpec)
	engine := "sarvam"
	if err == nil {
		var parsed struct {
			OpeningLine   string `json:"openingLine"`
			SuggestedHook string `json:"suggestedHook"`
			Goal          string `json:"goal"`
		}
		if json.Unmarshal([]byte(extractJSONObject(raw)), &parsed) == nil {
			if strings.TrimSpace(parsed.OpeningLine) != "" {
				opening = strings.TrimSpace(parsed.OpeningLine)
			}
			if strings.TrimSpace(parsed.SuggestedHook) != "" {
				hook = strings.TrimSpace(parsed.SuggestedHook)
			}
			if strings.TrimSpace(parsed.Goal) != "" {
				goal = strings.TrimSpace(parsed.Goal)
			}
		}
		debitSarvamBudget(w, r, briefCost)
	} else {
		engine = "local"
	}

	writeJSON(w, http.StatusOK, TopicBriefResponse{
		Topic:         topic,
		LiveContext:   liveContext,
		Bullets:       bullets,
		OpeningLine:   opening,
		SuggestedHook: hook,
		Goal:          goal,
		SpeakerName:   speakerName,
		SpeakerGender: speakerGender,
		SpeakerRole:   speakerRole,
		Engine:        engine,
		LatencyMs:     time.Since(start).Milliseconds(),
	})
}

func fallbackTopicBrief(sceneID, topic string, nativeSpec, targetSpec coachLanguageSpec) (opening, hook, goal string) {
	switch sceneID {
	case "debate":
		return fmt.Sprintf("Welcome to the Debate Arena! Tonight's topic is %q. Are you speaking for or against the motion? Give us your opening point in %s.", topic, targetSpec.Name),
			fmt.Sprintf("I firmly believe that %s matters because...", topic),
			fmt.Sprintf("Debate cleanly in %s: %s", targetSpec.Name, topic)
	case "learn_skill":
		return fmt.Sprintf("Hey! Think of %q like a busy Gully Cricket match or making hot Aloo Parathas at home—every piece has a simple job! Ready for step 1, or tell me what you already know about it?", topic),
			"Start from the basics like a school tiffin example!",
			fmt.Sprintf("Master %s step by step", topic)
	default:
		return fmt.Sprintf("Mic check! The audience is ready to hear you speak on %q in %s. Take a breath and share your opening hook!", topic, targetSpec.Name),
			fmt.Sprintf("Have you ever wondered why %s affects all of us?", topic),
			fmt.Sprintf("Speak clearly in %s: %s", targetSpec.Name, topic)
	}
}
