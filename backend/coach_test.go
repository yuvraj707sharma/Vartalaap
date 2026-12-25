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
}
