package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

func translateViaMayura(key, text, sourceCode, targetCode string) (string, error) {
	if key == "" || strings.TrimSpace(text) == "" || sourceCode == targetCode {
		return text, nil
	}
	body, _ := json.Marshal(map[string]any{
		"input":                text,
		"source_language_code": sourceCode,
		"target_language_code": targetCode,
		"model":                "mayura:v1",
		"mode":                 "modern-colloquial",
	})
	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/translate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("mayura status %d", resp.StatusCode)
	}
	var out struct {
		TranslatedText string `json:"translated_text"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.TranslatedText), nil
}

type VocabEntry struct {
	Word          string `json:"word"`
	Phonetic      string `json:"phonetic"`
	PartOfSpeech  string `json:"partOfSpeech"`
	MeaningNative string `json:"meaningNative"`
	ExampleTarget string `json:"exampleTarget"`
	TipNative     string `json:"tipNative"`
	TargetLang    string `json:"targetLang"`
	NativeLang    string `json:"nativeLang"`
	TotalWords    int    `json:"totalWords"`
}

type VocabPart struct {
	Text   string `json:"text"`
	Status string `json:"status"` // "clear" | "retry"
}

type VocabCheckResponse struct {
	Clear         bool        `json:"clear"`
	Transcript    string      `json:"transcript"`
	TargetWord    string      `json:"targetWord"`
	AccuracyPct   int         `json:"accuracyPct"`
	Feedback      string      `json:"feedback"`
	Tip           string      `json:"tip"`
	Parts         []VocabPart `json:"parts"`
	PointsAwarded int         `json:"pointsAwarded"`
	Engine        string      `json:"engine"`
}

var englishVocabDeck = []struct {
	Word         string
	Phonetic     string
	POS          string
	MeaningEn    string
	MeaningHi    string
	Example      string
	TipEn        string
	TipHi        string
}{
	{
		Word:      "Reluctant",
		Phonetic:  "ri-LUK-tuhnt",
		POS:       "Adjective",
		MeaningEn: "Hesitant or unwilling to do something at first.",
		MeaningHi: "मन न होते हुए भी झिझक महसूस करना।",
		Example:   "I was reluctant to speak English in meetings, but now I try.",
		TipEn:     "Break it cleanly into 3 beats: re-LUC-tant.",
		TipHi:     "इसे 3 टुकड़ों में बोलें: रि-लक्-टंट (अंत का 't' हल्का बोलें)।",
	},
	{
		Word:      "Clarify",
		Phonetic:  "KLAIR-uh-fai",
		POS:       "Verb",
		MeaningEn: "To make a confusing point clear and easy to understand.",
		MeaningHi: "किसी बात को साफ़-साफ़ समझाना या पूछना।",
		Example:   "Could you clarify the deadline for this task?",
		TipEn:     "Keep the 'cl' crisp and finish clearly on '-fai'.",
		TipHi:     "शुरुआत 'क्लै' से साफ़ करें और अंत में 'फ़ाई' बोलें।",
	},
	{
		Word:      "Alternative",
		Phonetic:  "awl-TUR-nuh-tiv",
		POS:       "Noun / Adj",
		MeaningEn: "Another option when the first choice is unavailable.",
		MeaningHi: "पहली चीज़ न मिलने पर दूसरा विकल्प।",
		Example:   "Since cold coffee is out, what alternative do you suggest?",
		TipEn:     "Stress the second syllable: awl-TUR-nuh-tiv.",
		TipHi:     "'टर' पर थोड़ा ज़ोर दें और अंत में 'v' दाँत-होंठ से बोलें (w नहीं)।",
	},
	{
		Word:      "Appreciate",
		Phonetic:  "uh-PREE-shee-ayt",
		POS:       "Verb",
		MeaningEn: "To thank someone warmly or value their effort.",
		MeaningHi: "किसी की मदद या काम की दिल से तारीफ़ करना।",
		Example:   "I really appreciate your patience while I explain.",
		TipEn:     "Say 'PREE-shee-ayt' smoothly, not 'a-pri-si-ate'.",
		TipHi:     "बीच में 'प्री-शी-एट' साफ़ बोलें ('सिएट' नहीं)।",
	},
	{
		Word:      "Convey",
		Phonetic:  "kuhn-VAY",
		POS:       "Verb",
		MeaningEn: "To communicate an idea or feeling clearly.",
		MeaningHi: "अपनी बात या भावना दूसरे तक सही से पहुँचाना।",
		Example:   "Let me convey this point with a simple example.",
		TipEn:     "Hold the 'v' sound lightly with top teeth on lower lip.",
		TipHi:     "'वे' बोलते समय ऊपर के दाँत हल्के से नीचे के होंठ पर रखें (V की ध्वनि)।",
	},
}

var regionalVocabDecks = map[string][]struct {
	Word      string
	Phonetic  string
	POS       string
	MeaningEn string
	MeaningHi string
	Example   string
	TipEn     string
}{
	"hi-IN": {
		{Word: "कृपया", Phonetic: "Kri-pa-yaa", POS: "Polite Word", MeaningEn: "Please — polite request opener.", MeaningHi: "विनम्रता से कुछ माँगने के लिए।", Example: "कृपया मुझे एक गिलास पानी दीजिए।", TipEn: "Roll 'kri' lightly and finish smoothly on 'yaa'."},
		{Word: "धन्यवाद", Phonetic: "Dhan-ya-vaad", POS: "Greeting", MeaningEn: "Thank you — warm gratitude.", MeaningHi: "किसी का आभार जताने के लिए।", Example: "आपकी मदद के लिए बहुत धन्यवाद!", TipEn: "Use a soft 'dh' sound at the start, like 'th' in 'the'."},
		{Word: "विकल्प", Phonetic: "Vi-kalp", POS: "Noun", MeaningEn: "Alternative or option.", MeaningHi: "दूसरा रास्ता या विकल्प।", Example: "इसके अलावा कोई और विकल्प है?", TipEn: "Keep the final half-'l' and 'p' crisp together."},
	},
	"ta-IN": {
		{Word: "வணக்கம்", Phonetic: "Va-nak-kam", POS: "Greeting", MeaningEn: "Hello / Respectful greeting anytime.", MeaningHi: "नमस्ते — सम्मान से अभिवादन।", Example: "வணக்கம், நீங்கள் எப்படி இருக்கிறீர்கள்?", TipEn: "Press 'kk' slightly longer in the middle: Va-nak-kam."},
		{Word: "நன்றி", Phonetic: "Nan-dri", POS: "Polite Word", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "உங்கள் உதவிக்கு மிக்க நன்றி.", TipEn: "Say 'Nan-dri' softly without stressing the 'd' heavily."},
		{Word: "பரவாயில்லை", Phonetic: "Pa-ra-vaa-yil-lai", POS: "Phrase", MeaningEn: "No problem / It's totally fine.", MeaningHi: "कोई बात नहीं / बिल्कुल ठीक है।", Example: "பரவாயில்லை, நான் வேறு கடைக்குப் போகிறேன்.", TipEn: "Pause slightly after 'vaa': Pa-ra-vaa-yil-lai."},
	},
	"bn-IN": {
		{Word: "ধন্যবাদ", Phonetic: "Dhon-no-baad", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "সাহায্যের জন্য অনেক ধন্যবাদ।", TipEn: "Keep the 'o' rounded like 'dhon-no-baad'."},
		{Word: "দয়া করে", Phonetic: "Do-ya ko-re", POS: "Polite Phrase", MeaningEn: "Please / Kindly.", MeaningHi: "कृपया।", Example: "দয়া করে একটু ধীরে বলবেন?", TipEn: "Say 'ko-re' lightly with rounded 'o' vowels."},
	},
	"kn-IN": {
		{Word: "ಧನ್ಯವಾದ", Phonetic: "Dhan-ya-vaa-da", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "ನಿಮ್ಮ ಸಹಾಯಕ್ಕೆ ಧನ್ಯವಾದಗಳು.", TipEn: "Pronounce every syllable evenly: Dhan-ya-vaa-da."},
		{Word: "ದಯವಿಟ್ಟು", Phonetic: "Da-ya-vit-tu", POS: "Polite Word", MeaningEn: "Please.", MeaningHi: "कृपया।", Example: "ದಯವಿಟ್ಟು ಮತ್ತೊಮ್ಮೆ ಹೇಳಿ.", TipEn: "Stress the doubled 'tt' cleanly: Da-ya-vit-tu."},
	},
	"te-IN": {
		{Word: "ధన్యవాదాలు", Phonetic: "Dhan-ya-vaa-daa-lu", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "మీ సహాయానికి ధన్యవాదాలు.", TipEn: "End softly on '-lu' with open 'aa' vowels."},
	},
	"mr-IN": {
		{Word: "धन्यवाद", Phonetic: "Dhan-ya-vaad", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "तुमच्या मदतीबद्दल खूप धन्यवाद.", TipEn: "Keep 'v' gentle between teeth and lower lip."},
	},
	"gu-IN": {
		{Word: "આભાર", Phonetic: "Aa-bhaar", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद / आभार।", Example: "તમારી મદદ માટે ખૂબ આભાર.", TipEn: "Hold the opening 'Aa' slightly longer: Aa-bhaar."},
	},
	"ml-IN": {
		{Word: "നന്ദി", Phonetic: "Nan-di", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "സഹായത്തിന് വളരെ നന്ദി.", TipEn: "Keep the 'n' soft and dental before 'di'."},
	},
	"pa-IN": {
		{Word: "ਧੰਨਵਾਦ", Phonetic: "Dhan-vaad", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "ਤੁਹਾਡੀ ਮਦਦ ਲਈ ਬਹੁਤ ਧੰਨਵਾਦ।", TipEn: "Pronounce 'Dhan' clearly with a light 'v' sound."},
	},
	"od-IN": {
		{Word: "ଧନ୍ୟବାଦ", Phonetic: "Dhan-ya-baad", POS: "Greeting", MeaningEn: "Thank you.", MeaningHi: "धन्यवाद।", Example: "ଆପଣଙ୍କ ସାହାଯ୍ୟ ପାଇଁ ଧନ୍ୟବାଦ।", TipEn: "Round the closing 'baad' cleanly."},
	},
}

func resolveDailyVocab(key, nativeCode, targetCode string, offset int) VocabEntry {
	nativeSpec := resolveLanguage(nativeCode, "hi-IN")
	targetSpec := resolveLanguage(targetCode, "en-IN")
	dayIdx := int(time.Now().YearDay()) + offset
	if dayIdx < 0 {
		dayIdx = 0
	}

	var entry VocabEntry
	entry.TargetLang = targetSpec.Code
	entry.NativeLang = nativeSpec.Code

	if targetSpec.Code == "en-IN" {
		item := englishVocabDeck[dayIdx%len(englishVocabDeck)]
		entry.Word = item.Word
		entry.Phonetic = item.Phonetic
		entry.PartOfSpeech = item.POS
		entry.ExampleTarget = item.Example
		entry.TotalWords = len(englishVocabDeck)
		if nativeSpec.Code == "hi-IN" {
			entry.MeaningNative = item.MeaningHi
			entry.TipNative = item.TipHi
		} else {
			entry.MeaningNative = item.MeaningEn
			entry.TipNative = item.TipEn
		}
	} else {
		deck := regionalVocabDecks[targetSpec.Code]
		if len(deck) == 0 {
			deck = regionalVocabDecks["hi-IN"]
		}
		item := deck[dayIdx%len(deck)]
		entry.Word = item.Word
		entry.Phonetic = item.Phonetic
		entry.PartOfSpeech = item.POS
		entry.ExampleTarget = item.Example
		entry.TotalWords = len(deck)
		if nativeSpec.Code == "hi-IN" {
			entry.MeaningNative = item.MeaningHi
			entry.TipNative = item.TipEn
		} else {
			entry.MeaningNative = item.MeaningEn
			entry.TipNative = item.TipEn
		}
	}

	// If native language is non-English & non-Hindi (e.g., Tamil, Bengali), translate the short meaning quickly via Mayura if key exists
	if key != "" && nativeSpec.Code != "en-IN" && nativeSpec.Code != "hi-IN" {
		if translated, err := translateViaMayura(key, entry.MeaningNative, "en-IN", nativeSpec.TTSCode); err == nil && strings.TrimSpace(translated) != "" {
			entry.MeaningNative = translated
		}
	}
	return entry
}

func handleVocabDaily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	nativeLang := r.URL.Query().Get("nativeLang")
	targetLang := r.URL.Query().Get("targetLang")
	offset := 0
	if rawOff := strings.TrimSpace(r.URL.Query().Get("offset")); rawOff != "" {
		_, _ = fmt.Sscanf(rawOff, "%d", &offset)
	}
	entry := resolveDailyVocab(sarvamKey(), nativeLang, targetLang, offset)
	writeJSON(w, http.StatusOK, entry)
}

func evaluateVocabPronunciation(targetWord, transcript, nativeCode, targetCode string) VocabCheckResponse {
	cleanTarget := strings.TrimSpace(targetWord)
	cleanSpoken := strings.TrimSpace(transcript)
	nativeSpec := resolveLanguage(nativeCode, "hi-IN")
	targetSpec := resolveLanguage(targetCode, "en-IN")

	if cleanSpoken == "" {
		return VocabCheckResponse{
			Clear:         false,
			Transcript:    "",
			TargetWord:    cleanTarget,
			AccuracyPct:   0,
			Feedback:      "Couldn't catch audio clearly — hold closer to the mic and try once more!",
			Tip:           "Speak clearly for 1–2 seconds.",
			Parts:         []VocabPart{{Text: cleanTarget, Status: "retry"}},
			PointsAwarded: 0,
			Engine:        "local",
		}
	}

	tWords := tokenizeWordsLower(cleanTarget)
	sWords := tokenizeWordsLower(cleanSpoken)
	exactHit := false
	fuzzyHit := false
	for _, sw := range sWords {
		for _, tw := range tWords {
			if sw == tw {
				exactHit = true
			} else if isFuzzyWordMatch(tw, sw) {
				fuzzyHit = true
			}
		}
	}

	// Group base characters with trailing Unicode combining marks (e.g. Indic matras/halant) so chips render cleanly
	splitGraphemes := func(txt string) []string {
		var out []string
		var cur strings.Builder
		for _, r := range strings.ToLower(txt) {
			if r == ' ' || r == '-' {
				continue
			}
			if (unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Me, r)) && cur.Len() > 0 {
				cur.WriteRune(r)
			} else {
				if cur.Len() > 0 {
					out = append(out, cur.String())
					cur.Reset()
				}
				cur.WriteRune(r)
			}
		}
		if cur.Len() > 0 {
			out = append(out, cur.String())
		}
		return out
	}

	tClusters := splitGraphemes(cleanTarget)
	sClusters := splitGraphemes(cleanSpoken)
	sSpokenLower := strings.ToLower(cleanSpoken)

	// Match target syllable/grapheme clusters monotonically against spoken clusters so dropped endings
	// or repeated consonants (e.g. "பரவாயில" vs "பரவாயில்லை") are caught accurately instead of false 100%.
	parts := make([]VocabPart, 0, len(tClusters))
	clearCount := 0
	sCursor := 0
	for _, cl := range tClusters {
		matched := false
		if exactHit {
			matched = true
		} else {
			clSkel := consonantSkeleton(cl)
			for k := sCursor; k < len(sClusters); k++ {
				sc := sClusters[k]
				scSkel := consonantSkeleton(sc)
				// Exact syllable match, or ASCII single-letter vowel tolerance when full cluster matches length
				if sc == cl {
					matched = true
					sCursor = k + 1
					break
				}
				// Allow consonant-only match ONLY for Latin or short single-rune clusters with identical combining structure
				if clSkel != "" && clSkel == scSkel && len([]rune(sc)) == len([]rune(cl)) && len(cl) == len([]rune(cl)) {
					matched = true
					sCursor = k + 1
					break
				}
			}
		}
		if matched {
			clearCount++
			parts = append(parts, VocabPart{Text: cl, Status: "clear"})
		} else {
			parts = append(parts, VocabPart{Text: cl, Status: "retry"})
		}
	}

	acc := 0
	if len(parts) > 0 {
		acc = (clearCount * 100) / len(parts)
	}
	if exactHit || strings.TrimSpace(strings.ToLower(cleanTarget)) == sSpokenLower {
		acc = 100
	} else if fuzzyHit && acc >= 80 && acc < 88 {
		acc = 85
	}

	isClear := exactHit || (acc >= 80)
	feedback := fmt.Sprintf("Nice! \"%s\" sounded clear.", cleanTarget)
	tip := fmt.Sprintf("Great %s pronunciation — tap Save to keep it in your deck!", targetSpec.Name)
	pts := 10
	if nativeSpec.Code == "hi-IN" && isClear {
		feedback = fmt.Sprintf("Shabaash! \"%s\" bilkul saaf sunai diya.", cleanTarget)
	}
	if !isClear {
		pts = 0
		feedback = fmt.Sprintf("We heard \"%s\" instead of \"%s\".", cleanSpoken, cleanTarget)
		tip = "Slow down slightly on the highlighted yellow sounds and try once more."
		if nativeSpec.Code == "hi-IN" {
			feedback = fmt.Sprintf("Hume \"%s\" ke bajaye \"%s\" sunai diya.", cleanTarget, cleanSpoken)
			tip = "Peeli highlighted dhwaniyon par thoda ruk kar saaf bolein."
		}
	}

	return VocabCheckResponse{
		Clear:         isClear,
		Transcript:    cleanSpoken,
		TargetWord:    cleanTarget,
		AccuracyPct:   acc,
		Feedback:      feedback,
		Tip:           tip,
		Parts:         parts,
		PointsAwarded: pts,
		Engine:        "saaras:v4",
	}
}

func handleVocabCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !checkSarvamBudget(w, r, 6) {
		return
	}

	var targetWord, userText, nativeLang, targetLang string
	var audioBytes []byte
	var audioName, audioMime string

	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid form"})
			return
		}
		rawPayload := r.FormValue("payload")
		var p struct {
			TargetWord string `json:"targetWord"`
			UserText   string `json:"userText"`
			NativeLang string `json:"nativeLang"`
			TargetLang string `json:"targetLang"`
		}
		if rawPayload != "" {
			_ = json.Unmarshal([]byte(rawPayload), &p)
		}
		targetWord, userText, nativeLang, targetLang = p.TargetWord, p.UserText, p.NativeLang, p.TargetLang
		if fh, hdr, err := r.FormFile("file"); err == nil {
			defer fh.Close()
			audioBytes, _ = io.ReadAll(io.LimitReader(fh, 6<<20))
			audioName = hdr.Filename
			audioMime = hdr.Header.Get("Content-Type")
		}
	} else {
		var p struct {
			TargetWord string `json:"targetWord"`
			UserText   string `json:"userText"`
			NativeLang string `json:"nativeLang"`
			TargetLang string `json:"targetLang"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		targetWord, userText, nativeLang, targetLang = p.TargetWord, p.UserText, p.NativeLang, p.TargetLang
	}

	key := sarvamKey()
	if len(audioBytes) > 400 && key != "" {
		if stt, _, err := transcribeSarvamAudio(key, audioBytes, audioName, audioMime); err == nil && strings.TrimSpace(stt) != "" {
			userText = stt
			debitSarvamBudget(w, r, calcSTTCostPaise(len(audioBytes)))
		}
	}

	res := evaluateVocabPronunciation(targetWord, userText, nativeLang, targetLang)
	if key == "" {
		res.Engine = "local"
	}
	writeJSON(w, http.StatusOK, res)
}
