package com.yuvraj.vartalaap.network

object SentenceChunker {
    fun popCompleteSentences(buf: StringBuilder): List<String> {
        val out = mutableListOf<String>()
        while (true) {
            var splitIdx = -1
            for (i in 0 until buf.length) {
                val c = buf[i]
                val isTerminal = c == '.' || c == '!' || c == '?' || c == '।' || c == '\n'
                if (!isTerminal) continue
                if (c == '.' && i + 1 < buf.length && !buf[i + 1].isWhitespace()) continue

                val candidate = buf.substring(0, i + 1).trim()
                if (candidate.length >= 12 || c == '?' || c == '!' || c == '।' || c == '\n') {
                    splitIdx = i + 1
                    break
                }
            }
            if (splitIdx <= 0) break
            val sentence = cleanForSpeech(buf.substring(0, splitIdx))
            buf.delete(0, splitIdx)
            if (sentence.isNotBlank()) {
                out.add(sentence)
            }
        }
        return out
    }

    fun cleanForSpeech(raw: String): String =
        raw.replace("**", "")
            .replace("__", "")
            .replace("`", "")
            .replace("*", "")
            .replace("#", "")
            .replace(Regex("\\s+"), " ")
            .trim()
}
