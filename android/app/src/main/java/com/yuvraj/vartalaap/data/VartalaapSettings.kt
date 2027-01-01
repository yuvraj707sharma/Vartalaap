package com.yuvraj.vartalaap.data

import android.content.Context
import android.content.SharedPreferences

enum class AiBrainProvider {
    SARVAM,
    GEMINI
}

data class LanguageSpec(
    val code: String,
    val name: String,
    val nativeLabel: String,
    val femaleSpeaker: String,
    val sttCode: String = code
) {
    fun greeting(userName: String, hasResume: Boolean): String {
        val cleanName = userName.trim().ifBlank { "friend" }
        return when (code) {
            "hi-IN" -> if (hasResume) {
                "नमस्ते $cleanName! मैंने आपका रिज़्यूमे पढ़ लिया है। बताओ, आज आप कोई नई भाषा बिल्कुल बेसिक से सीखना चाहते हो, या अपने इंटरव्यू की प्रैक्टिस शुरू करें?"
            } else {
                "नमस्ते $cleanName! मैं वार्तालाप हूँ। बताओ, आज आप कौन-सी भाषा बिल्कुल बेसिक से सीखना चाहते हो, या इंटरव्यू की तैयारी करना चाहते हो?"
            }
            "bn-IN" -> if (hasResume) {
                "নমস্কার $cleanName! আমি আপনার রিজিউমে পড়েছি। আজ কি একদম বেসিক থেকে নতুন ভাষা শিখবেন, নাকি ইন্টারভিউ প্র্যাকটিস শুরু করবেন?"
            } else {
                "নমস্কার $cleanName! আমি বার্তালাপ। আজ আপনি কোন ভাষা একদম শুরু থেকে শিখতে চান, নাকি ইন্টারভিউয়ের প্রস্তুতি নিতে চান?"
            }
            "ta-IN" -> if (hasResume) {
                "வணக்கம் $cleanName! உங்கள் ரெஸ்யூமை பார்த்துவிட்டேன். இன்று அடிப்படை நிலையிலிருந்து புதிய மொழி கற்கலாமா, அல்லது நேர்முகத் தேர்வு பயிற்சி தொடங்கலாமா?"
            } else {
                "வணக்கம் $cleanName! நான் வர்தாலாப். இன்று எந்த மொழியை அடிப்படையிலிருந்து கற்க விரும்புகிறீர்கள், அல்லது நேர்முகத் தேர்விற்கு தயாராகலாமா?"
            }
            "te-IN" -> if (hasResume) {
                "నమస్కారం $cleanName! మీ రెజ్యూమ్ చూశాను. ఈరోజు బేసిక్స్ నుండి కొత్త భాష నేర్చుకుందామా, లేక ఇంటర్వ్యూ ప్రాక్టీస్ మొదలుపెడదామా?"
            } else {
                "నమస్కారం $cleanName! నేను వర్తాలాప్. ఈరోజు మీరు ఏ భాషను బేసిక్స్ నుండి నేర్చుకోవాలనుకుంటున్నారు, లేక ఇంటర్వ్యూకి సిద్ధమవుతారా?"
            }
            "mr-IN" -> if (hasResume) {
                "नमस्कार $cleanName! मी तुमचा रिझ्युमे वाचला आहे. आज आपण अगदी बेसिकपासून नवीन भाषा शिकायची, की मुलाखतीचा सराव सुरू करायचा?"
            } else {
                "नमस्कार $cleanName! मी वार्तालाप आहे. आज तुम्हाला कोणती भाषा अगदी सुरुवातीपासून शिकायची आहे, की मुलाखतीची तयारी करायची आहे?"
            }
            "gu-IN" -> if (hasResume) {
                "નમસ્તે $cleanName! મેં તમારું રિઝ્યુમે વાંચ્યું છે. આજે આપણે એકદમ બેઝિકથી નવી ભાષા શીખીએ, કે ઇન્ટરવ્યૂની પ્રેક્ટિસ શરૂ કરીએ?"
            } else {
                "નમસ્તે $cleanName! હું વાર્તાલાપ છું. આજે તમે કઈ ભાષા એકદમ શરૂઆતથી શીખવા માંગો છો, કે ઇન્ટરવ્યૂની તૈયારી કરવી છે?"
            }
            "kn-IN" -> if (hasResume) {
                "ನಮಸ್ಕಾರ $cleanName! ನಾನು ನಿಮ್ಮ ರೆಸ್ಯೂಮ್ ಓದಿದ್ದೇನೆ. ಇಂದು ಮೂಲದಿಂದ ಹೊಸ ಭಾಷೆ ಕಲಿಯೋಣವಾ, ಅಥವಾ ಸಂದರ್ಶನ ಅಭ್ಯಾಸ ಶುರು ಮಾಡೋಣವಾ?"
            } else {
                "ನಮಸ್ಕಾರ $cleanName! ನಾನು ವರ್ತಾಲಾಪ್. ಇಂದು ನೀವು ಯಾವ ಭಾಷೆಯನ್ನು ಮೂಲದಿಂದ ಕಲಿಯಲು ಬಯಸುತ್ತೀರಿ, ಅಥವಾ ಸಂದರ್ಶನಕ್ಕೆ ತಯಾರಿ ಮಾಡುತ್ತೀರಾ?"
            }
            "ml-IN" -> if (hasResume) {
                "നമസ്കാരം $cleanName! ഞാൻ നിങ്ങളുടെ റെസ്യൂമെ കണ്ടു. ഇന്ന് അടിസ്ഥാനത്തിൽ നിന്ന് പുതിയ ഭാഷ പഠിക്കണോ, അതോ ഇന്റർവ്യൂ പരിശീലനം തുടങ്ങണോ?"
            } else {
                "നമസ്കാരം $cleanName! ഞാൻ വർത്താലാപ് ആണ്. ഇന്ന് ഏത് ഭാഷയാണ് തുടക്കം മുതൽ പഠിക്കേണ്ടത്, അതോ ഇന്റർവ്യൂ തയ്യാറെടുപ്പ് വേണോ?"
            }
            "pa-IN" -> if (hasResume) {
                "ਸਤ ਸ੍ਰੀ ਅਕਾਲ $cleanName! ਮੈਂ ਤੁਹਾਡਾ ਰੈਜ਼ਿਊਮੇ ਪੜ੍ਹ ਲਿਆ ਹੈ। ਅੱਜ ਬਿਲਕੁਲ ਬੇਸਿਕ ਤੋਂ ਨਵੀਂ ਭਾਸ਼ਾ ਸਿੱਖਣੀ ਹੈ, ਜਾਂ ਇੰਟਰਵਿਊ ਦੀ ਪ੍ਰੈਕਟਿਸ ਸ਼ੁਰੂ ਕਰੀਏ?"
            } else {
                "ਸਤ ਸ੍ਰੀ ਅਕਾਲ $cleanName! ਮੈਂ ਵਾਰਤਾਲਾਪ ਹਾਂ। ਅੱਜ ਤੁਸੀਂ ਕਿਹੜੀ ਭਾਸ਼ਾ ਬਿਲਕੁਲ ਸ਼ੁਰੂ ਤੋਂ ਸਿੱਖਣਾ ਚਾਹੁੰਦੇ ਹੋ, ਜਾਂ ਇੰਟਰਵਿਊ ਦੀ ਤਿਆਰੀ ਕਰਨੀ ਹੈ?"
            }
            "od-IN" -> if (hasResume) {
                "ନମସ୍କାର $cleanName! ମୁଁ ଆପଣଙ୍କ ରିଜ୍ୟୁମେ ପଢ଼ିସାରିଛି। ଆଜି ବେସିକ୍ ରୁ ନୂଆ ଭାଷା ଶିଖିବା, ନା ଇଣ୍ଟରଭ୍ୟୁ ଅଭ୍ୟାସ ଆରମ୍ଭ କରିବା?"
            } else {
                "ନମସ୍କାର $cleanName! ମୁଁ ବାର୍ତ୍ତାଳାପ। ଆଜି ଆପଣ କେଉଁ ଭାଷା ମୂଳରୁ ଶିଖିବାକୁ ଚାହୁଁଛନ୍ତି, ନା ଇଣ୍ଟରଭ୍ୟୁ ପାଇଁ ପ୍ରସ୍ତୁତ ହେବେ?"
            }
            else -> if (hasResume) {
                "Hi $cleanName, I have gone through your resume. Would you like to start interview practice from your experience, or learn a new language step by step from the basics?"
            } else {
                "Hi $cleanName, welcome to Vartalaap. Tell me what language you want to learn from the very basics, or let me know if you want to practice for an interview today."
            }
        }
    }
}

data class ConversationTurn(
    val isUser: Boolean,
    val text: String
)

class VartalaapSettings(context: Context) {
    private val prefs: SharedPreferences =
        context.getSharedPreferences("vartalaap_voice_prefs", Context.MODE_PRIVATE)

    var onboarded: Boolean
        get() = prefs.getBoolean(KEY_ONBOARDED, false)
        set(value) = prefs.edit().putBoolean(KEY_ONBOARDED, value).apply()

    var userName: String
        get() = prefs.getString(KEY_NAME, "")?.trim().orEmpty()
        set(value) = prefs.edit().putString(KEY_NAME, value.trim()).apply()

    var nativeLangCode: String
        get() = prefs.getString(KEY_NATIVE_LANG, "hi-IN") ?: "hi-IN"
        set(value) = prefs.edit().putString(KEY_NATIVE_LANG, value).apply()

    var aiBrain: AiBrainProvider
        get() = if (prefs.getString(KEY_AI_BRAIN, "SARVAM") == "GEMINI") {
            AiBrainProvider.GEMINI
        } else {
            AiBrainProvider.SARVAM
        }
        set(value) = prefs.edit().putString(KEY_AI_BRAIN, value.name).apply()

    var sarvamApiKey: String
        get() = prefs.getString(KEY_SARVAM_KEY, "")?.trim().orEmpty()
        set(value) = prefs.edit().putString(KEY_SARVAM_KEY, value.trim()).apply()

    var geminiApiKey: String
        get() = prefs.getString(KEY_GEMINI_KEY, "")?.trim().orEmpty()
        set(value) = prefs.edit().putString(KEY_GEMINI_KEY, value.trim()).apply()

    var geminiModel: String
        get() = prefs.getString(KEY_GEMINI_MODEL, "gemini-3.1-flash-lite")?.trim().orEmpty()
            .ifEmpty { "gemini-3.1-flash-lite" }
        set(value) = prefs.edit().putString(KEY_GEMINI_MODEL, value.trim()).apply()

    var resumeText: String
        get() = prefs.getString(KEY_RESUME_TEXT, "")?.trim().orEmpty()
        set(value) = prefs.edit().putString(KEY_RESUME_TEXT, value.trim().take(4500)).apply()

    var resumeFileName: String
        get() = prefs.getString(KEY_RESUME_NAME, "")?.trim().orEmpty()
        set(value) = prefs.edit().putString(KEY_RESUME_NAME, value.trim()).apply()

    var silenceHangoverMs: Long
        get() = prefs.getLong(KEY_SILENCE_MS, 1150L).coerceIn(700L, 2200L)
        set(value) = prefs.edit().putLong(KEY_SILENCE_MS, value.coerceIn(700L, 2200L)).apply()

    fun nativeSpec(): LanguageSpec = findLanguage(nativeLangCode)

    companion object {
        private const val KEY_ONBOARDED = "onboarded"
        private const val KEY_NAME = "user_name"
        private const val KEY_NATIVE_LANG = "native_lang"
        private const val KEY_AI_BRAIN = "ai_brain"
        private const val KEY_SARVAM_KEY = "sarvam_key"
        private const val KEY_GEMINI_KEY = "gemini_key"
        private const val KEY_GEMINI_MODEL = "gemini_model"
        private const val KEY_RESUME_TEXT = "resume_text"
        private const val KEY_RESUME_NAME = "resume_name"
        private const val KEY_SILENCE_MS = "silence_ms"

        val SUPPORTED_LANGUAGES = listOf(
            LanguageSpec("hi-IN", "Hindi", "हिन्दी", "ishita_enhi_companion"),
            LanguageSpec("en-IN", "English", "English", "aparna_en_edtech"),
            LanguageSpec("bn-IN", "Bengali", "বাংলা", "roopa_bn_conversational"),
            LanguageSpec("ta-IN", "Tamil", "தமிழ்", "nila_ta_customer"),
            LanguageSpec("te-IN", "Telugu", "తెలుగు", "kavitha_te_conversation"),
            LanguageSpec("mr-IN", "Marathi", "मराठी", "ishita_mr_conversational"),
            LanguageSpec("gu-IN", "Gujarati", "ગુજરાતી", "pooja_gu_conversational"),
            LanguageSpec("kn-IN", "Kannada", "ಕನ್ನಡ", "chaitra_kn_conversation"),
            LanguageSpec("ml-IN", "Malayalam", "മലയാളം", "anagha_ml_companion"),
            LanguageSpec("pa-IN", "Punjabi", "ਪੰਜਾਬੀ", "harpreet_pa_narration"),
            LanguageSpec("od-IN", "Odia", "ଓଡ଼ିଆ", "rashmita_or_companion", sttCode = "or-IN")
        )

        fun findLanguage(code: String): LanguageSpec =
            SUPPORTED_LANGUAGES.firstOrNull { it.code == code } ?: SUPPORTED_LANGUAGES.first()
    }
}
