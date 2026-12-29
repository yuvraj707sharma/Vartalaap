package main

import (
	"strings"
	"testing"
)

func TestIndianScriptAndDirectCoachDetection(t *testing.T) {
	stuckCases := []string{
		"मैं इसको English में कैसे जवाब दूँ?",
		"ਕੀ ਬੋਲਿਆ ਸੀ?",
		"எப்படி சொல்லணும்?",
		"আমি কী বলবো?",
		"what did he say?",
		"kya bola?",
	}
	for _, tc := range stuckCases {
		if !isStuckOrHinglish(tc, 0) {
			t.Fatalf("expected isStuckOrHinglish(%q) = true", tc)
		}
		if !wantsDirectCoach(tc) {
			t.Fatalf("expected wantsDirectCoach(%q) = true", tc)
		}
	}

	fluentCases := []string{
		"Excuse me, could you tell me the way to the nearest metro station?",
		"I would like an iced Americano instead, please.",
	}
	for _, tc := range fluentCases {
		if isStuckOrHinglish(tc, 0) {
			t.Fatalf("expected fluent English %q NOT to trigger rescue", tc)
		}
	}
}

func TestLocalFallbackDirectCoachAndTenSpeakers(t *testing.T) {
	res := localFallbackTurn(TurnRequest{
		SceneID:   "park",
		UserText:  "ਕੀ ਬੋਲਿਆ ਸੀ?",
		HelpLevel: 0,
		Step:      0,
		CoachLang: "pa-IN",
	})
	if res.Mode != "tutor" {
		t.Fatalf("expected Punjabi question to open tutor directly, got %q", res.Mode)
	}
	if !strings.Contains(res.TutorHindi, "ਘਬਰਾਓ ਨਾ") {
		t.Fatalf("expected Gurmukhi reassurance, got %q", res.TutorHindi)
	}

	for code, spec := range coachLanguages {
		speaker, ttsLang, _ := pickTTSSpeaker("tutor", "park", code)
		if speaker != spec.Speaker || ttsLang != spec.TTSCode {
			t.Fatalf("lang %s mapped to (%s, %s), want (%s, %s)", code, speaker, ttsLang, spec.Speaker, spec.TTSCode)
		}
	}

	// Verify distinct scene voice vibes
	if vp := pickVoiceProfile("npc", "cafe", "hi-IN"); vp.Speaker != "simran_en_sales" {
		t.Fatalf("cafe voice = %s, want cheerful simran_en_sales", vp.Speaker)
	}
	if vp := pickVoiceProfile("npc", "public_speaking", "hi-IN"); vp.Speaker != "ishita_en_social" {
		t.Fatalf("public_speaking voice = %s, want cheerful/confident ishita_en_social", vp.Speaker)
	}
	if vp := pickVoiceProfile("npc", "debate", "hi-IN"); vp.Speaker != "shubh_en_ads" || vp.Pitch >= 0 {
		t.Fatalf("debate voice = %+v, want strong lowered-pitch shubh_en_ads", vp)
	}
	if vp := pickVoiceProfile("npc", "networking", "hi-IN"); vp.Speaker != "ritu_en_reels" || vp.Pitch <= 0 {
		t.Fatalf("networking voice = %+v, want playful youthful ritu_en_reels", vp)
	}
}

func TestVartalaap2MultiTurnAndGrounding(t *testing.T) {
	// 1. Valid one-word replies in target language must NOT trigger false rescue
	validSingleWords := []string{"Yes", "Sure.", "UPI", "Espresso", "Agreed!"}
	for _, word := range validSingleWords {
		if isStuckOrHinglish(word, 0) {
			t.Fatalf("expected valid 1-word reply %q NOT to trigger rescue", word)
		}
	}
	if !isStuckOrHinglish("umm", 0) {
		t.Fatalf("expected filler word \"umm\" to trigger rescue")
	}

	// 2. Learning Hindi as targetLang should allow Devanagari target replies without false rescue
	if isStuckForLanguage("नमस्ते, मुझे एक कप चाय चाहिए।", 0, coachLanguages["en-IN"], coachLanguages["hi-IN"], "cafe") {
		t.Fatalf("expected Hindi target speech not to trigger stuck state when practicing hi-IN")
	}

	// 3. Multi-turn conversation continues cleanly past Step 1 unless finishSession is true
	step1 := localFallbackTurn(TurnRequest{
		SceneID:    "debate",
		UserText:   "I strongly believe open source wins in the long run.",
		Step:       0,
		TurnCount:  1,
		NativeLang: "hi-IN",
		TargetLang: "en-IN",
	})
	if step1.Completed {
		t.Fatalf("expected Step 0 debate turn not to end session prematurely")
	}
	step2 := localFallbackTurn(TurnRequest{
		SceneID:    "debate",
		UserText:   "Community audits spot vulnerabilities faster.",
		Step:       1,
		TurnCount:  2,
		NativeLang: "hi-IN",
		TargetLang: "en-IN",
	})
	if step2.Completed {
		t.Fatalf("expected Step 1 debate turn to stay multi-turn instead of cutting off after 2 turns")
	}

	fin := localFallbackTurn(TurnRequest{
		SceneID:       "debate",
		UserText:      "Therefore transparency outweighs obscurity.",
		Step:          3,
		TurnCount:     4,
		FinishSession: true,
		NativeLang:    "hi-IN",
		TargetLang:    "en-IN",
	})
	if !fin.Completed || fin.ReportCard == nil {
		t.Fatalf("expected FinishSession=true to return completed ReportCard")
	}

	// 4. Multi-gender debate persona voices work across Indian target languages too
	vpMale := pickPersonaVoice("opponent_1", "debate", "male", "ta-IN", "hi-IN")
	vpFemale := pickPersonaVoice("opponent_2", "debate", "female", "ta-IN", "hi-IN")
	if vpMale.Speaker != "aravind_ta_ads" || vpFemale.Speaker != "nila_ta_customer" {
		t.Fatalf("expected multi-gender Tamil speakers, got male=%s female=%s", vpMale.Speaker, vpFemale.Speaker)
	}

	// 5. Offline fallback topic brief, 3-voice Debate panel, MCQ quiz, and human Coach rehearsal work cleanly
	for _, mode := range []string{"debate", "public_speaking", "learn_skill"} {
		opening, hook, goal := fallbackTopicBrief(mode, "UPI Digital Payments", "Yuvraj", coachLanguages["hi-IN"], coachLanguages["en-IN"])
		if opening == "" || hook == "" || goal == "" || !strings.Contains(opening, "Yuvraj") {
			t.Fatalf("incomplete personalized topic brief for mode %s: opening=%q hook=%q goal=%q", mode, opening, hook, goal)
		}
	}
	panel := fallbackDebatePanel("AI tutors in colleges", "Yuvraj", coachLanguages["en-IN"], "")
	if len(panel) != 3 || panel[1].SpeakerGender != "male" || panel[2].SpeakerGender != "female" {
		t.Fatalf("expected 3 multi-gender panelists in fallbackDebatePanel, got %+v", panel)
	}
	quiz := fallbackLearnSkillQuiz("UPI Payments", coachLanguages["hi-IN"])
	if quiz == nil || len(quiz.Options) < 3 {
		t.Fatalf("expected 3-option MCQ in fallbackLearnSkillQuiz, got %+v", quiz)
	}

	// 6. Human word-by-word Coach rehearsal feedback: wrong retry -> praise -> solo handoff + STT vowel tolerance + 2-try exit
	wrongRehearsal := localFallbackTurn(TurnRequest{
		SceneID:         "cafe",
		UserName:        "Yuvraj",
		RehearsalTarget: "Could I please get a cold coffee with less sugar?",
		UserText:        "give coffee",
		Step:            0,
		NativeLang:      "hi-IN",
		TargetLang:      "en-IN",
	})
	if !wrongRehearsal.RehearsalActive || wrongRehearsal.RehearsalPassed || len(wrongRehearsal.WordStatus) == 0 {
		t.Fatalf("expected partial/wrong attempt to stay in Coach rehearsal with WordStatus pills, got %+v", wrongRehearsal)
	}
	if !isFuzzyWordMatch("college", "collage") {
		t.Fatalf("expected STT vowel tolerance to match college/collage")
	}
	twoTryExit := localFallbackTurn(TurnRequest{
		SceneID:           "cafe",
		UserName:          "Yuvraj",
		RehearsalTarget:   "Could I please get a cold coffee with less sugar?",
		UserText:          "coffee",
		RehearsalAttempts: 2,
		Step:              0,
		NativeLang:        "hi-IN",
		TargetLang:        "en-IN",
	})
	if twoTryExit.Mode != "coach_praise" || !twoTryExit.RehearsalPassed {
		t.Fatalf("expected 2-try rehearsal cap to move on gracefully, got %+v", twoTryExit)
	}
	rightRehearsal := localFallbackTurn(TurnRequest{
		SceneID:         "cafe",
		UserName:        "Yuvraj",
		RehearsalTarget: "Could I please get a cold coffee with less sugar?",
		UserText:        "Could I please get a cold coffee with less sugar",
		Step:            0,
		NativeLang:      "hi-IN",
		TargetLang:      "en-IN",
	})
	if rightRehearsal.Mode != "coach_praise" || !rightRehearsal.RehearsalPassed || !rightRehearsal.MustRepeatSolo || !strings.Contains(rightRehearsal.TutorHindi, "Yuvraj") {
		t.Fatalf("expected clean rehearsal attempt to appreciate Yuvraj and unlock solo handoff, got %+v", rightRehearsal)
	}

	// 7. Learn visual flow diagram fallback
	vf := fallbackVisualFlow("How UPI works")
	if vf == nil || len(vf.Nodes) != 3 {
		t.Fatalf("expected 3-node fallbackVisualFlow for UPI, got %+v", vf)
	}
}

func TestCoachLadderRecallAndRamble(t *testing.T) {
	freeze := localFallbackTurn(TurnRequest{
		SceneID:    "cafe",
		UserName:   "Yuvraj",
		UserText:   "umm",
		HelpLevel:  0,
		NativeLang: "hi-IN",
		TargetLang: "en-IN",
	})
	if freeze.Mode != "tutor" || freeze.NextHelpLevel != 1 || freeze.SuggestedEnglish == "" {
		t.Fatalf("first freeze should hand the full line, got %+v", freeze)
	}

	keywords := localFallbackTurn(TurnRequest{
		SceneID:    "cafe",
		UserText:   "umm",
		HelpLevel:  1,
		NativeLang: "hi-IN",
		TargetLang: "en-IN",
	})
	if keywords.Mode != "hint" || keywords.NextHelpLevel != 2 {
		t.Fatalf("second freeze should fade to keywords, got %+v", keywords)
	}

	solo := localFallbackTurn(TurnRequest{
		SceneID:    "cafe",
		UserName:   "Yuvraj",
		UserText:   "umm",
		HelpLevel:  2,
		NativeLang: "hi-IN",
		TargetLang: "en-IN",
	})
	if solo.Mode != "hint" || !solo.MustRepeatSolo || solo.SuggestedEnglish != "" {
		t.Fatalf("third freeze should be solo with no script, got %+v", solo)
	}

	ramble := "uh I mean like basically matlab I want coffee but yaar actually you know the thing is I was thinking maybe chai"
	if !isRambling(ramble) {
		t.Fatal("expected filler-heavy line to count as rambling")
	}
	if isRambling("Could I please get a cold coffee?") {
		t.Fatal("a clean order must not count as rambling")
	}
	fix := localFallbackTurn(TurnRequest{
		SceneID:    "cafe",
		UserName:   "Yuvraj",
		UserText:   ramble,
		NativeLang: "en-IN",
		TargetLang: "en-IN",
	})
	if fix.Mode != "upgrade" || fix.SuggestedEnglish == "" || !fix.RehearsalActive {
		t.Fatalf("ramble should get one spoken upgrade, got %+v", fix)
	}
	if strings.Contains(strings.ToLower(fix.SuggestedEnglish), "matlab") || strings.Contains(strings.ToLower(fix.SuggestedEnglish), "basically") {
		t.Fatalf("upgrade line should drop fillers, got %q", fix.SuggestedEnglish)
	}

	history := []Message{
		{Role: "user", Text: "Yes please"},
		{Role: "npc", Text: "Sure, anything else?"},
		{Role: "user", Text: ramble},
		{Role: "npc", Text: "Got it."},
		{Role: "user", Text: "Iced tea please"},
	}
	got := recallWeakness(history, coachLanguages["en-IN"], coachLanguages["en-IN"], "cafe")
	if got == "" || !strings.Contains(got, "matlab") {
		t.Fatalf("recall should keep the ramble, not the short fluent reply, got %q", got)
	}
	if strings.Contains(got, "Yes please") {
		t.Fatalf("short fluent reply was stored as a weakness: %q", got)
	}

	spoken := clampSpoken("First sentence is fine. Second one too. Third should go.", 2, 40)
	if strings.Contains(spoken, "Third") {
		t.Fatalf("clamp should keep two sentences, got %q", spoken)
	}

	// Broken grammar detector should catch clear errors without false-triggering clean replies
	for _, bad := range []string{
		"okok i doing upi",
		"yesterday i am go to college and build project",
		"i want ask where metro station",
		"he don't understand",
	} {
		if !needsGrammarUpgrade(bad, coachLanguages["en-IN"], "cafe") {
			t.Fatalf("expected needsGrammarUpgrade=true for broken line %q", bad)
		}
	}
	for _, okLine := range []string{
		"Yes, iced tea please.",
		"I am doing UPI.",
		"I want to ask about the menu.",
		"Could I have an iced coffee?",
	} {
		if needsGrammarUpgrade(okLine, coachLanguages["en-IN"], "cafe") {
			t.Fatalf("unexpected needsGrammarUpgrade=true for valid line %q", okLine)
		}
	}
}

func TestGDJudgeModerationAndPlaygroundStore(t *testing.T) {
	// 1. Flag word strike 1/2 -> flagged=true, kicked=false
	strike1 := evaluateGDTurnLogic("", GDTurnRequest{
		BubbleID:       "test-bubble-1",
		City:           "Jaipur",
		Topic:          "Remote vs WFO",
		TargetLang:     "en-IN",
		NativeLang:     "hi-IN",
		SpeakerName:    "Tester",
		FlagWords:      []string{"matlab", "umm"},
		MaxStrikes:     2,
		CurrentStrikes: 0,
		UserText:       "Wait matlab I think remote is easier.",
		AIPeersEnabled: true,
	})
	if !strike1.Flagged || strike1.Kicked || strike1.NextStrikes != 1 || strike1.MatchedWord != "matlab" {
		t.Fatalf("expected strike 1 without kick for 'matlab', got %+v", strike1)
	}

	// 2. Strike 2/2 -> kicked=true
	strike2 := evaluateGDTurnLogic("", GDTurnRequest{
		BubbleID:       "test-bubble-1",
		City:           "Jaipur",
		Topic:          "Remote vs WFO",
		TargetLang:     "en-IN",
		NativeLang:     "hi-IN",
		SpeakerName:    "Tester",
		FlagWords:      []string{"matlab", "umm"},
		MaxStrikes:     2,
		CurrentStrikes: strike1.NextStrikes,
		UserText:       "Umm maybe it depends on the team.",
		AIPeersEnabled: true,
	})
	if !strike2.Flagged || !strike2.Kicked || strike2.NextStrikes != 2 {
		t.Fatalf("expected auto-kick on strike 2/2, got %+v", strike2)
	}

	// 3. Clean GD contribution awards points + AI peer response
	clean := evaluateGDTurnLogic("", GDTurnRequest{
		BubbleID:       "test-bubble-1",
		GuestID:        "guest-test-gd",
		City:           "Jaipur",
		Topic:          "Remote vs WFO",
		TargetLang:     "en-IN",
		NativeLang:     "hi-IN",
		SpeakerName:    "Yuvraj",
		FlagWords:      []string{"matlab", "umm"},
		MaxStrikes:     2,
		CurrentStrikes: 0,
		UserText:       "Hybrid schedules give junior developers live mentorship in the office while preserving deep focus days at home.",
		AIPeersEnabled: true,
	})
	if clean.Flagged || clean.PointsAwarded <= 0 || clean.AIPeerReply == "" {
		t.Fatalf("expected clean GD turn with points and AI peer reply, got %+v", clean)
	}

	// 4. Playground presence & city leaderboard reflect ONLY real users (zero dummy entries)
	presBefore := globalPlayground.getPresence("Lucknow")
	if presBefore["onlineCount"].(int) != 0 {
		t.Fatalf("expected 0 dummy users in empty city Lucknow, got %v", presBefore["onlineCount"])
	}
	globalPlayground.upsertUser(PlaygroundUser{
		GuestID:   "real-user-1",
		Name:      "Yuvraj",
		City:      "Jaipur",
		UsualHour: 20,
		GDPoints:  35,
		XP:        35,
	})
	pres := globalPlayground.getPresence("Jaipur")
	if pres["onlineCount"].(int) < 1 || pres["peakHourLabel"].(string) == "" {
		t.Fatalf("expected active Jaipur presence summary, got %+v", pres)
	}
	leaders := globalPlayground.getLeaderboard("Jaipur", "city")
	if len(leaders) == 0 || leaders[0].Name != "Yuvraj" {
		t.Fatalf("expected real speaker Yuvraj in Jaipur Townhall, got %+v", leaders)
	}
}

func TestVocabDailyCheckAndLangPath(t *testing.T) {
	v := resolveDailyVocab("", "hi-IN", "en-IN", 0)
	if v.Word == "" || v.MeaningNative == "" || v.ExampleTarget == "" {
		t.Fatalf("expected complete vocab entry, got %+v", v)
	}
	good := evaluateVocabPronunciation("Reluctant", "reluctant", "hi-IN", "en-IN")
	if !good.Clear || good.AccuracyPct != 100 || good.PointsAwarded <= 0 {
		t.Fatalf("expected clear vocab check pass, got %+v", good)
	}
	bad := evaluateVocabPronunciation("Clarify", "banana", "hi-IN", "en-IN")
	if bad.Clear || len(bad.Parts) == 0 {
		t.Fatalf("expected mismatch vocab check with retry parts, got %+v", bad)
	}
	lp := localFallbackTurn(TurnRequest{
		SceneID:    "lang_path",
		UserCity:   "Chennai",
		UserText:   "vanakkam",
		Step:       0,
		NativeLang: "en-IN",
		TargetLang: "ta-IN",
	})
	if lp.Mode != "npc" || !strings.Contains(lp.NpcReply, "Tamil") {
		t.Fatalf("expected guided Tamil lang_path step, got %+v", lp)
	}
}

func TestNonLatinScriptPronunciationAndFuzzyMatch(t *testing.T) {
	// Hindi matra tolerance & grapheme-cluster preservation (no orphan combining marks)
	if !isFuzzyWordMatch("धन्यवाद", "धन्यवाद्") {
		t.Fatalf("expected Hindi consonantSkeleton fuzzy match across minor matra variance")
	}
	hiRatio, _, hiChecks := evaluatePhraseDetailed("मैं ठीक हूँ", "मै ठिक हु")
	if hiRatio <= 0.6 || len(hiChecks) != 3 {
		t.Fatalf("expected Hindi evaluatePhraseDetailed ratio > 0.6, got ratio=%.2f checks=%+v", hiRatio, hiChecks)
	}

	hiVocab := evaluateVocabPronunciation("धन्यवाद", "धन्यवाद", "en-IN", "hi-IN")
	if !hiVocab.Clear || hiVocab.AccuracyPct != 100 || len(hiVocab.Parts) == 0 {
		t.Fatalf("expected clean Hindi vocab check, got %+v", hiVocab)
	}
	for _, pt := range hiVocab.Parts {
		if pt.Text == "्" || pt.Text == "ा" {
			t.Fatalf("expected combining marks attached to base consonant, found orphan chip %q", pt.Text)
		}
	}

	taVocab := evaluateVocabPronunciation("நன்றி", "நன்றி", "en-IN", "ta-IN")
	if !taVocab.Clear || taVocab.AccuracyPct != 100 || len(taVocab.Parts) == 0 {
		t.Fatalf("expected clean Tamil vocab check, got %+v", taVocab)
	}
	taPartial := evaluateVocabPronunciation("பரவாயில்லை", "பரவாயில", "en-IN", "ta-IN")
	if taPartial.AccuracyPct >= 100 || taPartial.Clear {
		t.Fatalf("expected dropped Tamil suffix in 'பரவாயில' vs 'பரவாயில்லை' NOT to falsely pass at 100%%, got %+v", taPartial)
	}

	bnVocab := evaluateVocabPronunciation("ধন্যবাদ", "ধন্যবাদ", "en-IN", "bn-IN")
	if !bnVocab.Clear || bnVocab.AccuracyPct != 100 || len(bnVocab.Parts) == 0 {
		t.Fatalf("expected clean Bengali vocab check, got %+v", bnVocab)
	}
}

func TestSalvageTruncatedTutorJSON(t *testing.T) {
	truncated := `{"tutorHindi": "सुनो Yuvraj, उन्होंने पूछा कि छात्र इसे खाने से कैसे जोड़ें।", "suggestedEnglish": "They can pair it with a simple fruit snack.", "wordByWord": [{"phrase": "They can", "meaning": "वे कर सकते हैं"}, {"phrase":`
	salvaged, ok := salvageTutorJSON(truncated)
	if !ok || salvaged.SuggestedEnglish != "They can pair it with a simple fruit snack." || len(salvaged.WordByWord) != 1 {
		t.Fatalf("expected salvageTutorJSON to recover complete fields & partial wordByWord, got ok=%v salvaged=%+v", ok, salvaged)
	}
}
