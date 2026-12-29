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
	UserName   string `json:"userName,omitempty"`
	NativeLang string `json:"nativeLang,omitempty"`
	TargetLang string `json:"targetLang,omitempty"`
}

type QuizQuestion struct {
	Prompt       string   `json:"prompt"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correctIndex"`
	Explanation  string   `json:"explanation"`
}

type PanelLine struct {
	Text          string `json:"text"`
	SpeakerName   string `json:"speakerName"`
	SpeakerGender string `json:"speakerGender"`
	SpeakerRole   string `json:"speakerRole"`
}

type VisualNode struct {
	Emoji    string `json:"emoji"`
	Label    string `json:"label"`
	SubLabel string `json:"subLabel"`
}

type VisualFlow struct {
	Title   string       `json:"title"`
	Caption string       `json:"caption"`
	Nodes   []VisualNode `json:"nodes"`
}

type TopicBriefResponse struct {
	Topic         string        `json:"topic"`
	LiveContext   string        `json:"liveContext"`
	Bullets       []string      `json:"bullets"`
	ThumbnailURL  string        `json:"thumbnailUrl,omitempty"`
	VisualFlow    *VisualFlow   `json:"visualFlow,omitempty"`
	OpeningLine   string        `json:"openingLine"`
	OpeningPanel  []PanelLine   `json:"openingPanel,omitempty"`
	StarterQuiz   *QuizQuestion `json:"starterQuiz,omitempty"`
	SuggestedHook string        `json:"suggestedHook"`
	Goal          string        `json:"goal"`
	SpeakerName   string        `json:"speakerName"`
	SpeakerGender string        `json:"speakerGender"`
	SpeakerRole   string        `json:"speakerRole"`
	Engine        string        `json:"engine"`
	LatencyMs     int64         `json:"latencyMs"`
}

type rssFeed struct {
	Channel struct {
		Items []struct {
			Title   string `xml:"title"`
			PubDate string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func fetchWikipediaContext(ctx context.Context, topic string) ([]string, string) {
	cleaned := strings.TrimSpace(topic)
	if cleaned == "" {
		return nil, ""
	}
	searchURL := "https://en.wikipedia.org/w/api.php?action=opensearch&search=" +
		url.QueryEscape(cleaned) + "&limit=2&namespace=0&format=json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, ""
	}
	req.Header.Set("User-Agent", "VartalaapSkillGym/2.0 (educational-voice-app)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, ""
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	resp.Body.Close()

	var opensearch []json.RawMessage
	if err := json.Unmarshal(raw, &opensearch); err != nil || len(opensearch) < 2 {
		return nil, ""
	}
	var titles []string
	if err := json.Unmarshal(opensearch[1], &titles); err != nil || len(titles) == 0 {
		return nil, ""
	}

	title := strings.ReplaceAll(strings.TrimSpace(titles[0]), " ", "_")
	sumURL := "https://en.wikipedia.org/api/rest_v1/page/summary/" + url.PathEscape(title)
	sReq, err := http.NewRequestWithContext(ctx, http.MethodGet, sumURL, nil)
	if err != nil {
		return nil, ""
	}
	sReq.Header.Set("User-Agent", "VartalaapSkillGym/2.0 (educational-voice-app)")
	sResp, err := httpClient.Do(sReq)
	if err != nil {
		return nil, ""
	}
	sRaw, _ := io.ReadAll(io.LimitReader(sResp.Body, 256*1024))
	sResp.Body.Close()

	var summary struct {
		Title     string `json:"title"`
		Extract   string `json:"extract"`
		Thumbnail struct {
			Source string `json:"source"`
		} `json:"thumbnail"`
	}
	if err := json.Unmarshal(sRaw, &summary); err != nil || strings.TrimSpace(summary.Extract) == "" {
		return nil, ""
	}
	extract := strings.TrimSpace(summary.Extract)
	if len(extract) > 360 {
		extract = extract[:360] + "..."
	}
	return []string{fmt.Sprintf("Background (%s): %s", summary.Title, extract)}, strings.TrimSpace(summary.Thumbnail.Source)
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

func gatherLiveTopicBullets(parent context.Context, topic string) ([]string, string, string) {
	ctx, cancel := context.WithTimeout(parent, 2500*time.Millisecond)
	defer cancel()

	var (
		wg        sync.WaitGroup
		wikiLines []string
		thumbURL  string
		newsLines []string
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		wikiLines, thumbURL = fetchWikipediaContext(ctx, topic)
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
	return bullets, joined, thumbURL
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
	learner := strings.TrimSpace(reqData.UserName)
	if learner == "" {
		learner = "friend"
	}
	bullets, liveContext, thumbURL := gatherLiveTopicBullets(r.Context(), topic)

	// Default first speaker metadata per module
	speakerName, speakerGender, speakerRole := "Aarav", "female", "moderator"
	switch reqData.SceneID {
	case "debate":
		speakerName, speakerGender, speakerRole = "Ananya · Moderator", "female", "moderator"
	case "public_speaking":
		speakerName, speakerGender, speakerRole = "Ishita · Stage Host", "female", "moderator"
	case "learn_skill":
		speakerName, speakerGender, speakerRole = "Golu · Kid Tutor", "male", "desi_tutor"
	}

	key := sarvamKey()
	if key == "" {
		opening, hook, goal := fallbackTopicBrief(reqData.SceneID, topic, learner, nativeSpec, targetSpec)
		var panel []PanelLine
		var starterQuiz *QuizQuestion
		var visualFlow *VisualFlow
		if reqData.SceneID == "debate" {
			panel = fallbackDebatePanel(topic, learner, targetSpec, opening)
		} else if reqData.SceneID == "learn_skill" {
			starterQuiz = fallbackLearnSkillQuiz(topic, nativeSpec)
			visualFlow = fallbackVisualFlow(topic)
		}
		writeJSON(w, http.StatusOK, TopicBriefResponse{
			Topic:         topic,
			LiveContext:   liveContext,
			Bullets:       bullets,
			ThumbnailURL:  thumbURL,
			VisualFlow:    visualFlow,
			OpeningLine:   opening,
			OpeningPanel:  panel,
			StarterQuiz:   starterQuiz,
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
	var sys string
	switch reqData.SceneID {
	case "debate":
		rolePrompt = fmt.Sprintf(
			`You are scripting the fast, punchy opening of a live debate panel in %s (use %s script) for learner %q on %q. Context: %q.
Write 3 VERY SHORT spoken turns (12–18 words EACH—no long speeches!):
1. "Ananya · Moderator" (female, moderator): Welcome %s by name in 1 short sentence, open the motion, and hand to Rohan.
2. "Rohan · Pro-Motion" (male, opponent_1): 1 bold 15-word point backing the motion using a concrete detail.
3. "Meera · Counter-Debater" (female, opponent_2): 1 sharp 15-word counter to Rohan, ending by asking %s directly where they stand.
Also give a 1-sentence suggestedHook in %s and a 6-10 word goal.`,
			targetSpec.Name, targetSpec.Name, learner, topic, liveContext, learner, learner, targetSpec.Name,
		)
		sys = rolePrompt + "\nReturn ONLY valid JSON: {\"openingLine\":\"...\",\"openingPanel\":[{\"speakerName\":\"Ananya · Moderator\",\"speakerGender\":\"female\",\"speakerRole\":\"moderator\",\"text\":\"...\"},{\"speakerName\":\"Rohan · Pro-Motion\",\"speakerGender\":\"male\",\"speakerRole\":\"opponent_1\",\"text\":\"...\"},{\"speakerName\":\"Meera · Counter-Debater\",\"speakerGender\":\"female\",\"speakerRole\":\"opponent_2\",\"text\":\"...\"}],\"suggestedHook\":\"...\",\"goal\":\"...\"}"
	case "learn_skill":
		rolePrompt = fmt.Sprintf(
			`You are %s, a super fun Indian kid-to-kid ELI5 buddy teaching %q to %q in %s (writing %s words in native script, keeping key %s terms clear). Live context: %q.
Pick ONE everyday desi analogy (e.g., Restaurant Waiter, Chai Tapri, Gully Cricket, or School Tiffin) and stay 100%% consistent with THAT SAME analogy across ALL fields:
1. "openingLine": Warmly greet %s by name AND teach the real core intuition of %q in 2 crisp sentences using that analogy, ending with a quick prompt inviting them to ask or reply!
2. "visualFlow": A 3-step flowchart mapping %q's real steps to that EXACT SAME analogy.
3. "starterQuiz": ONE fun 3-option MCQ testing that exact intuition in %s.`,
			speakerName, topic, learner, nativeSpec.Name, nativeSpec.Name, targetSpec.Name, liveContext, learner, topic, topic, nativeSpec.Name,
		)
		sys = rolePrompt + "\nReturn ONLY valid JSON: {\"openingLine\":\"...\",\"suggestedHook\":\"...\",\"goal\":\"...\",\"visualFlow\":{\"title\":\"...\",\"caption\":\"...\",\"nodes\":[{\"emoji\":\"📱\",\"label\":\"...\",\"subLabel\":\"Desi analogy\"},{\"emoji\":\"⚡\",\"label\":\"...\",\"subLabel\":\"...\"},{\"emoji\":\"✅\",\"label\":\"...\",\"subLabel\":\"...\"}]},\"starterQuiz\":{\"prompt\":\"...\",\"options\":[\"opt1\",\"opt2\",\"opt3\"],\"correctIndex\":0,\"explanation\":\"...\"}}"
	default:
		rolePrompt = fmt.Sprintf(
			`You are %s welcoming %q onto the Public Speaking Stage to talk about %q in %s (use %s script). Real-world context: %q. Greet %s warmly by name in 1-2 energetic sentences and invite their opening pitch. Also provide a crisp 1-sentence suggestedHook in %s and a 6-10 word goal.`,
			speakerName, learner, topic, targetSpec.Name, targetSpec.Name, liveContext, learner, targetSpec.Name,
		)
		sys = rolePrompt + "\nReturn ONLY valid JSON: {\"openingLine\":\"...\",\"suggestedHook\":\"...\",\"goal\":\"...\"}"
	}

	raw, err := callSarvamChat(key, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": fmt.Sprintf("Learner: %s | Topic: %s", learner, topic)},
	}, 900)

	opening, hook, goal := fallbackTopicBrief(reqData.SceneID, topic, learner, nativeSpec, targetSpec)
	var openingPanel []PanelLine
	var starterQuiz *QuizQuestion
	var visualFlow *VisualFlow
	engine := "sarvam"
	if err == nil {
		var parsed struct {
			OpeningLine   string        `json:"openingLine"`
			OpeningPanel  []PanelLine   `json:"openingPanel"`
			StarterQuiz   *QuizQuestion `json:"starterQuiz"`
			VisualFlow    *VisualFlow   `json:"visualFlow"`
			SuggestedHook string        `json:"suggestedHook"`
			Goal          string        `json:"goal"`
		}
		if json.Unmarshal([]byte(extractJSONObject(raw)), &parsed) == nil {
			if strings.TrimSpace(parsed.OpeningLine) != "" {
				opening = strings.TrimSpace(parsed.OpeningLine)
			}
			for _, pl := range parsed.OpeningPanel {
				if strings.TrimSpace(pl.Text) != "" && strings.TrimSpace(pl.SpeakerName) != "" {
					openingPanel = append(openingPanel, pl)
				}
			}
			if len(openingPanel) > 0 && strings.TrimSpace(openingPanel[0].Text) != "" {
				opening = strings.TrimSpace(openingPanel[0].Text)
			}
			if parsed.StarterQuiz != nil && strings.TrimSpace(parsed.StarterQuiz.Prompt) != "" && len(parsed.StarterQuiz.Options) >= 2 {
				starterQuiz = parsed.StarterQuiz
			}
			if parsed.VisualFlow != nil && len(parsed.VisualFlow.Nodes) >= 2 {
				visualFlow = parsed.VisualFlow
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

	if reqData.SceneID == "debate" && len(openingPanel) < 2 {
		openingPanel = fallbackDebatePanel(topic, learner, targetSpec, opening)
	}
	if reqData.SceneID == "learn_skill" {
		if starterQuiz == nil {
			starterQuiz = fallbackLearnSkillQuiz(topic, nativeSpec)
		}
		if visualFlow == nil {
			visualFlow = fallbackVisualFlow(topic)
		}
	}

	writeJSON(w, http.StatusOK, TopicBriefResponse{
		Topic:         topic,
		LiveContext:   liveContext,
		Bullets:       bullets,
		ThumbnailURL:  thumbURL,
		VisualFlow:    visualFlow,
		OpeningLine:   opening,
		OpeningPanel:  openingPanel,
		StarterQuiz:   starterQuiz,
		SuggestedHook: hook,
		Goal:          goal,
		SpeakerName:   speakerName,
		SpeakerGender: speakerGender,
		SpeakerRole:   speakerRole,
		Engine:        engine,
		LatencyMs:     time.Since(start).Milliseconds(),
	})
}

func fallbackVisualFlow(topic string) *VisualFlow {
	lower := strings.ToLower(topic)
	switch {
	case strings.Contains(lower, "upi"):
		return &VisualFlow{
			Title:   "How UPI Moves Money in 2 Seconds",
			Caption: "Chai Tapri Analogy · Tap any step to ask Golu!",
			Nodes: []VisualNode{
				{Emoji: "📱", Label: "Your App", SubLabel: "Order Slip (VPA)"},
				{Emoji: "🔄", Label: "NPCI Switch", SubLabel: "Chai Master Counter"},
				{Emoji: "🏦", Label: "Friend's Bank", SubLabel: "Garam Chai Served!"},
			},
		}
	case strings.Contains(lower, "api") || strings.Contains(lower, "json"):
		return &VisualFlow{
			Title:   "How APIs & JSON Talk",
			Caption: "Restaurant Waiter Analogy · Tap any step to ask Golu!",
			Nodes: []VisualNode{
				{Emoji: "🧑‍💻", Label: "Frontend App", SubLabel: "Hungry Customer"},
				{Emoji: "📝", Label: "JSON Request", SubLabel: "Waiter's Order Note"},
				{Emoji: "🍳", Label: "Backend Server", SubLabel: "Kitchen Prepares Data"},
			},
		}
	case strings.Contains(lower, "compound") || strings.Contains(lower, "interest"):
		v := VisualNodeFlowCompound(topic)
		return &v
	default:
		return &VisualFlow{
			Title:   topic,
			Caption: "Interactive Mental Model · Tap any block to explore!",
			Nodes: []VisualNode{
				{Emoji: "🌱", Label: "Input / Spark", SubLabel: "Starting Ingredient"},
				{Emoji: "⚙️", Label: "Core Engine", SubLabel: "Real Action Step"},
				{Emoji: "🎯", Label: "Real Result", SubLabel: "Everyday Output"},
			},
		}
	}
}

func visualNodeFlowHelper() VisualFlow { return VisualFlow{} }

func VisualNodeFlowCompound(topic string) VisualFlow {
	return VisualFlow{
		Title:   topic,
		Caption: "Rolling Snowball / Aloo Paratha Layering · Tap any step!",
		Nodes: []VisualNode{
			{Emoji: "🪙", Label: "Base Money", SubLabel: "First Roti Layer"},
			{Emoji: "📈", Label: "Interest Earns Interest", SubLabel: "Butter Adds Extra Puff"},
			{Emoji: "🚀", Label: "Year 10 Jump", SubLabel: "Double Layered Tiffin"},
		},
	}
}

func fallbackDebatePanel(topic, learner string, targetSpec coachLanguageSpec, modOpening string) []PanelLine {
	if strings.TrimSpace(learner) == "" {
		learner = "friend"
	}
	first := strings.TrimSpace(modOpening)
	if first == "" {
		first = fmt.Sprintf("Welcome %s to the Debate Arena! Motion: %q. Rohan, start us off!", learner, topic)
	}
	return []PanelLine{
		{
			SpeakerName:   "Ananya · Moderator",
			SpeakerGender: "female",
			SpeakerRole:   "moderator",
			Text:          first,
		},
		{
			SpeakerName:   "Rohan · Pro-Motion",
			SpeakerGender: "male",
			SpeakerRole:   "opponent_1",
			Text:          fmt.Sprintf("Honestly, looking at %s in practice, embracing it early beats falling behind.", topic),
		},
		{
			SpeakerName:   "Meera · Counter-Debater",
			SpeakerGender: "female",
			SpeakerRole:   "opponent_2",
			Text:          fmt.Sprintf("Hold on Rohan—that ignores the hidden risks! %s, where do you stand in %s?", learner, targetSpec.Name),
		},
	}
}

func fallbackLearnSkillQuiz(topic string, nativeSpec coachLanguageSpec) *QuizQuestion {
	if nativeSpec.Code == "hi-IN" {
		return &QuizQuestion{
			Prompt: fmt.Sprintf("Quick check: %q सीखते समय सबसे ज़्यादा क्या मदद करता है?", topic),
			Options: []string{
				"सिर्फ़ definitions रट लेना",
				"रोज़मर्रा के examples से step-by-step समझना",
				"बिना पूछे बस सुनते रहना",
			},
			CorrectIndex: 1,
			Explanation:  "सही पकड़ा! असली examples (जैसे Chai Tapri या Gully Cricket) से दिमाग़ concept को तुरंत जोड़ लेता है।",
		}
	}
	return &QuizQuestion{
		Prompt: fmt.Sprintf("Quick check before we dive into %q: how do you want to tackle it?", topic),
		Options: []string{
			"Start from scratch with simple analogies",
			"Test me with a tricky real-world scenario",
			"Check my understanding with quick questions",
		},
		CorrectIndex: 0,
		Explanation:  "Awesome! Starting with vivid everyday analogies builds strong intuition before adding technical depth.",
	}
}

func fallbackTopicBrief(sceneID, topic, learner string, nativeSpec, targetSpec coachLanguageSpec) (opening, hook, goal string) {
	if strings.TrimSpace(learner) == "" {
		learner = "friend"
	}
	switch sceneID {
	case "debate":
		return fmt.Sprintf("Welcome %s! Tonight's debate motion is %q. Rohan, kick us off!", learner, topic),
			fmt.Sprintf("I firmly believe that %s matters because...", topic),
			fmt.Sprintf("Debate cleanly in %s: %s", targetSpec.Name, topic)
	case "learn_skill":
		return fmt.Sprintf("Hey %s! Think of %q like making hot Aloo Parathas or a Gully Cricket match—every piece has a simple job! Pick the quick quiz below or tell me what part you want to learn first.", learner, topic),
			"Start from the basics like a school tiffin example!",
			fmt.Sprintf("Master %s step by step", topic)
	default:
		return fmt.Sprintf("Welcome to the stage, %s! The room is ready to hear you on %q in %s—share your opening hook!", learner, topic, targetSpec.Name),
			fmt.Sprintf("Have you ever wondered why %s affects all of us?", topic),
			fmt.Sprintf("Speak clearly in %s: %s", targetSpec.Name, topic)
	}
}
