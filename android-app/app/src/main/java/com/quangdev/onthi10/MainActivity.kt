package com.quangdev.onthi10

import android.app.Activity
import android.app.AlertDialog
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.print.PrintManager
import android.speech.tts.TextToSpeech
import android.webkit.WebView
import android.webkit.WebViewClient
import android.text.Editable
import android.text.InputType
import android.text.TextWatcher
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import android.widget.Toast
import org.json.JSONArray
import org.json.JSONObject
import java.text.Normalizer
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone
import java.time.LocalDate
import kotlin.math.max
import kotlin.math.min
import kotlin.math.round

// QuangDev Ôn Thi 10 v0.6 — bản Android cho học sinh, offline hoàn toàn.
// Dữ liệu nhúng trong assets (topics.json + questions.json, cùng schema bản Windows).
// Tiến độ lưu SharedPreferences; xuất/nhập JSON đồng bộ với Windows (xem màn Đồng bộ).

data class Topic(
    val id: String, val subject: String, val name: String, val theory: String,
    val formulas: List<String>, val exQ: String, val exA: String,
    val errors: List<String>, val tips: List<String>
)

data class GuideSection(
    val id: String, val group: String, val title: String, val icon: String,
    val keywords: String, val body: String
)
data class Question(
    val id: String, val subject: String, val topic: String, val level: String,
    val type: String, val question: String, val options: List<String>,
    val answer: String, val explanation: String,
    // Trường mở rộng v0.2 (tùy chọn; câu cũ không có vẫn đọc bình thường)
    val passage: String = "", val groupId: String = "",
    val items: List<String> = emptyList(), val rubric: List<String> = emptyList()
)

data class SpecialistQuestion(
    val id: String, val type: String, val title: String, val prompt: String,
    val options: List<String>, val answer: String, val explanation: String,
    val points: Double, val rubric: List<String>
)
data class SpecialistExam(
    val id: String, val subject: String, val title: String, val topic: String,
    val difficulty: String, val timeMinutes: Int, val totalScore: Double,
    val structure: String, val questions: List<SpecialistQuestion>
)

class MainActivity : Activity() {
    private val navy = Color.rgb(15, 42, 84)
    private val navy2 = Color.rgb(27, 66, 128)
    private val accent = Color.rgb(245, 166, 35)
    private val bg = Color.rgb(238, 242, 248)
    private val ink = Color.rgb(26, 34, 48)
    private val muted = Color.rgb(96, 110, 130)
    private val green = Color.rgb(22, 138, 72)
    private val red = Color.rgb(198, 48, 49)

    private var topics: List<Topic> = emptyList()
    private var questions: List<Question> = emptyList()
    // v0.3: dữ liệu học thêm từ assets/study.json
    private var vocab: List<JSONObject> = emptyList()
    private var literature: List<JSONObject> = emptyList()
    private var listeningItems: List<ListeningItem> = emptyList()
    private var guideSections: List<GuideSection> = emptyList() // v0.7.1 hướng dẫn tích hợp
    private var specialistExams: List<SpecialistExam> = emptyList() // v0.8 đề chuyên nâng cao
    private var currentScreenTitle = ""
    private lateinit var root: LinearLayout
    private lateinit var scroll: ScrollView
    private var backAction: (() -> Unit)? = null

    // ---- tiến độ (lưu SharedPreferences dạng JSON) ----
    private var attempts = JSONArray()          // các lượt làm bài
    private var wrong = JSONObject()            // questionId -> số lần sai
    private var marked = mutableSetOf<String>() // câu đánh dấu khó
    private var topicStats = JSONObject()       // "subject/topic" -> [đúng, tổng]
    private var review = JSONObject()           // questionId -> {nextReview: epochDay, stage: 0..2} ôn ngắt quãng 1/3/7 ngày
    private var flashProgress = JSONObject()    // v0.3 cardId -> {stage, known, nextReview: epochDay, reviews}
    private var listeningLog = JSONArray()      // v0.3 lịch sử nghe {item_id, mode, ratio, at}
    private var essayLog = JSONArray()          // v0.6 lịch sử bài văn đã chấm
    private var speakingLog = JSONArray()       // v0.6 lịch sử luyện nói
    private var specialistLog = JSONArray()    // v0.8 tiến độ đề chuyên
    private var studentName = ""
    // v0.4: hồ sơ lộ trình (tiến độ cũ chưa có: mặc định trống/8 điểm)
    private var examDate = ""
    private var targetToan = 0.0
    private var targetVan = 0.0
    private var targetAnh = 0.0
    private var dailyGoalMin = 60
    private var reminderAt = ""

    // ---- phiên làm bài ----
    private class Session(
        val kind: String,           // luyen | test-nhanh | thi-thu | lam-lai
        val title: String,
        val subject: String,
        val topic: String,
        val qs: List<Question>,
        val immediate: Boolean,     // chấm ngay từng câu (luyện) hay cuối bài
        val limitSec: Int           // 0 = không bấm giờ
    ) {
        var idx = 0
        val given = HashMap<String, String>()
        val points = HashMap<String, Double>()   // điểm đạt /1 cho từng câu đã chấm
        val graded = HashSet<String>()
        val startedAt = System.currentTimeMillis()
        var remainSec = limitSec
        var finished = false
        // v0.4: bài giáo viên giao
        var assignmentCode = ""
        var assignmentTitle = ""
        var className = ""
    }
    private var session: Session? = null
    private val handler = Handler(Looper.getMainLooper())
    private var timerTv: TextView? = null
    private val tick = object : Runnable {
        override fun run() {
            val s = session ?: return
            if (s.finished || s.limitSec <= 0) return
            s.remainSec--
            timerTv?.text = "⏱ " + fmtTime(max(0, s.remainSec))
            if (s.remainSec <= 0) {
                Toast.makeText(this@MainActivity, "Hết giờ! Bài được nộp tự động.", Toast.LENGTH_LONG).show()
                finishSession()
            } else handler.postDelayed(this, 1000)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        loadData()
        loadProgress()
        scroll = ScrollView(this)
        scroll.setBackgroundColor(bg)
        root = LinearLayout(this)
        root.orientation = LinearLayout.VERTICAL
        root.setPadding(dp(16), dp(16), dp(16), dp(28))
        scroll.addView(root)
        setContentView(scroll)
        scheduleReminder()
        showHome()
        maybeTour()
    }

    override fun onDestroy() { handler.removeCallbacks(tick); tts?.stop(); tts?.shutdown(); super.onDestroy() }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        val s = session
        if (s != null && !s.finished) {
            AlertDialog.Builder(this)
                .setTitle("Thoát bài đang làm?")
                .setMessage("Bài chưa nộp sẽ không được tính điểm.")
                .setPositiveButton("Thoát") { _, _ -> endSession(); showHome() }
                .setNegativeButton("Làm tiếp", null).show()
            return
        }
        val b = backAction
        if (b != null) b() else super.onBackPressed()
    }

    // ================= dữ liệu =================
    private fun readAsset(name: String): String =
        assets.open(name).bufferedReader(Charsets.UTF_8).use { it.readText() }

    private fun JSONArray.strings(): List<String> = (0 until length()).map { optString(it) }

    private fun loadData() {
        try {
            val ta = JSONArray(readAsset("topics.json"))
            topics = (0 until ta.length()).map {
                val o = ta.getJSONObject(it)
                val ex = o.optJSONObject("example") ?: JSONObject()
                Topic(
                    o.optString("id"), o.optString("subject"), o.optString("name"),
                    o.optString("theory"), o.optJSONArray("formulas")?.strings() ?: emptyList(),
                    ex.optString("q"), ex.optString("a"),
                    o.optJSONArray("errors")?.strings() ?: emptyList(),
                    o.optJSONArray("tips")?.strings() ?: emptyList()
                )
            }
            val qa = JSONArray(readAsset("questions.json"))
            questions = (0 until qa.length()).map {
                val o = qa.getJSONObject(it)
                Question(
                    o.optString("id"), o.optString("subject"), o.optString("topic"),
                    o.optString("level"), o.optString("type"), o.optString("question"),
                    o.optJSONArray("options")?.strings() ?: emptyList(),
                    o.optString("answer"), o.optString("explanation"),
                    o.optString("passage"), o.optString("group_id"),
                    o.optJSONArray("items")?.strings() ?: emptyList(),
                    o.optJSONArray("rubric")?.strings() ?: emptyList()
                )
            }
            val study = JSONObject(readAsset("study.json"))
            val va = study.optJSONArray("vocab") ?: JSONArray()
            vocab = (0 until va.length()).map { va.getJSONObject(it) }
            val la = study.optJSONArray("literature") ?: JSONArray()
            literature = (0 until la.length()).map { la.getJSONObject(it) }
            val li = study.optJSONArray("listening") ?: JSONArray()
            listeningItems = (0 until li.length()).map {
                val o = li.getJSONObject(it)
                ListeningItem(o.optString("id"), o.optString("title"), o.optString("level"),
                    o.optString("text"), o.optString("cloze"), o.optString("answer"))
            }
        } catch (e: Exception) {
            topics = emptyList(); questions = emptyList()
        }
        try {
            val g = JSONObject(readAsset("guide.json"))
            val ga = g.optJSONArray("sections") ?: JSONArray()
            guideSections = (0 until ga.length()).map {
                val o = ga.getJSONObject(it)
                GuideSection(o.optString("id"), o.optString("group"), o.optString("title"),
                    o.optString("icon"), o.optString("keywords"), o.optString("body"))
            }
        } catch (e: Exception) { guideSections = emptyList() }
        try {
            val sp = JSONObject(readAsset("specialist.json"))
            val ea = sp.optJSONArray("exams") ?: JSONArray()
            specialistExams = (0 until ea.length()).map {
                val o = ea.getJSONObject(it)
                val qa = o.optJSONArray("questions") ?: JSONArray()
                SpecialistExam(o.optString("id"), o.optString("subject"),
                    o.optString("title"), o.optString("topic"), o.optString("difficulty"),
                    o.optInt("time_minutes"), o.optDouble("total_score"), o.optString("structure"),
                    (0 until qa.length()).map { qi ->
                        val q = qa.getJSONObject(qi)
                        SpecialistQuestion(q.optString("id"), q.optString("type"),
                            q.optString("title"), q.optString("prompt"),
                            q.optJSONArray("options")?.strings() ?: emptyList(),
                            q.optString("answer"), q.optString("explanation"),
                            q.optDouble("points"),
                            q.optJSONArray("rubric")?.strings() ?: emptyList())
                    })
            }
        } catch (e: Exception) { specialistExams = emptyList() }
    }

    private fun loadProgress() {
        val raw = getSharedPreferences("onthi10", MODE_PRIVATE).getString("progress", null) ?: return
        try {
            val o = JSONObject(raw)
            attempts = o.optJSONArray("attempts") ?: JSONArray()
            wrong = o.optJSONObject("wrong") ?: JSONObject()
            topicStats = o.optJSONObject("topic_stats") ?: JSONObject()
            review = o.optJSONObject("review") ?: JSONObject()   // tiến độ cũ (v0.1) chưa có: mặc định trống
            flashProgress = o.optJSONObject("flash") ?: JSONObject()       // v0.3, cũ chưa có: trống
            listeningLog = o.optJSONArray("listening") ?: JSONArray()      // v0.3, cũ chưa có: trống
            essayLog = o.optJSONArray("essay_log") ?: JSONArray()          // v0.6, cũ chưa có: trống
            speakingLog = o.optJSONArray("speaking_log") ?: JSONArray()    // v0.6, cũ chưa có: trống
            specialistLog = o.optJSONArray("specialist_log") ?: JSONArray() // v0.8, cũ chưa có: trống
            studentName = o.optString("student_name")
            examDate = o.optString("exam_date")
            targetToan = o.optDouble("target_toan"); targetVan = o.optDouble("target_van")
            targetAnh = o.optDouble("target_anh")
            dailyGoalMin = o.optInt("daily_goal_min", 60)
            reminderAt = o.optString("reminder_at")
            val m = o.optJSONArray("marked") ?: JSONArray()
            marked = (0 until m.length()).map { m.optString(it) }.toMutableSet()
        } catch (e: Exception) { /* dữ liệu hỏng: bắt đầu mới */ }
    }

    private fun saveProgress() {
        val o = JSONObject()
        o.put("attempts", attempts); o.put("wrong", wrong)
        o.put("topic_stats", topicStats); o.put("student_name", studentName)
        o.put("review", review)
        o.put("flash", flashProgress); o.put("listening", listeningLog)
        o.put("essay_log", essayLog); o.put("speaking_log", speakingLog)
        o.put("specialist_log", specialistLog)
        o.put("exam_date", examDate)
        o.put("target_toan", targetToan); o.put("target_van", targetVan); o.put("target_anh", targetAnh)
        o.put("daily_goal_min", dailyGoalMin); o.put("reminder_at", reminderAt)
        o.put("marked", JSONArray(marked.toList()))
        getSharedPreferences("onthi10", MODE_PRIVATE).edit()
            .putString("progress", o.toString()).apply()
    }

    private fun recordAnswer(q: Question, pts: Double) {
        val key = q.subject + "/" + q.topic
        val arr = topicStats.optJSONArray(key) ?: JSONArray().put(0).put(0)
        arr.put(0, arr.optInt(0) + if (pts >= 0.99) 1 else 0)
        arr.put(1, arr.optInt(1) + 1)
        topicStats.put(key, arr)
        if (pts < 0.99) wrong.put(q.id, wrong.optInt(q.id) + 1)
        else if (wrong.has(q.id)) {
            val c = wrong.optInt(q.id) - 1
            if (c <= 0) wrong.remove(q.id) else wrong.put(q.id, c)
        }
        updateReviewSchedule(q, pts)
        saveProgress()
    }

    // ---- ôn câu sai ngắt quãng 1 / 3 / 7 ngày ----
    // Sai: stage 0, ôn lại sau 1 ngày. Đúng khi đang trong lịch: stage tăng,
    // hẹn sau 3 ngày (stage 1) rồi 7 ngày (stage 2); đúng tiếp thì tốt nghiệp
    // (rời lịch). Sai bất cứ lúc nào: reset về stage 0 / 1 ngày.
    private fun todayEpochDay(): Long = LocalDate.now().toEpochDay()
    private fun fmtEpochDay(d: Long): String =
        LocalDate.ofEpochDay(d).format(java.time.format.DateTimeFormatter.ofPattern("dd/MM/yyyy"))

    private fun updateReviewSchedule(q: Question, pts: Double) {
        val today = todayEpochDay()
        if (pts < 0.99) {
            review.put(q.id, JSONObject().put("nextReview", today + 1).put("stage", 0))
        } else {
            val cur = review.optJSONObject(q.id) ?: return   // chưa từng sai: không đưa vào lịch
            when (cur.optInt("stage", 0)) {
                0 -> review.put(q.id, JSONObject().put("nextReview", today + 3).put("stage", 1))
                1 -> review.put(q.id, JSONObject().put("nextReview", today + 7).put("stage", 2))
                else -> review.remove(q.id)                  // đã nhớ qua mốc 7 ngày
            }
        }
    }

    private fun dueReviewQuestions(): List<Question> {
        val today = todayEpochDay()
        return questions.filter {
            val r = review.optJSONObject(it.id)
            r != null && r.optLong("nextReview", Long.MAX_VALUE) <= today
        }.sortedBy { review.optJSONObject(it.id)?.optLong("nextReview") ?: Long.MAX_VALUE }
    }

    private fun reviewInfoText(q: Question): String {
        val r = review.optJSONObject(q.id) ?: return ""
        val d = r.optLong("nextReview", 0L)
        val stage = r.optInt("stage", 0)
        val whenTxt = if (d <= todayEpochDay()) "đến hạn ôn hôm nay" else "ôn lại ngày ${fmtEpochDay(d)}"
        return " • 🔁 $whenTxt (mốc ${listOf(1, 3, 7).getOrElse(stage) { 7 }} ngày)"
    }

    // ================= tiện ích giao diện =================
    private fun dp(v: Int) = (v * resources.displayMetrics.density).toInt()

    private fun bgRound(color: Int, radius: Int = 14): GradientDrawable {
        val d = GradientDrawable(); d.setColor(color); d.cornerRadius = dp(radius).toFloat(); return d
    }

    private fun tv(text: String, size: Float = 16f, color: Int = ink, bold: Boolean = false): TextView {
        val t = TextView(this); t.text = text; t.textSize = size; t.setTextColor(color)
        if (bold) t.typeface = Typeface.DEFAULT_BOLD
        t.setLineSpacing(0f, 1.25f)
        return t
    }

    private fun space(h: Int = 10): View {
        val v = View(this); v.layoutParams = LinearLayout.LayoutParams(-1, dp(h)); return v
    }

    private fun card(): LinearLayout {
        val c = LinearLayout(this); c.orientation = LinearLayout.VERTICAL
        c.background = bgRound(Color.WHITE); c.setPadding(dp(16), dp(14), dp(16), dp(14))
        val lp = LinearLayout.LayoutParams(-1, -2); lp.bottomMargin = dp(12); c.layoutParams = lp
        c.elevation = dp(2).toFloat()
        return c
    }

    private fun btn(text: String, primary: Boolean = true, onClick: () -> Unit): Button {
        val b = Button(this); b.text = text; b.textSize = 16f; b.isAllCaps = false
        b.background = bgRound(if (primary) navy else Color.rgb(221, 228, 240), 12)
        b.setTextColor(if (primary) Color.WHITE else navy)
        b.setPadding(dp(14), dp(12), dp(14), dp(12))
        val lp = LinearLayout.LayoutParams(-1, -2); lp.bottomMargin = dp(10); b.layoutParams = lp
        b.setOnClickListener { onClick() }
        return b
    }

    private fun header(title: String, sub: String = "") {
        currentScreenTitle = title
        val h = LinearLayout(this); h.orientation = LinearLayout.VERTICAL
        h.background = bgRound(navy, 18); h.setPadding(dp(18), dp(16), dp(18), dp(16))
        val lp = LinearLayout.LayoutParams(-1, -2); lp.bottomMargin = dp(14); h.layoutParams = lp
        h.addView(tv(title, 22f, Color.WHITE, true))
        if (sub.isNotEmpty()) { h.addView(space(4)); h.addView(tv(sub, 14f, Color.rgb(191, 209, 235))) }
        root.addView(h)
        if (!title.contains("Hướng dẫn")) {
            root.addView(btn("❓ Trợ giúp màn hình này", false) { helpHere() })
        }
    }

    private fun clear(back: (() -> Unit)?) {
        handler.removeCallbacks(tick); timerTv = null
        root.removeAllViews(); backAction = back; scroll.scrollTo(0, 0)
    }

    private fun subjectName(s: String) = when (s) {
        "toan" -> "Toán"; "van" -> "Ngữ văn"; "anh" -> "Tiếng Anh"; else -> s
    }
    private fun subjectIcon(s: String) = when (s) {
        "toan" -> "➗"; "van" -> "📖"; "anh" -> "🔤"; else -> "📚"
    }
    private fun levelName(l: String) = when (l) {
        "nhan-biet" -> "Nhận biết"; "thong-hieu" -> "Thông hiểu"
        "van-dung" -> "Vận dụng"; "van-dung-cao" -> "Vận dụng cao"; else -> l
    }
    private fun topicName(id: String) = topics.firstOrNull { it.id == id }?.name ?: id
    private fun fmtTime(sec: Int) = "%d:%02d".format(sec / 60, sec % 60)
    private fun fmtScore(v: Double) = (round(v * 10) / 10).toString().replace(".0", "")

    // ================= màn hình chính =================
    private fun showHome() {
        session = null
        clear(null)
        val hello = if (studentName.isNotBlank()) "Chào $studentName! " else ""
        header("🎓 QuangDev Ôn Thi 10",
            hello + "Ôn thi vào lớp 10: Toán • Ngữ văn • Tiếng Anh\n" +
                "${topics.size} chuyên đề • ${questions.size} câu hỏi • học offline")
        if (questions.isEmpty()) {
            val c = card(); c.addView(tv("⚠️ Chưa có dữ liệu câu hỏi trong bản này.", 16f, red, true)); root.addView(c)
        }
        // tóm tắt tiến độ
        var done = 0; var right = 0
        for (k in topicStats.keys()) {
            val a = topicStats.optJSONArray(k) ?: continue
            right += a.optInt(0); done += a.optInt(1)
        }
        val c = card()
        c.addView(tv("📈 Tiến độ của em", 17f, navy, true)); c.addView(space(6))
        c.addView(tv(
            if (done == 0) "Chưa làm câu nào. Bắt đầu luyện theo chuyên đề nhé!"
            else "Đã làm $done câu • đúng $right (${right * 100 / max(1, done)}%) • " +
                "${attempts.length()} lượt bài • sổ câu sai: ${wrong.length()} câu • đánh dấu: ${marked.size} câu" +
                (if (dueReviewQuestions().isNotEmpty()) " • 🔁 ${dueReviewQuestions().size} câu đến hạn ôn hôm nay" else "")))
        root.addView(c)

        root.addView(tv("Học kiến thức & luyện theo chuyên đề", 17f, navy, true)); root.addView(space(8))
        for (s in listOf("toan", "van", "anh")) {
            val nT = topics.count { it.subject == s }
            val nQ = questions.count { it.subject == s }
            root.addView(btn("${subjectIcon(s)}  ${subjectName(s)}  —  $nT chuyên đề • $nQ câu") { showTopics(s) })
        }
        root.addView(space(4))
        root.addView(tv("Kiểm tra", 17f, navy, true)); root.addView(space(8))
        root.addView(btn("⚡ Test nhanh 15 phút (15 câu)") { showQuickPick() })
        root.addView(btn("📝 Thi thử bấm giờ — cấu trúc tham khảo Chung/Hà Nội/TP.HCM/Đà Nẵng", false) { showExamPick() })
        root.addView(btn("🚀 Nâng cấp v0.9 — đề theo tỉnh, AI gia sư, chấm ảnh, lộ trình 30/60/90, hội thoại Anh") { showV09() })
        root.addView(btn("🎓 Đề chuyên nâng cao — 60 đề/môn Toán, Văn, Anh cho học sinh thi chuyên") { showSpecialist() })
        root.addView(btn("🗂 Kho đề mẫu tỉnh/năm — Hà Nội/TP.HCM/Đà Nẵng (tự biên soạn theo cấu trúc tham khảo)", false) { showExamBank() })
        root.addView(space(4))
        root.addView(tv("Học thuộc & nghe", 17f, navy, true)); root.addView(space(8))
        root.addView(btn("🃏 Flashcard — công thức Toán • từ vựng Anh • dẫn chứng Văn (ôn 1/3/7 ngày)") { showFlashHome() })
        root.addView(btn("🎧 Nghe tiếng Anh — chép chính tả + điền từ (giọng đọc của máy)", false) { showListeningHome() })
        root.addView(btn("✍️ Chấm bài văn theo tiêu chí — Gemini AI (cần key/mạng) hoặc offline theo rubric") { showEssayHome() })
        root.addView(btn("🎤 Luyện nói tiếng Anh — nghe mẫu, ghi âm, chấm phát âm từng từ", false) { showSpeakingHome() })
        root.addView(btn("🖨 Sổ tay công thức & phiếu bài tập — in/chia sẻ (đáp án trang cuối)", false) { showPrintHome() })
        root.addView(space(4))
        root.addView(tv("Ôn lại & theo dõi", 17f, navy, true)); root.addView(space(8))
        val due = dueReviewQuestions()
        root.addView(btn("🔁 Ôn câu đến hạn hôm nay (${due.size}) — ngắt quãng 1/3/7 ngày",
            due.isNotEmpty()) { showReviewDue() })
        root.addView(btn("❌ Sổ câu sai (${wrong.length()}) — làm lại", false) { showWrongBook() })
        root.addView(btn("⭐ Câu đã đánh dấu (${marked.size})", false) { showMarked() })
        root.addView(btn("🗺 Lộ trình cá nhân hoá — điểm yếu, mục tiêu từng môn, kế hoạch tuần") { showRoadmap() })
        root.addView(btn("📋 Bài giáo viên giao — nhập mã bài QDOT1.…") { showAssignmentCode() })
        root.addView(btn("🏫 Phòng thi trực tuyến & thi đấu 1-1 — nhập mã + địa chỉ máy chủ (cùng Wi-Fi)") { showArena() })
        root.addView(btn("📨 Báo cáo tuần cho phụ huynh — chia sẻ qua Zalo/email", false) {
            shareText("Báo cáo ôn thi lớp 10", parentReportText())
        })
        root.addView(btn("📊 Biểu đồ mạnh / yếu & lịch sử bài làm", false) { showProgress() })
        root.addView(btn("📖 Hướng dẫn sử dụng chi tiết — từng bước mọi tính năng") { showGuide() })
        root.addView(btn("🔄 Đồng bộ tiến độ với máy tính (Windows)", false) { showSync() })
        root.addView(btn("👤 Tên học sinh" + if (studentName.isNotBlank()) ": $studentName" else "", false) { editName() })
        root.addView(space(6))
        root.addView(tv("QuangDev Ôn Thi 10 v0.9.0 • Trợ lý Thơm AI • Dữ liệu lưu ngay trên điện thoại, không cần mạng.",
            12f, muted))
    }

    // ================= v0.9: 10 nâng cấp =================
    private var v09HwSubject = "toan"
    private var v09HwPrompt = ""
    private var v09HwResult: LinearLayout? = null
    private val reqV09Image = 9009

    private fun v09Card(title: String, body: String): LinearLayout {
        val c = card(); c.addView(tv(title, 17f, navy, true)); c.addView(space(6))
        if (body.isNotBlank()) { c.addView(tv(body)); c.addView(space(6)) }
        root.addView(c); return c
    }

    private fun v09PredictionText(): String {
        val bySubj = mutableMapOf<String, MutableList<Double>>()
        for (i in 0 until attempts.length()) {
            val a = attempts.optJSONObject(i) ?: continue
            val s = a.optString("subject"); if (s.isBlank()) continue
            bySubj.getOrPut(s) { mutableListOf() }.add(a.optDouble("score10"))
        }
        if (bySubj.isEmpty()) return "Chưa có lượt thi thử/làm bài để dự đoán điểm. Làm vài đề thi thử trước nhé."
        val sb = StringBuilder()
        for (s in listOf("toan", "van", "anh")) {
            val list = bySubj[s] ?: continue
            var wsum = 0.0; var w = 0.0
            list.forEachIndexed { idx, v -> val weight = idx + 1.0; wsum += v * weight; w += weight }
            val pred = wsum / w
            val margin = if (list.size >= 5) 0.7 else if (list.size >= 3) 1.0 else 1.5
            sb.append("${subjectName(s)}: dự đoán ${fmtScore(pred)}/10 " +
                "(khoảng ${fmtScore(max(0.0, pred - margin))}–${fmtScore(min(10.0, pred + margin))}, " +
                "từ ${list.size} lượt, ưu tiên bài gần đây)\n")
        }
        sb.append("Điểm dự đoán chỉ để tham khảo ôn tập, không phải cam kết kết quả thi thật.")
        return sb.toString()
    }

    private fun showV09() {
        clear { showHome() }
        header("🚀 Nâng cấp v0.9", "10 tính năng mới cho học sinh, phụ huynh và giáo viên.\n" +
            "AI dùng key/proxy tự nhập trong mục Chấm văn; app không nhúng API key.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })

        val c1 = v09Card("1️⃣ Đề thi thử theo tỉnh + điểm dự đoán",
            v09PredictionText() + "\n\nCấu trúc mô phỏng tham khảo, không phải cấu trúc chính thức của Sở GD&ĐT.")
        val provinces = listOf(
            ExamStructure("Cần Thơ", "Mô phỏng tham khảo", mapOf("toan" to 25, "van" to 12, "anh" to 40), mapOf("toan" to 120, "van" to 120, "anh" to 60)),
            ExamStructure("Hải Phòng", "Mô phỏng tham khảo", mapOf("toan" to 25, "van" to 12, "anh" to 40), mapOf("toan" to 120, "van" to 120, "anh" to 60)),
            ExamStructure("Nghệ An", "Mô phỏng tham khảo", mapOf("toan" to 25, "van" to 12, "anh" to 40), mapOf("toan" to 120, "van" to 120, "anh" to 60)),
            ExamStructure("Thanh Hóa", "Mô phỏng tham khảo", mapOf("toan" to 25, "van" to 12, "anh" to 40), mapOf("toan" to 120, "van" to 120, "anh" to 60)),
            ExamStructure("Đồng Nai", "Mô phỏng tham khảo", mapOf("toan" to 25, "van" to 12, "anh" to 40), mapOf("toan" to 120, "van" to 120, "anh" to 60)),
            ExamStructure("Khánh Hòa", "Mô phỏng tham khảo", mapOf("toan" to 25, "van" to 12, "anh" to 40), mapOf("toan" to 120, "van" to 120, "anh" to 60)))
        c1.addView(btn("📝 Thi thử theo tỉnh (Chung/Hà Nội/TP.HCM/Đà Nẵng + tỉnh khác)") {
            clear { showV09() }; header("📝 Đề theo tỉnh", "Chọn tỉnh/cấu trúc tham khảo rồi chọn môn.")
            root.addView(btn("⬅ Nâng cấp v0.9", false) { showV09() })
            for (st in examStructures + provinces) {
                val cc = card(); cc.addView(tv("Cấu trúc tham khảo: ${st.name}", 17f, navy, true)); cc.addView(space(4))
                cc.addView(tv(listOf("toan", "van", "anh").joinToString("  •  ") {
                    "${subjectName(it)} ${st.counts[it]} câu/${st.minutes[it]}′" }))
                cc.addView(space(6)); cc.addView(btn("Chọn ${st.name}") { showExamSubjects(st) })
                root.addView(cc)
            }
        })

        val wrongQs = questions.filter { wrong.has(it.id) }.sortedByDescending { wrong.optInt(it.id) }
        val c2 = v09Card("2️⃣ AI gia sư từng câu + bài tương tự",
            if (wrongQs.isEmpty()) "Chưa có câu sai. Làm bài luyện/thi thử, câu sai sẽ hiện ở đây để hỏi gia sư."
            else "Chọn một câu sai: gợi ý mức 1/2 không lộ đáp án, mức 3 mới xem lời giải; kèm bài tương tự cùng chuyên đề/dạng.")
        for (q in wrongQs.take(8)) {
            c2.addView(tv("• ${subjectName(q.subject)} — ${topicName(q.topic)}: ${q.question.take(120)}"))
            c2.addView(btn("🧑‍🏫 Gia sư câu này", false) { showV09Tutor(q) })
            c2.addView(space(4))
        }

        val c3 = v09Card("3️⃣ Chấm bài viết tay bằng ảnh (Toán/Văn)",
            "Chụp rõ nét, đủ sáng, thẳng trang giấy. Ảnh chỉ xử lý trong bộ nhớ, không lưu vào app. " +
            "Có key Gemini riêng thì AI vision chấm; chưa có key sẽ hiện rubric tự chấm.")
        val hwPrompt = EditText(this); hwPrompt.hint = "Đề bài (ví dụ: Giải phương trình… / Nghị luận về…)"; hwPrompt.textSize = 16f
        c3.addView(hwPrompt); c3.addView(space(6))
        val hwResult = LinearLayout(this); hwResult.orientation = LinearLayout.VERTICAL
        for (s in listOf("toan", "van")) {
            c3.addView(btn("📷 Chọn ảnh bài ${subjectName(s)} để chấm", s == "toan") {
                v09HwSubject = s; v09HwPrompt = hwPrompt.text.toString(); v09HwResult = hwResult
                val i = Intent(Intent.ACTION_GET_CONTENT); i.type = "image/*"
                try { startActivityForResult(i, reqV09Image) }
                catch (e: Exception) { Toast.makeText(this, "Máy không mở được thư viện ảnh.", Toast.LENGTH_LONG).show() }
            })
        }
        c3.addView(hwResult)

        val c4 = v09Card("4️⃣ Lộ trình 30/60/90 ngày",
            "Đếm ngược ngày thi, ưu tiên chuyên đề yếu + câu sai đến hạn, kiểm tra định kỳ mỗi tuần, nhắc học theo giờ đã đặt.")
        for (d in listOf(30, 60, 90)) {
            c4.addView(btn("📅 Lộ trình $d ngày", d == 60) { showV09Plan(d) })
        }
        c4.addView(btn("🗺 Lộ trình cá nhân hoá + hồ sơ mục tiêu", false) { showRoadmap() })

        val c5 = v09Card("5️⃣ Ngân hàng câu sai — đúng 3 lần liên tiếp",
            "Câu sai gom theo chuyên đề/dạng bài. Ôn đúng tăng chuỗi, sai reset về 0; đủ 3 lần đúng liên tiếp mới tốt nghiệp khỏi hàng đợi.")
        c5.addView(btn("🔁 Mở hàng đợi ôn câu sai (${wrongQs.size} câu)") { showV09WrongStreak() })

        val c6 = v09Card("6️⃣ Phòng thi thật chống gian lận",
            "Vào phòng thi qua máy chủ Windows: trang thi tự ghi chuyển tab/mất focus/thoát toàn màn hình/copy/dán/chuột phải, " +
            "vượt ngưỡng tự nộp, giáo viên xem nhật ký + xếp hạng lớp. Không khóa được hệ điều hành hay điện thoại thứ hai.")
        c6.addView(btn("🏫 Vào phòng thi trực tuyến") { showArena() })

        val c7 = v09Card("7️⃣ Nghe/nói/hội thoại tiếng Anh nâng cao",
            "Nghe nhiều tốc độ 0.6×–1.25×, chấm phát âm từng từ, hội thoại theo chủ đề (AI khi có key/proxy, kịch bản offline khi chưa có).")
        c7.addView(btn("🎧 Nghe tiếng Anh nhiều tốc độ") { showListeningHome() })
        c7.addView(btn("🎤 Luyện nói + chấm từng từ", false) { showSpeakingHome() })
        c7.addView(btn("💬 Hội thoại tiếng Anh theo chủ đề", false) { showV09Conversation() })

        val c8 = v09Card("8️⃣ Báo cáo phụ huynh/giáo viên nâng cao",
            parentReportText() + "\n\nGửi qua Zalo/email bằng nút chia sẻ; bản Windows gửi tự động email/Telegram theo cấu hình.")
        c8.addView(btn("📨 Chia sẻ báo cáo (Zalo/email)") { shareText("Báo cáo ôn thi lớp 10", parentReportText()) })

        val c9 = v09Card("9️⃣ Giáo viên nhập đề + trộn đề + in phiếu",
            "Dán nội dung đề dạng text/CSV (Câu 1. … A. B. C. D. Đáp án: B) để tách câu hỏi, trộn đề và chia sẻ/in phiếu + đáp án riêng. " +
            "Nhập Word/Excel/PDF đầy đủ ở bản Windows mục Nâng cấp v0.9.")
        c9.addView(btn("🧑‍🏫 Nhập đề giáo viên (dán text)") { showV09Teacher() })

        val c10 = v09Card("🔟 Gói bản quyền + cập nhật đề hằng tháng",
            "• Gói học sinh: 1 học sinh, luyện/thi thử/lộ trình — giá gợi ý 99.000đ/năm (chờ chốt)\n" +
            "• Gói giáo viên: lớp học, phòng thi, nhập đề, báo cáo — giá gợi ý 299.000đ/năm (chờ chốt)\n" +
            "• Gói trung tâm: nhiều giáo viên/lớp, máy chủ AI, cập nhật đề hằng tháng — giá gợi ý 999.000đ/năm (chờ chốt)\n" +
            "Bản DEV dùng khóa thử; bắt buộc đổi khóa chính thức + keystore riêng trước khi bán. " +
            "Gói đề tháng nhập ở bản Windows (JSON + checksum SHA256) rồi đồng bộ tiến độ/câu hỏi sang điện thoại.")
        c10.addView(btn("🔄 Đồng bộ với máy tính (Windows)", false) { showSync() })
    }

    private fun showV09Tutor(q: Question) {
        clear { showV09() }
        val t = topics.firstOrNull { it.id == q.topic }
        header("🧑‍🏫 AI gia sư", "${subjectName(q.subject)} — ${topicName(q.topic)} • ${typeName(q.type)}")
        root.addView(btn("⬅ Nâng cấp v0.9", false) { showV09() })
        val c = card(); c.addView(tv(q.question, 17f, ink, true)); c.addView(space(6))
        q.options.forEachIndexed { i, o -> c.addView(tv("${'A' + i}. ${stripLetter(o)}")) }
        root.addView(c)
        val out = LinearLayout(this); out.orientation = LinearLayout.VERTICAL; root.addView(out)
        fun show(level: Int) {
            out.removeAllViews(); val cc = card()
            cc.addView(tv("Gợi ý mức $level", 17f, navy, true)); cc.addView(space(6))
            when (level) {
                1 -> {
                    cc.addView(tv("Định hướng: xác định dạng bài ${typeName(q.type)}, gạch dữ kiện đã cho và điều cần tìm."))
                    t?.errors?.take(3)?.forEach { cc.addView(tv("• Lỗi thường gặp: $it")) }
                    cc.addView(tv("Chưa lộ đáp án — em thử làm lại rồi xem mức 2 nếu vẫn bí."))
                }
                2 -> {
                    cc.addView(tv(t?.theory?.take(900) ?: "Ôn lại lý thuyết chuyên đề ${topicName(q.topic)}."))
                    t?.formulas?.take(5)?.forEach { cc.addView(tv("• $it")) }
                    t?.tips?.take(3)?.forEach { cc.addView(tv("💡 $it")) }
                }
                else -> {
                    cc.addView(tv("Đáp án: ${answerDisplay(q)}", 17f, green, true)); cc.addView(space(6))
                    cc.addView(tv(q.explanation.ifBlank { "Xem lại lý thuyết chuyên đề và làm bài tương tự bên dưới." }))
                }
            }
            out.addView(cc)
        }
        root.addView(btn("Gợi ý mức 1 (không lộ đáp án)", false) { show(1) })
        root.addView(btn("Gợi ý mức 2 (lý thuyết/công thức)", false) { show(2) })
        root.addView(btn("Mức 3 — xem đáp án + giải thích") { show(3) })
        val similar = questions.filter { it.id != q.id && it.subject == q.subject &&
            (it.topic == q.topic || it.type == q.type) }
            .sortedByDescending { (if (it.topic == q.topic) 2 else 0) + (if (it.type == q.type) 1 else 0) }
            .take(10)
        if (similar.isNotEmpty())
            root.addView(btn("✏️ Luyện ${similar.size} bài tương tự") {
                startSession(Session("luyen", "Bài tương tự: ${topicName(q.topic)}", q.subject, q.topic, similar, true, 0))
            })
    }

    private fun v09Streaks(): JSONObject {
        val raw = getSharedPreferences("onthi10", MODE_PRIVATE).getString("v09_streak", "{}") ?: "{}"
        return try { JSONObject(raw) } catch (e: Exception) { JSONObject() }
    }
    private fun saveV09Streaks(o: JSONObject) {
        getSharedPreferences("onthi10", MODE_PRIVATE).edit().putString("v09_streak", o.toString()).apply()
    }

    private fun showV09WrongStreak() {
        clear { showV09() }
        header("🔁 Câu sai — đúng 3 lần liên tiếp", "Trả lời đúng tăng chuỗi; sai reset. Đủ 3/3 thì câu tốt nghiệp khỏi hàng đợi.")
        root.addView(btn("⬅ Nâng cấp v0.9", false) { showV09() })
        val streaks = v09Streaks()
        val qs = questions.filter { wrong.has(it.id) }.sortedByDescending { wrong.optInt(it.id) }
        if (qs.isEmpty()) {
            val c = card(); c.addView(tv("Chưa có câu sai nào. Làm bài luyện/thi thử trước nhé!")); root.addView(c); return
        }
        for (q in qs.take(30)) {
            val c = card()
            c.addView(tv("${subjectName(q.subject)} — ${topicName(q.topic)} • chuỗi đúng ${streaks.optInt(q.id)}/3 • sai ${wrong.optInt(q.id)} lần",
                14f, muted, true)); c.addView(space(4))
            c.addView(tv(q.question, 16f, ink, true)); c.addView(space(6))
            val input = EditText(this)
            input.hint = if (q.options.isNotEmpty()) "Gõ A/B/C/D" else "Gõ đáp án của em"; input.textSize = 16f
            c.addView(input); c.addView(space(6))
            val result = LinearLayout(this); result.orientation = LinearLayout.VERTICAL
            c.addView(btn("✔ Nộp ôn") {
                val given = input.text.toString().trim()
                val ok = if (q.options.isNotEmpty())
                    given.uppercase(Locale.ROOT) == correctLetter(q) || normalize(given) == normalize(q.answer)
                else gradeObjective(q, given) >= 0.99
                val st = v09Streaks()
                if (ok) {
                    val n = st.optInt(q.id) + 1
                    if (n >= 3) { st.remove(q.id); wrong.remove(q.id) } else st.put(q.id, n)
                    saveV09Streaks(st); saveProgress()
                    result.removeAllViews()
                    result.addView(tv(if (n >= 3) "🎓 Đúng 3 lần liên tiếp — câu này đã tốt nghiệp!"
                        else "✅ Đúng! Chuỗi $n/3 — ôn tiếp lần sau nhé.", 16f, green, true))
                } else {
                    st.put(q.id, 0); saveV09Streaks(st)
                    result.removeAllViews()
                    result.addView(tv("❌ Chưa đúng, chuỗi reset về 0/3. Đáp án: ${answerDisplay(q)}\n${q.explanation}",
                        16f, red, true))
                }
            })
            c.addView(result); root.addView(c)
        }
    }

    private fun showV09Plan(days: Int) {
        clear { showV09() }
        val left = daysLeftExam()
        header("📅 Lộ trình $days ngày",
            (if (left >= 0) "Còn $left ngày đến ngày thi ($examDate). " else "Chưa đặt ngày thi — lộ trình tính từ hôm nay. ") +
            "Mỗi ngày khoảng ${if (dailyGoalMin > 0) dailyGoalMin else 60} phút" +
            if (reminderAt.isNotBlank()) ", nhắc học lúc $reminderAt." else ".")
        root.addView(btn("⬅ Nâng cấp v0.9", false) { showV09() })
        val weak = weakestTopicsKt().filter { it.third }.take(6)
        val c = card(); c.addView(tv("🎯 Ưu tiên chuyên đề yếu", 17f, navy, true)); c.addView(space(6))
        if (weak.isEmpty()) c.addView(tv("Chưa đủ dữ liệu điểm yếu — luyện đều 3 môn, làm test nhanh để app đánh giá."))
        for ((t, st, _) in weak) c.addView(tv("• ${subjectName(t.subject)} — ${t.name}: ${st.correct}/${st.total} đúng"))
        root.addView(c)
        val weeks = (days + 6) / 7
        for (w in 1..weeks) {
            val phase = when {
                w == weeks -> "Tuần cuối: thi thử + rà câu sai, ngủ đủ giấc"
                w > weeks * 2 / 3 -> "Nước rút: đề theo tỉnh + chuyên đề yếu"
                w > weeks / 3 -> "Tăng tốc: luyện dạng bài + flashcard + nghe/nói"
                else -> "Xây nền: kiến thức + luyện theo chuyên đề"
            }
            val cc = card()
            cc.addView(tv("Tuần $w — $phase", 16f, navy, true)); cc.addView(space(4))
            cc.addView(tv("• 5 ngày học chuyên đề yếu + câu sai đến hạn\n" +
                "• 1 ngày kiểm tra định kỳ (test nhanh/thi thử 1 môn)\n" +
                "• 1 ngày ôn flashcard, nghe/nói Anh, nghỉ nhẹ"))
            root.addView(cc)
        }
        root.addView(btn("🗺 Kế hoạch 7 ngày chi tiết + hồ sơ mục tiêu") { showRoadmap() })
    }

    private fun showV09Conversation() {
        clear { showV09() }
        header("💬 Hội thoại tiếng Anh", "Trả lời bằng tiếng Anh. Có key/proxy AI thì chấm văn AI dùng cùng cấu hình; " +
            "ở đây là kịch bản offline + gợi ý trả lời để luyện mọi lúc.")
        root.addView(btn("⬅ Nâng cấp v0.9", false) { showV09() })
        val topicsConv = listOf(
            Triple("School", "What is your favourite subject at school?", "My favourite subject is English because it is useful."),
            Triple("Family", "How many people are there in your family?", "There are four people in my family."),
            Triple("Hobbies", "What do you do in your free time?", "In my free time, I like reading books and playing football."),
            Triple("Environment", "How can we protect the environment?", "We can plant trees and save water."),
            Triple("Technology", "How do you use the Internet for studying?", "I use the Internet to look up words and watch lessons."),
            Triple("Hometown", "What is your hometown famous for?", "My hometown is famous for its beautiful river."),
            Triple("Dream job", "What job do you want in the future?", "I want to be a teacher in the future."),
            Triple("Health", "What do you do to stay healthy?", "I exercise every day and eat vegetables."),
            Triple("Travel", "Where would you like to travel?", "I would like to travel to Da Lat with my family."))
        for ((name, q, sample) in topicsConv) {
            val c = card(); c.addView(tv("$name", 17f, navy, true)); c.addView(space(4))
            c.addView(tv("🤖 $q", 16f, ink, true)); c.addView(space(6))
            val input = EditText(this); input.hint = "Trả lời bằng tiếng Anh…"; input.textSize = 16f
            c.addView(input); c.addView(space(6))
            val out = LinearLayout(this); out.orientation = LinearLayout.VERTICAL
            c.addView(btn("🔊 Nghe câu hỏi", false) { speakEn(q, 0.9f) })
            c.addView(btn("✔ Gửi trả lời") {
                val msg = input.text.toString().trim()
                out.removeAllViews()
                val tips = mutableListOf<String>()
                if (msg.isBlank()) tips.add("Em chưa trả lời — thử câu mẫu bên dưới nhé.")
                else {
                    if (!msg[0].isUpperCase()) tips.add("Nhớ viết hoa chữ đầu câu.")
                    if (!msg.endsWith(".") && !msg.endsWith("!") && !msg.endsWith("?")) tips.add("Nhớ dấu chấm cuối câu.")
                    if (msg.split(Regex("\\s+")).size < 4) tips.add("Trả lời dài hơn một chút (thêm because…).")
                    if (tips.isEmpty()) tips.add("Tốt lắm! Câu rõ ràng, đúng cấu trúc cơ bản.")
                }
                out.addView(tv(tips.joinToString("\n") + "\n\nCâu mẫu: $sample", 16f, navy))
                c.addView(btn("🔊 Nghe câu mẫu", false) { speakEn(sample, 0.9f) })
            })
            c.addView(out); root.addView(c)
        }
    }

    private fun showV09Teacher() {
        clear { showV09() }
        header("🧑‍🏫 Giáo viên nhập đề", "Dán đề dạng text/CSV: mỗi câu bắt đầu “Câu 1.”, lựa chọn A. B. C. D., dòng “Đáp án: B”.\n" +
            "Word/Excel/PDF nhập đầy đủ ở bản Windows.")
        root.addView(btn("⬅ Nâng cấp v0.9", false) { showV09() })
        val c = card()
        val input = EditText(this); input.hint = "Câu 1. 2 + 2 = ?\nA. 3\nB. 4\nC. 5\nD. 6\nĐáp án: B"
        input.minLines = 8; input.maxLines = 16; input.textSize = 15f
        c.addView(input); c.addView(space(8))
        val out = LinearLayout(this); out.orientation = LinearLayout.VERTICAL
        c.addView(btn("✂️ Tách câu hỏi + trộn đề") {
            val raw = input.text.toString()
            val blocks = raw.split(Regex("(?im)^\\s*(?:Câu|Cau|Question)\\s*\\d+\\s*[.):-]\\s*"))
                .map { it.trim() }.filter { it.isNotBlank() }
            out.removeAllViews()
            if (blocks.isEmpty()) {
                out.addView(tv("Chưa tách được câu nào — kiểm tra mẫu “Câu 1.” ở đầu mỗi câu.", 16f, red, true))
            } else {
                val sb = StringBuilder("PHIẾU ĐỀ — QuangDev Ôn Thi 10\n\n")
                val ans = StringBuilder("ĐÁP ÁN RIÊNG\n\n")
                blocks.shuffled().forEachIndexed { i, b ->
                    val answerLine = Regex("(?im)^\\s*(?:Đáp án|Dap an|Answer)\\s*[:.-]\\s*(.+)$").find(b)
                    val body = b.replace(Regex("(?im)^\\s*(?:Đáp án|Dap an|Answer)\\s*[:.-].*$"), "").trim()
                    sb.append("Câu ${i + 1}. $body\n\n")
                    ans.append("Câu ${i + 1}: ${answerLine?.groupValues?.get(1)?.trim() ?: "(chưa có đáp án)"}\n")
                }
                out.addView(tv("✅ Tách được ${blocks.size} câu, đã trộn thứ tự.", 16f, green, true)); out.addView(space(6))
                out.addView(btn("📨 Chia sẻ/in phiếu đề") { shareText("Phiếu đề QuangDev Ôn Thi 10", sb.toString()) })
                out.addView(btn("🔑 Chia sẻ đáp án riêng", false) { shareText("Đáp án QuangDev Ôn Thi 10", ans.toString()) })
            }
        })
        c.addView(out); root.addView(c)
    }

    private fun gradeHandwritingImage(uri: Uri) {
        val result = v09HwResult
        fun show(text: String, color: Int = ink) {
            handler.post {
                result?.removeAllViews(); result?.addView(space(6))
                result?.addView(tv(text, 16f, color))
            }
        }
        val rubric = if (v09HwSubject == "van")
            "Rubric tự chấm Văn (/10): nội dung 3 • cấu trúc 2 • dẫn chứng 2 • diễn đạt 2 • chính tả 1.\n" +
            "Checklist: mở/thân/kết rõ, luận điểm + dẫn chứng, chữ dễ đọc, dấu câu, không tẩy xóa nhiều."
        else
            "Rubric tự chấm Toán (/10): hiểu đề/phương pháp 3 • biến đổi/tính toán 3 • trình bày từng bước 2 • kết luận/đơn vị 2.\n" +
            "Checklist: ghi điều kiện, mỗi bước một dòng, kiểm tra dấu/đơn vị, khoanh đáp số cuối."
        val key = loadGeminiKeyKt()
        if (key.isBlank() || aiModeKt() == "proxy") {
            show("Chưa có key Gemini riêng (proxy chỉ hỗ trợ văn bản) nên chưa chấm ảnh bằng AI được.\n" +
                "Nhập key trong mục Chấm văn rồi thử lại, hoặc tự chấm theo rubric:\n\n$rubric\n\n" +
                "Ảnh không được lưu vào app.", navy)
            return
        }
        show("Đang gửi ảnh cho Gemini vision chấm… (ảnh không lưu vào app)", navy)
        Thread {
            try {
                val bytes = contentResolver.openInputStream(uri)?.use { it.readBytes() }
                    ?: throw Exception("Không đọc được ảnh")
                if (bytes.size > 6 * 1024 * 1024) throw Exception("Ảnh quá 6 MB — chụp lại nhỏ hơn nhé")
                val mime = contentResolver.getType(uri) ?: "image/jpeg"
                if (mime !in listOf("image/jpeg", "image/png", "image/webp"))
                    throw Exception("Chỉ hỗ trợ ảnh JPEG/PNG/WebP")
                val b64 = android.util.Base64.encodeToString(bytes, android.util.Base64.NO_WRAP)
                val prompt = "Bạn là giáo viên ${subjectName(v09HwSubject)} lớp 9 Việt Nam. Chấm bài viết tay trong ảnh. " +
                    "Đề bài: ${v09HwPrompt.ifBlank { "(đọc đề trong ảnh nếu có)" }}. " +
                    "Trả lời tiếng Việt: điểm /10, nhận xét, lỗi từng bước, gợi ý sửa, checklist trình bày. " +
                    "Ghi rõ đây là điểm AI tham khảo."
                val body = JSONObject().put("contents", JSONArray().put(JSONObject().put("parts",
                    JSONArray()
                        .put(JSONObject().put("text", prompt))
                        .put(JSONObject().put("inline_data", JSONObject()
                            .put("mime_type", mime).put("data", b64))))))
                val conn = java.net.URL("https://generativelanguage.googleapis.com/v1beta/models/" +
                    geminiModelKt() + ":generateContent").openConnection() as java.net.HttpURLConnection
                conn.requestMethod = "POST"; conn.connectTimeout = 30000; conn.readTimeout = 90000
                conn.setRequestProperty("Content-Type", "application/json")
                conn.setRequestProperty("x-goog-api-key", key); conn.doOutput = true
                conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
                val code = conn.responseCode
                val raw = (if (code == 200) conn.inputStream else conn.errorStream)
                    ?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: ""
                if (code != 200) throw Exception("Gemini lỗi $code — kiểm tra key/mạng/hạn mức")
                val text = JSONObject(raw).optJSONArray("candidates")?.optJSONObject(0)
                    ?.optJSONObject("content")?.optJSONArray("parts")?.optJSONObject(0)
                    ?.optString("text") ?: ""
                show(text.ifBlank { "Gemini không trả kết quả — chụp rõ nét hơn rồi thử lại." }, navy)
            } catch (e: Exception) {
                show("⚠️ ${e.message}\n\nTự chấm tạm theo rubric:\n$rubric", red)
            }
        }.start()
    }


    private fun editName() {
        val et = EditText(this); et.setText(studentName); et.hint = "Ví dụ: Nguyễn Văn A"
        AlertDialog.Builder(this).setTitle("Tên học sinh").setView(et)
            .setPositiveButton("Lưu") { _, _ ->
                studentName = et.text.toString().trim(); saveProgress(); showHome()
            }.setNegativeButton("Hủy", null).show()
    }

    // ================= v0.8: Đề chuyên nâng cao =================
    private fun specAuto(type: String) =
        type == "trac-nghiem" || type == "dien-dap-an" || type == "viet-lai-cau"

    private fun specBest(examId: String): Pair<Int, Double> {
        var n = 0; var best = 0.0
        for (i in 0 until specialistLog.length()) {
            val r = specialistLog.optJSONObject(i) ?: continue
            if (r.optString("exam_id") == examId) {
                n++; best = max(best, r.optDouble("score10"))
            }
        }
        return n to best
    }

    private fun showSpecialist(subject: String = "", query: String = "") {
        clear { showHome() }
        val counts = listOf("toan", "van", "anh").associateWith { s ->
            specialistExams.count { it.subject == s } }
        header("🎓 Đề chuyên nâng cao",
            "60 đề/môn cho học sinh thi chuyên • Toán ${counts["toan"]} • Văn ${counts["van"]} • Anh ${counts["anh"]}\n" +
            "Đề luyện tập gốc tự biên soạn, không phải đề thi chính thức. Đáp án + giải thích chỉ hiện sau khi nộp.")
        val search = EditText(this)
        search.hint = "Tìm theo chủ đề / tên đề (ví dụ: bất đẳng thức, nghị luận, reading)"
        search.setText(query)
        root.addView(search)
        root.addView(btn("🔎 Tìm đề") { showSpecialist(subject, search.text.toString()) })
        root.addView(btn("Tất cả 3 môn (${specialistExams.size} đề)", subject.isEmpty()) {
            showSpecialist("", query) })
        for (s in listOf("toan", "van", "anh")) {
            root.addView(btn("${subjectIcon(s)} ${subjectName(s)} — ${counts[s]} đề chuyên",
                subject == s) { showSpecialist(s, query) })
        }
        val q = normalize(query)
        val list = specialistExams.filter {
            (subject.isEmpty() || it.subject == subject) &&
            (q.isEmpty() || normalize(it.title + " " + it.topic + " " + it.structure).contains(q))
        }
        root.addView(tv("Đang hiện ${list.size} đề", 15f, muted, true)); root.addView(space(8))
        for (e in list) {
            val (n, best) = specBest(e.id)
            val c = card()
            c.addView(tv("${subjectIcon(e.subject)} ${e.title}", 17f, navy, true))
            c.addView(tv("Chủ đề: ${e.topic} • Mức độ: ${e.difficulty}\n" +
                "${e.questions.size} câu • ${e.timeMinutes} phút • thang ${fmtScore(e.totalScore)} điểm\n${e.structure}" +
                if (n > 0) "\n✅ Đã làm $n lần • cao nhất ${fmtScore(best)}/10" else "", 14f, muted))
            c.addView(space(6))
            c.addView(btn("Làm đề") { startSpecialist(e) })
            c.addView(btn("🖨 In / chia sẻ đề (không kèm đáp án)", false) {
                shareText(e.title, specialistPrintText(e, false)) })
            c.addView(btn("Đáp án + giải thích (in/chia sẻ riêng)", false) {
                AlertDialog.Builder(this).setTitle("Xem đáp án?")
                    .setMessage("Đáp án chỉ nên mở sau khi làm xong đề. Em chắc chắn muốn in/chia sẻ đáp án?")
                    .setPositiveButton("Mở đáp án") { _, _ ->
                        shareText("Đáp án " + e.title, specialistPrintText(e, true)) }
                    .setNegativeButton("Chưa", null).show()
            })
            root.addView(c)
        }
        if (list.isEmpty()) root.addView(tv("Không có đề khớp tìm kiếm.", 15f, muted))
    }

    private fun specialistPrintText(e: SpecialistExam, withAnswers: Boolean): String {
        val sb = StringBuilder()
        sb.append("QUANGDEV ÔN THI 10 — ĐỀ CHUYÊN NÂNG CAO\n${e.title}\n")
        sb.append("Môn: ${subjectName(e.subject)} • Chủ đề: ${e.topic} • Mức độ: ${e.difficulty}\n")
        sb.append("Thời gian: ${e.timeMinutes} phút • Thang điểm: ${fmtScore(e.totalScore)} • ${e.structure}\n")
        sb.append("Đề luyện tập gốc tự biên soạn, không phải đề thi chính thức.\n")
        e.questions.forEachIndexed { i, qq ->
            sb.append("\nCâu ${i + 1}. ${qq.title} (${fmtScore(qq.points)} điểm)\n${qq.prompt}\n")
            qq.options.forEachIndexed { j, opt ->
                sb.append("${"ABCD"[j]}. ${stripLetter(opt)}\n") }
        }
        if (withAnswers) {
            sb.append("\n\n===== ĐÁP ÁN & GIẢI THÍCH CHI TIẾT =====\n")
            e.questions.forEachIndexed { i, qq ->
                sb.append("\nCâu ${i + 1}. ${qq.title} (${fmtScore(qq.points)} điểm)\n")
                sb.append("Đáp án: ${qq.answer}\nGiải thích: ${qq.explanation}\n")
                if (qq.rubric.isNotEmpty())
                    sb.append("Tiêu chí chấm:\n" + qq.rubric.joinToString("\n") { "- $it" } + "\n")
            }
        }
        return sb.toString()
    }

    private fun startSpecialist(e: SpecialistExam) {
        clear { showSpecialist(e.subject) }
        header("🎓 ${e.title}",
            "${subjectName(e.subject)} • ${e.topic} • ${e.difficulty} • ${e.timeMinutes} phút • thang ${fmtScore(e.totalScore)}\n" +
            "Đáp án chỉ hiện sau khi nộp. Câu tự luận viết bài vào ô trống, nộp xong tự chấm theo tiêu chí.")
        val given = HashMap<String, String>()
        val startedAt = System.currentTimeMillis()
        e.questions.forEachIndexed { i, qq ->
            val c = card()
            c.addView(tv("Câu ${i + 1}. ${qq.title} (${fmtScore(qq.points)} điểm)" +
                if (specAuto(qq.type)) " • chấm tự động" else " • tự luận, tự chấm sau khi nộp",
                16f, navy, true))
            c.addView(space(4)); c.addView(tv(qq.prompt, 15f, ink)); c.addView(space(6))
            if (qq.type == "trac-nghiem" && qq.options.isNotEmpty()) {
                val optBtns = mutableListOf<Button>()
                qq.options.forEachIndexed { j, opt ->
                    val letter = "ABCD"[j].toString()
                    val b = btn("$letter. ${stripLetter(opt)}", false) {
                        given[qq.id] = letter
                        optBtns.forEachIndexed { k, ob ->
                            ob.background = bgRound(
                                if (k == j) Color.rgb(191, 219, 254) else Color.rgb(221, 228, 240), 12)
                        }
                    }
                    optBtns.add(b); c.addView(b)
                }
            } else {
                val et = EditText(this)
                et.hint = if (specAuto(qq.type)) "Nhập đáp án của em…"
                    else "Viết bài làm của em tại đây…"
                et.minLines = if (specAuto(qq.type)) 1 else 6
                et.gravity = Gravity.TOP
                et.addTextChangedListener(object : TextWatcher {
                    override fun afterTextChanged(s: Editable?) { given[qq.id] = s.toString() }
                    override fun beforeTextChanged(s: CharSequence?, a: Int, b: Int, c2: Int) {}
                    override fun onTextChanged(s: CharSequence?, a: Int, b: Int, c2: Int) {}
                })
                c.addView(et)
            }
            root.addView(c)
        }
        root.addView(btn("Nộp bài — xem đáp án & giải thích") {
            val dur = ((System.currentTimeMillis() - startedAt) / 1000).toInt()
            showSpecialistReview(e, given, dur)
        })
        root.addView(btn("Thoát đề (không lưu)", false) { showSpecialist(e.subject) })
    }

    private fun gradeSpecialistAuto(qq: SpecialistQuestion, given: String): Double {
        val g = given.trim()
        if (g.isEmpty()) return 0.0
        if (qq.type == "trac-nghiem")
            return if (g.uppercase() == qq.answer.trim().uppercase()) qq.points else 0.0
        val ng = normalize(g.trimEnd('.', '!', '?'))
        for (alt in qq.answer.split("|")) {
            if (ng == normalize(alt.trim().trimEnd('.', '!', '?'))) return qq.points
        }
        return 0.0
    }

    private fun showSpecialistReview(e: SpecialistExam, given: Map<String, String>, durSec: Int) {
        clear { showSpecialist(e.subject) }
        var auto = 0.0; var maxAuto = 0.0; var maxSelf = 0.0
        for (qq in e.questions) {
            if (specAuto(qq.type)) { auto += gradeSpecialistAuto(qq, given[qq.id] ?: ""); maxAuto += qq.points }
            else maxSelf += qq.points
        }
        header("Kết quả: ${e.title}",
            "Chấm tự động: ${fmtScore(auto)}/${fmtScore(maxAuto)}" +
            if (maxSelf > 0) " • Tự luận tối đa ${fmtScore(maxSelf)} điểm: đọc đáp án mẫu + tiêu chí, tự cho điểm rồi lưu."
            else " • Bấm Lưu kết quả để ghi vào tiến độ.")
        val selfInputs = HashMap<String, EditText>()
        e.questions.forEachIndexed { i, qq ->
            val c = card()
            val isAuto = specAuto(qq.type)
            val earned = if (isAuto) gradeSpecialistAuto(qq, given[qq.id] ?: "") else 0.0
            c.addView(tv("Câu ${i + 1}. ${qq.title} (${fmtScore(qq.points)} điểm)" +
                if (isAuto) (if (earned >= qq.points) " ✅ Đúng" else " ❌ Chưa đúng") else " ✍️ Tự luận",
                16f, navy, true))
            c.addView(space(4)); c.addView(tv(qq.prompt, 15f, ink))
            qq.options.forEachIndexed { j, opt ->
                val mark = if ("ABCD"[j].toString() == qq.answer.trim().uppercase()) " ✅" else ""
                c.addView(tv("${"ABCD"[j]}. ${stripLetter(opt)}$mark", 15f, ink))
            }
            c.addView(space(4))
            c.addView(tv("Bài làm của em: ${given[qq.id]?.ifBlank { "(bỏ trống)" } ?: "(bỏ trống)"}", 14f, muted))
            c.addView(tv("Đáp án: ${qq.answer}", 15f, green, true))
            c.addView(tv("Giải thích chi tiết:\n${qq.explanation}", 15f, ink))
            if (qq.rubric.isNotEmpty())
                c.addView(tv("Tiêu chí chấm:\n" + qq.rubric.joinToString("\n") { "- $it" }, 14f, navy2))
            if (!isAuto) {
                val et = EditText(this)
                et.hint = "Tự chấm câu này (0 – ${fmtScore(qq.points)} điểm)"
                et.inputType = InputType.TYPE_CLASS_NUMBER or InputType.TYPE_NUMBER_FLAG_DECIMAL
                selfInputs[qq.id] = et; c.addView(et)
            }
            root.addView(c)
        }
        root.addView(btn("💾 Lưu kết quả vào tiến độ") {
            var self = 0.0
            for ((qid, et) in selfInputs) {
                val qq = e.questions.first { it.id == qid }
                val v = et.text.toString().replace(",", ".").toDoubleOrNull() ?: 0.0
                self += min(max(v, 0.0), qq.points)
            }
            val total = auto + self
            val score10 = if (e.totalScore > 0) round(total / e.totalScore * 100) / 10 else 0.0
            specialistLog.put(JSONObject()
                .put("exam_id", e.id).put("subject", e.subject)
                .put("score10", score10).put("auto_score", auto).put("self_score", self)
                .put("duration_sec", durSec).put("at", isoTime(System.currentTimeMillis())))
            while (specialistLog.length() > 500) specialistLog.remove(0)
            attempts.put(JSONObject()
                .put("kind", "de-chuyen").put("subject", e.subject).put("topic", e.title)
                .put("score10", score10).put("total", e.questions.size)
                .put("duration_sec", durSec).put("at", isoTime(System.currentTimeMillis())))
            saveProgress()
            Toast.makeText(this, "Đã lưu: ${fmtScore(score10)}/10", Toast.LENGTH_LONG).show()
            showSpecialist(e.subject)
        })
        root.addView(btn("Làm lại đề này", false) { startSpecialist(e) })
        root.addView(btn("🖨 In / chia sẻ đáp án + giải thích", false) {
            shareText("Đáp án " + e.title, specialistPrintText(e, true)) })
        root.addView(btn("Danh sách đề chuyên", false) { showSpecialist(e.subject) })
    }

    // ================= chuyên đề =================
    private fun topicStatText(t: Topic): String {
        val a = topicStats.optJSONArray(t.subject + "/" + t.id) ?: return "chưa luyện"
        val total = a.optInt(1); if (total == 0) return "chưa luyện"
        return "đúng ${a.optInt(0)}/$total (${a.optInt(0) * 100 / total}%)"
    }

    private fun showTopics(subject: String) {
        clear { showHome() }
        header("${subjectIcon(subject)} ${subjectName(subject)}",
            "Chọn chuyên đề để xem kiến thức, công thức và luyện tập")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        for (t in topics.filter { it.subject == subject }) {
            val nQ = questions.count { it.subject == subject && it.topic == t.id }
            val c = card()
            c.addView(tv(t.name, 17f, navy, true)); c.addView(space(4))
            c.addView(tv("$nQ câu hỏi • ${topicStatText(t)}", 13f, muted)); c.addView(space(8))
            val row = LinearLayout(this); row.orientation = LinearLayout.HORIZONTAL
            val b1 = btn("📚 Kiến thức") { showTopicDetail(t) }
            val b2 = btn("✏️ Luyện ngay", false) { showPracticePick(t) }
            b1.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
            b2.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
            row.addView(b1); row.addView(b2); c.addView(row)
            root.addView(c)
        }
    }

    private fun section(c: LinearLayout, title: String, body: String) {
        if (body.isBlank()) return
        c.addView(tv(title, 16f, navy2, true)); c.addView(space(4)); c.addView(tv(body)); c.addView(space(10))
    }

    private fun showTopicDetail(t: Topic) {
        clear { showTopics(t.subject) }
        header(t.name, "${subjectName(t.subject)} • ${topicStatText(t)}")
        root.addView(btn("⬅ Danh sách chuyên đề", false) { showTopics(t.subject) })
        val c = card()
        section(c, "📌 Lý thuyết trọng tâm", t.theory)
        if (t.formulas.isNotEmpty())
            section(c, "🧮 Công thức / ghi nhớ", t.formulas.joinToString("\n") { "•  $it" })
        if (t.exQ.isNotBlank())
            section(c, "✍️ Ví dụ mẫu", "Đề: ${t.exQ}\n\nLời giải: ${t.exA}")
        if (t.errors.isNotEmpty())
            section(c, "⚠️ Lỗi hay gặp", t.errors.joinToString("\n") { "•  $it" })
        if (t.tips.isNotEmpty())
            section(c, "💡 Mẹo làm bài", t.tips.joinToString("\n") { "•  $it" })
        root.addView(c)
        root.addView(btn("✏️ Luyện chuyên đề này (10 câu, chấm ngay)") { showPracticePick(t) })
    }

    // ================= chọn bài kiểm tra =================
    private fun pickQuestions(subject: String?, count: Int, topic: String? = null): List<Question> {
        var pool = questions.filter {
            (subject == null || it.subject == subject) && (topic == null || it.topic == topic)
        }
        // trộn đều chuyên đề: xáo trộn rồi lấy vòng tròn theo chuyên đề
        pool = pool.shuffled()
        if (pool.size <= count) return groupTogether(pool)
        val byTopic = pool.groupBy { it.topic }.values.map { it.toMutableList() }
        val out = mutableListOf<Question>()
        var i = 0
        while (out.size < count) {
            var added = false
            for (g in byTopic) {
                if (out.size >= count) break
                if (i < g.size) { out.add(g[i]); added = true }
            }
            if (!added) break
            i++
        }
        return groupTogether(out.shuffled())
    }

    // Câu cùng nhóm (group_id, vd đọc hiểu chung một đoạn) xếp liền nhau.
    private fun groupTogether(qs: List<Question>): List<Question> {
        val out = mutableListOf<Question>(); val seen = HashSet<String>()
        for (q in qs) {
            if (q.groupId.isBlank()) { out.add(q); continue }
            if (!seen.add(q.groupId)) continue
            out.addAll(qs.filter { it.groupId == q.groupId })
        }
        return out
    }

    private val levelOrder = listOf("nhan-biet", "thong-hieu", "van-dung", "van-dung-cao")

    // Luyện tăng dần độ khó: lấy đều các mức rồi sắp Nhận biết -> Vận dụng cao
    // (trong cùng mức xáo trộn).
    private fun pickByDifficulty(subject: String, topic: String, count: Int): List<Question> {
        val pool = questions.filter { it.subject == subject && it.topic == topic }
        val byLevel = levelOrder.map { lv -> pool.filter { it.level == lv }.shuffled().toMutableList() }
        val other = pool.filter { it.level !in levelOrder }.shuffled().toMutableList()
        val picked = mutableListOf<Question>()
        var i = 0
        while (picked.size < count) {
            var added = false
            for (g in byLevel) {
                if (picked.size >= count) break
                if (i < g.size) { picked.add(g[i]); added = true }
            }
            if (!added) break
            i++
        }
        while (picked.size < count && other.isNotEmpty()) picked.add(other.removeAt(0))
        return picked.sortedBy { levelOrder.indexOf(it.level).let { r -> if (r < 0) levelOrder.size else r } }
    }

    private fun showQuickPick() {
        clear { showHome() }
        header("⚡ Test nhanh 15 phút", "15 câu • bấm giờ 15:00 • chấm điểm thang 10 khi nộp")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        for (s in listOf("toan", "van", "anh"))
            root.addView(btn("${subjectIcon(s)} Test nhanh ${subjectName(s)}") {
                startSession(Session("test-nhanh", "Test nhanh ${subjectName(s)}", s, "",
                    pickQuestions(s, 15), false, 15 * 60))
            })
        root.addView(btn("🎲 Trộn cả 3 môn", false) {
            startSession(Session("test-nhanh", "Test nhanh trộn 3 môn", "", "",
                pickQuestions(null, 15), false, 15 * 60))
        })
    }

    // Cấu trúc thi thử THAM KHẢO mô phỏng trong app (số câu/thời gian luyện tập),
    // không phải cấu trúc chính thức của Sở GD&ĐT — cấu trúc thật thay đổi theo
    // năm/địa phương, cần đối chiếu thông báo tuyển sinh của Sở nơi em thi.
    private data class ExamStructure(
        val name: String, val note: String,
        val counts: Map<String, Int>, val minutes: Map<String, Int>
    )
    private val examStructures = listOf(
        ExamStructure("Chung", "Cấu trúc tham khảo chung cho luyện tập",
            mapOf("toan" to 25, "van" to 15, "anh" to 40),
            mapOf("toan" to 120, "van" to 120, "anh" to 60)),
        ExamStructure("Hà Nội", "Mô phỏng tham khảo theo hướng đề Hà Nội",
            mapOf("toan" to 20, "van" to 12, "anh" to 40),
            mapOf("toan" to 120, "van" to 120, "anh" to 60)),
        ExamStructure("TP.HCM", "Mô phỏng tham khảo theo hướng đề TP.HCM (Anh dài hơn)",
            mapOf("toan" to 30, "van" to 15, "anh" to 40),
            mapOf("toan" to 120, "van" to 120, "anh" to 90)),
        ExamStructure("Đà Nẵng", "Mô phỏng tham khảo theo hướng đề Đà Nẵng",
            mapOf("toan" to 28, "van" to 14, "anh" to 35),
            mapOf("toan" to 120, "van" to 120, "anh" to 60))
    )

    private fun showExamPick() {
        clear { showHome() }
        header("📝 Thi thử bấm giờ",
            "Chọn cấu trúc tham khảo. ⚠️ Đây là cấu trúc mô phỏng để luyện tập, " +
                "không phải cấu trúc chính thức — hãy đối chiếu thông báo của Sở GD&ĐT nơi em thi.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        for (st in examStructures) {
            val c = card()
            c.addView(tv("Cấu trúc tham khảo: ${st.name}", 17f, navy, true)); c.addView(space(4))
            c.addView(tv(st.note, 13f, muted)); c.addView(space(4))
            c.addView(tv(listOf("toan", "van", "anh").joinToString("  •  ") {
                "${subjectName(it)} ${st.counts[it]} câu/${st.minutes[it]}′"
            }))
            c.addView(space(8))
            c.addView(btn("Chọn cấu trúc ${st.name}") { showExamSubjects(st) })
            root.addView(c)
        }
    }

    private fun showExamSubjects(st: ExamStructure) {
        clear { showExamPick() }
        header("📝 Thi thử — cấu trúc tham khảo ${st.name}",
            "Đề trộn chuyên đề, chấm thang 10. Tự luận/viết đoạn hiện đáp án mẫu + rubric để tự chấm. " +
                "Cấu trúc tham khảo, không phải cấu trúc chính thức.")
        root.addView(btn("⬅ Chọn cấu trúc khác", false) { showExamPick() })
        for (sub in listOf("toan", "van", "anh")) {
            val n = st.counts[sub] ?: 20; val mins = st.minutes[sub] ?: 60
            root.addView(btn("${subjectIcon(sub)} Thi thử ${subjectName(sub)} — $n câu • $mins phút") {
                startSession(Session("thi-thu", "Thi thử ${subjectName(sub)} (tham khảo ${st.name})",
                    sub, "", pickQuestions(sub, n), false, mins * 60))
            })
        }
    }

    private fun showPracticePick(t: Topic) {
        clear { showTopics(t.subject) }
        header("✏️ Luyện: ${t.name}", "${subjectName(t.subject)} • chấm ngay từng câu, có giải thích")
        root.addView(btn("⬅ Danh sách chuyên đề", false) { showTopics(t.subject) })
        val pool = questions.filter { it.subject == t.subject && it.topic == t.id }
        if (pool.isEmpty()) {
            val c = card(); c.addView(tv("Chuyên đề này chưa có câu hỏi.")); root.addView(c); return
        }
        root.addView(btn("📈 Tăng dần độ khó — Nhận biết → Vận dụng cao (10 câu)") {
            startSession(Session("luyen", "Luyện tăng dần: ${t.name}", t.subject, t.id,
                pickByDifficulty(t.subject, t.id, 10), true, 0))
        })
        root.addView(btn("🎲 Trộn ngẫu nhiên (10 câu)", false) { startPractice(t) })
        root.addView(space(4))
        root.addView(tv("Hoặc luyện riêng một mức độ", 17f, navy, true)); root.addView(space(8))
        for (lv in levelOrder) {
            val n = pool.count { it.level == lv }
            if (n == 0) continue
            root.addView(btn("${levelName(lv)} — $n câu trong chuyên đề", false) {
                startSession(Session("luyen", "Luyện ${levelName(lv)}: ${t.name}", t.subject, t.id,
                    pool.filter { it.level == lv }.shuffled().take(10), true, 0))
            })
        }
    }

    private fun startPractice(t: Topic) {
        val qs = pickQuestions(t.subject, 10, t.id)
        if (qs.isEmpty()) { Toast.makeText(this, "Chuyên đề này chưa có câu hỏi.", Toast.LENGTH_SHORT).show(); return }
        startSession(Session("luyen", "Luyện: ${t.name}", t.subject, t.id, qs, true, 0))
    }

    // ================= làm bài =================
    private fun startSession(s: Session) {
        if (s.qs.isEmpty()) { Toast.makeText(this, "Chưa có câu hỏi cho bài này.", Toast.LENGTH_SHORT).show(); return }
        session = s
        showQuestion()
        if (s.limitSec > 0) { handler.removeCallbacks(tick); handler.postDelayed(tick, 1000) }
    }

    private fun endSession() { handler.removeCallbacks(tick); session?.finished = true; session = null }

    private fun normalize(s: String): String {
        val n = Normalizer.normalize(s.trim().lowercase(Locale.ROOT), Normalizer.Form.NFC)
        return n.replace(Regex("\\s+"), " ").trim('.', ',', ';', ':', '!', '?', ' ')
    }

    private fun gradeObjective(q: Question, given: String): Double =
        if (normalize(given) == normalize(q.answer)) 1.0 else 0.0

    // Trắc nghiệm: answer là chữ cái A-D (schema dữ liệu thật); vẫn chịu được
    // dữ liệu cũ mà answer là nội dung đáp án.
    private fun correctLetter(q: Question): String {
        val a = q.answer.trim().uppercase(Locale.ROOT)
        if (a.length == 1 && a[0] in 'A'..'F') return a
        val i = q.options.indexOfFirst { normalize(stripLetter(it)) == normalize(q.answer) }
        return if (i >= 0) ('A' + i).toString() else a
    }
    private fun stripLetter(opt: String): String =
        opt.replace(Regex("^[A-Fa-f][.)]\\s*"), "")
    private val mcTypes = setOf("trac-nghiem", "doc-hieu", "phat-am", "trong-am")
    private val selfTypes = setOf("tu-luan", "viet-doan")

    private fun typeName(t: String) = when (t) {
        "trac-nghiem" -> "Trắc nghiệm"; "dien-dap-an" -> "Điền đáp án"; "tu-luan" -> "Tự luận"
        "dung-sai" -> "Đúng / Sai"; "ghep-noi" -> "Ghép nối"; "dien-khuyet" -> "Điền khuyết"
        "doc-hieu" -> "Đọc hiểu"; "thuc-te" -> "Bài toán thực tế"; "viet-lai-cau" -> "Viết lại câu"
        "viet-doan" -> "Viết đoạn"; "phat-am" -> "Phát âm"; "trong-am" -> "Trọng âm"
        "sap-xep" -> "Sắp xếp"; else -> t
    }

    private fun answerDisplay(q: Question): String = when (q.type) {
        in mcTypes -> {
            if (q.options.isEmpty()) q.answer else {
                val i = correctLetter(q).firstOrNull()?.minus('A') ?: -1
                if (i in q.options.indices) "${correctLetter(q)}. ${stripLetter(q.options[i])}" else q.answer
            }
        }
        "dung-sai" -> q.items.mapIndexed { i, item ->
            val ch = q.answer.trim().uppercase(Locale.ROOT).getOrNull(i)
            "${i + 1}. $item — " + if (ch == 'D') "Đúng" else "Sai"
        }.joinToString("\n").ifBlank { q.answer }
        "ghep-noi" -> {
            val idx = q.answer.split(",").map { it.trim().toIntOrNull() ?: -1 }
            q.items.mapIndexed { i, item ->
                val j = idx.getOrElse(i) { -1 }
                "${i + 1}. $item  →  " + if (j in q.options.indices) stripLetter(q.options[j]) else "?"
            }.joinToString("\n").ifBlank { q.answer }
        }
        "dien-khuyet" -> q.answer.split(";;").mapIndexed { i, part ->
            "Chỗ trống ${i + 1}: " + part.split("/").joinToString(" hoặc ") { it.trim() }
        }.joinToString("\n")
        "thuc-te", "viet-lai-cau" -> q.answer.split("|").joinToString("  /  ") { it.trim() }
        "sap-xep" -> q.answer.split(",").mapNotNull { it.trim().toIntOrNull() }
            .mapNotNull { q.options.getOrNull(it)?.let { o -> stripLetter(o) } }
            .joinToString("  →  ").ifBlank { q.answer }
        "viet-doan" -> buildString {
            if (q.answer.isNotBlank()) append(q.answer)
            if (q.rubric.isNotEmpty()) {
                if (isNotEmpty()) append("\n\n")
                append("Tiêu chí chấm (rubric):\n")
                append(q.rubric.mapIndexed { i, r -> "${i + 1}. $r" }.joinToString("\n"))
            }
        }.ifBlank { q.answer }
        else -> q.answer
    }

    // Chấm tự động mọi dạng trừ tự luận/viết đoạn (tự chấm theo đáp án mẫu/rubric).
    // Dạng nhiều phần (đúng-sai, ghép nối, điền khuyết, sắp xếp) cho điểm tỉ lệ.
    // Mã hóa bài làm (given): dung-sai "DSDS"; ghep-noi/sap-xep "2,0,3,1" (chỉ số);
    // dien-khuyet các ô ngăn ";;"; trắc nghiệm "A. ..."; còn lại là văn bản tự do.
    private fun gradeQuestion(q: Question, given: String): Double = when (q.type) {
        in mcTypes -> {
            val li = given.trim().firstOrNull()?.uppercaseChar()?.minus('A') ?: -1
            if (li in q.options.indices) gradeMc(q, li) else 0.0
        }
        "dung-sai" -> {
            val want = q.answer.trim().uppercase(Locale.ROOT).filter { it == 'D' || it == 'S' }
            val got = given.trim().uppercase(Locale.ROOT)
            if (want.isEmpty()) 0.0
            else want.indices.count { got.getOrNull(it) == want[it] }.toDouble() / want.length
        }
        "ghep-noi", "sap-xep" -> {
            val want = q.answer.split(",").map { it.trim().toIntOrNull() ?: -1 }
            val got = given.split(",").map { it.trim().toIntOrNull() ?: -1 }
            if (want.isEmpty() || want.all { it < 0 }) 0.0
            else want.indices.count { got.getOrElse(it) { -1 } == want[it] }.toDouble() / want.size
        }
        "dien-khuyet" -> {
            val want = q.answer.split(";;")
            val got = given.split(";;")
            if (want.isEmpty()) 0.0 else want.indices.count { i ->
                val g = normalize(got.getOrElse(i) { "" })
                g.isNotEmpty() && want[i].split("/").any { normalize(it) == g }
            }.toDouble() / want.size
        }
        "thuc-te", "viet-lai-cau" -> {
            val g = normalize(given)
            if (g.isNotEmpty() && q.answer.split("|").any { normalize(it) == g }) 1.0 else 0.0
        }
        in selfTypes -> 0.0   // chưa tự chấm thì 0; tự chấm ghi điểm riêng
        else -> gradeObjective(q, given)   // dien-dap-an và dạng lạ: so khớp nguyên đáp án
    }
    private fun gradeMc(q: Question, chosenIndex: Int): Double =
        if (('A' + chosenIndex).toString() == correctLetter(q)) 1.0 else 0.0

    private fun showQuestion() {
        val s = session ?: return showHome()
        clear(null)
        val q = s.qs[s.idx]
        // thanh trên: tiêu đề + đồng hồ
        val top = LinearLayout(this); top.orientation = LinearLayout.HORIZONTAL
        top.background = bgRound(navy, 14); top.setPadding(dp(14), dp(10), dp(14), dp(10))
        val lp = LinearLayout.LayoutParams(-1, -2); lp.bottomMargin = dp(12); top.layoutParams = lp
        val title = tv("${s.title}\nCâu ${s.idx + 1}/${s.qs.size}", 15f, Color.WHITE, true)
        title.layoutParams = LinearLayout.LayoutParams(0, -2, 1f); top.addView(title)
        if (s.limitSec > 0) {
            timerTv = tv("⏱ " + fmtTime(max(0, s.remainSec)), 18f, accent, true)
            top.addView(timerTv)
        }
        root.addView(top)

        val c = card()
        c.addView(tv("${subjectName(q.subject)} • ${topicName(q.topic)} • ${levelName(q.level)}" +
            " • ${typeName(q.type)}", 13f, muted))
        c.addView(space(6))
        if (q.passage.isNotBlank()) {
            val box = LinearLayout(this); box.orientation = LinearLayout.VERTICAL
            box.background = bgRound(Color.rgb(255, 248, 230), 12)
            box.setPadding(dp(12), dp(10), dp(12), dp(10))
            val blp = LinearLayout.LayoutParams(-1, -2); blp.bottomMargin = dp(10); box.layoutParams = blp
            box.addView(tv("📄 Đoạn văn / ngữ liệu", 14f, navy2, true)); box.addView(space(4))
            box.addView(tv(q.passage, 16f))
            c.addView(box)
        }
        c.addView(tv(q.question, 18f, ink, true))
        c.addView(space(10))

        val already = s.graded.contains(q.id)
        val feedback = LinearLayout(this); feedback.orientation = LinearLayout.VERTICAL

        fun showFeedback(pts: Double) {
            feedback.removeAllViews()
            feedback.addView(space(6))
            feedback.addView(tv(
                when { pts >= 0.99 -> "✅ Đúng rồi! (1/1 điểm)"
                       pts > 0 -> "🟡 Đúng một phần (${fmtScore(pts)}/1 điểm)."
                       else -> "❌ Chưa đúng. (0/1 điểm)" },
                17f, if (pts >= 0.99) green else if (pts > 0) accent else red, true))
            feedback.addView(space(4))
            feedback.addView(tv("Đáp án: ${answerDisplay(q)}", 16f, navy, true))
            if (q.explanation.isNotBlank()) { feedback.addView(space(4)); feedback.addView(tv("💡 ${q.explanation}")) }
        }
        fun commit(pts: Double, given: String) {
            if (!s.graded.contains(q.id)) {
                s.graded.add(q.id); s.points[q.id] = pts; s.given[q.id] = given
                recordAnswer(q, pts)
            }
            showFeedback(s.points[q.id] ?: pts)
            refreshNav(s)
        }

        // ghi bài làm ngay khi gõ/chọn để nộp bài không mất phần chưa bấm Lưu
        fun watch(et: EditText, collect: () -> String) {
            et.addTextChangedListener(object : TextWatcher {
                override fun afterTextChanged(e: Editable?) {
                    if (s.graded.contains(q.id)) return
                    val v = collect()
                    if (v.replace(";;", "").isBlank()) s.given.remove(q.id) else s.given[q.id] = v
                }
                override fun beforeTextChanged(c0: CharSequence?, a: Int, b: Int, c1: Int) {}
                override fun onTextChanged(c0: CharSequence?, a: Int, b: Int, c1: Int) {}
            })
        }
        fun styleSel(b: Button, selected: Boolean) {
            b.background = bgRound(if (selected) navy else Color.rgb(221, 228, 240), 12)
            b.setTextColor(if (selected) Color.WHITE else navy)
        }
        fun checkBtn(label: String, collect: () -> String, complete: () -> Boolean) {
            c.addView(btn(label) {
                val g = collect()
                if (s.immediate) {
                    if (!complete()) Toast.makeText(this, "Em làm đủ các phần rồi hãy kiểm tra nhé.", Toast.LENGTH_SHORT).show()
                    else commit(gradeQuestion(q, g), g)
                } else {
                    if (g.replace(";;", "").isBlank()) s.given.remove(q.id) else s.given[q.id] = g
                    Toast.makeText(this, "Đã lưu đáp án.", Toast.LENGTH_SHORT).show(); refreshNav(s)
                }
            })
        }

        when (q.type) {
            in mcTypes -> {   // trac-nghiem / doc-hieu / phat-am / trong-am
                val letters = listOf("A", "B", "C", "D", "E", "F")
                q.options.forEachIndexed { i, opt ->
                    val label = "${letters.getOrElse(i) { "" }}. ${stripLetter(opt)}"
                    val chosen = s.given[q.id] == label
                    val b = btn(label, chosen) {
                        if (s.immediate) commit(gradeMc(q, i), label)
                        else { s.given[q.id] = label; showQuestion() }
                    }
                    if (already && ('A' + i).toString() == correctLetter(q)) {
                        b.background = bgRound(green, 12); b.setTextColor(Color.WHITE)
                    } else if (already && chosen) {
                        b.background = bgRound(red, 12); b.setTextColor(Color.WHITE)
                    }
                    c.addView(b)
                }
            }
            "dung-sai" -> {
                val items = q.items.ifEmpty { listOf("Nhận định trong đề bài") }
                val state = CharArray(items.size) {
                    s.given[q.id]?.uppercase(Locale.ROOT)?.getOrNull(it) ?: '-'
                }
                items.forEachIndexed { i, item ->
                    c.addView(tv("${i + 1}. $item", 16f, ink, true)); c.addView(space(4))
                    val row = LinearLayout(this); row.orientation = LinearLayout.HORIZONTAL
                    lateinit var bD: Button; lateinit var bS: Button
                    fun pick(ch: Char) {
                        state[i] = ch
                        if (!s.graded.contains(q.id)) {
                            if (state.all { it == '-' }) s.given.remove(q.id) else s.given[q.id] = String(state)
                        }
                        styleSel(bD, state[i] == 'D'); styleSel(bS, state[i] == 'S')
                    }
                    bD = btn("✅ Đúng", state[i] == 'D') { pick('D') }
                    bS = btn("❌ Sai", state[i] == 'S') { pick('S') }
                    bD.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
                    bS.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
                    row.addView(bD); row.addView(bS); c.addView(row); c.addView(space(6))
                }
                checkBtn("✔ Kiểm tra / Lưu đáp án", { String(state) }, { state.none { it == '-' } })
            }
            "ghep-noi" -> {
                c.addView(tv("Các vế phải:", 15f, navy, true)); c.addView(space(4))
                q.options.forEachIndexed { j, opt ->
                    c.addView(tv("${j + 1}. ${stripLetter(opt)}")); c.addView(space(2))
                }
                c.addView(space(6))
                val state = IntArray(q.items.size) {
                    s.given[q.id]?.split(",")?.getOrNull(it)?.trim()?.toIntOrNull() ?: -1
                }
                q.items.forEachIndexed { i, item ->
                    c.addView(tv("${i + 1}. $item  →  ghép với vế phải số:", 16f, ink, true)); c.addView(space(4))
                    val row = LinearLayout(this); row.orientation = LinearLayout.HORIZONTAL
                    val btns = mutableListOf<Button>()
                    q.options.indices.forEach { j ->
                        lateinit var b: Button
                        b = btn("${j + 1}", state[i] == j) {
                            state[i] = j
                            if (!s.graded.contains(q.id)) s.given[q.id] = state.joinToString(",")
                            btns.forEachIndexed { k, bb -> styleSel(bb, state[i] == k) }
                        }
                        b.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply {
                            if (j < q.options.size - 1) rightMargin = dp(6)
                        }
                        btns.add(b); row.addView(b)
                    }
                    c.addView(row); c.addView(space(6))
                }
                checkBtn("✔ Kiểm tra / Lưu đáp án", { state.joinToString(",") }, { state.none { it < 0 } })
            }
            "sap-xep" -> {
                c.addView(tv("Bấm các mảnh theo đúng thứ tự:", 15f, navy, true)); c.addView(space(6))
                val order = (s.given[q.id]?.split(",")?.mapNotNull { it.trim().toIntOrNull() }
                    ?.filter { it in q.options.indices }?.distinct() ?: emptyList()).toMutableList()
                val chosenTv = tv("", 16f, navy, true)
                val fragBtns = mutableListOf<Button>()
                fun refreshOrder() {
                    chosenTv.text = if (order.isEmpty()) "Thứ tự của em: (chưa chọn)"
                        else "Thứ tự của em: " + order.joinToString("  →  ") { stripLetter(q.options[it]) }
                    fragBtns.forEachIndexed { k, b ->
                        val pos = order.indexOf(k)
                        b.text = if (pos >= 0) "${pos + 1}. ${stripLetter(q.options[k])}" else stripLetter(q.options[k])
                        styleSel(b, pos >= 0)
                    }
                    if (!s.graded.contains(q.id)) {
                        if (order.isEmpty()) s.given.remove(q.id) else s.given[q.id] = order.joinToString(",")
                    }
                }
                q.options.forEachIndexed { i, opt ->
                    val b = btn(stripLetter(opt), false) {
                        if (i !in order) { order.add(i); refreshOrder() }
                    }
                    fragBtns.add(b); c.addView(b)
                }
                c.addView(chosenTv); c.addView(space(6))
                c.addView(btn("↩️ Xóa thứ tự, chọn lại", false) { order.clear(); refreshOrder() })
                refreshOrder()
                checkBtn("✔ Kiểm tra / Lưu đáp án", { order.joinToString(",") },
                    { order.size == q.options.size })
            }
            "dien-khuyet" -> {
                val nBlanks = max(1, q.answer.split(";;").size)
                val prefill = s.given[q.id]?.split(";;") ?: emptyList()
                val ets = mutableListOf<EditText>()
                for (i in 0 until nBlanks) {
                    c.addView(tv("Chỗ trống ${i + 1}:", 15f, navy, true)); c.addView(space(4))
                    val et = EditText(this); et.hint = "Điền vào chỗ trống ${i + 1}…"; et.textSize = 17f
                    et.setText(prefill.getOrElse(i) { "" })
                    ets.add(et); c.addView(et); c.addView(space(8))
                }
                val collect = { ets.joinToString(";;") { it.text.toString().trim() } }
                ets.forEach { watch(it, collect) }
                checkBtn("✔ Kiểm tra / Lưu đáp án", collect,
                    { ets.all { it.text.toString().isNotBlank() } })
            }
            "dien-dap-an", "thuc-te", "viet-lai-cau" -> {
                val et = EditText(this); et.textSize = 17f
                et.hint = when (q.type) {
                    "viet-lai-cau" -> "Viết lại câu của em…"
                    "thuc-te" -> "Nhập kết quả / đáp án của em…"
                    else -> "Nhập đáp án của em…"
                }
                if (q.type == "viet-lai-cau") et.minLines = 2
                et.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
                et.setText(s.given[q.id] ?: "")
                c.addView(et); c.addView(space(8))
                watch(et) { et.text.toString() }
                checkBtn("✔ Kiểm tra / Lưu đáp án", { et.text.toString() },
                    { et.text.toString().isNotBlank() })
            }
            else -> { // tu-luan / viet-doan: tự chấm theo đáp án mẫu, có rubric thì chấm theo tiêu chí
                val et = EditText(this)
                et.hint = if (q.type == "viet-doan") "Viết đoạn văn của em ở đây (có thể viết ra giấy rồi tự chấm)…"
                          else "Viết bài làm của em ở đây (có thể viết ra giấy rồi tự chấm)…"
                et.textSize = 16f; et.minLines = 4
                et.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
                et.setText(s.given[q.id] ?: "")
                c.addView(et); c.addView(space(8))
                watch(et) { et.text.toString() }
                val reveal = LinearLayout(this); reveal.orientation = LinearLayout.VERTICAL
                c.addView(btn("👀 Xem đáp án mẫu & tự chấm", false) {
                    if (et.text.toString().isNotBlank()) s.given[q.id] = et.text.toString()
                    reveal.removeAllViews()
                    reveal.addView(tv("Đáp án mẫu:", 16f, navy, true)); reveal.addView(space(4))
                    reveal.addView(tv(answerDisplay(q)))
                    if (q.explanation.isNotBlank()) { reveal.addView(space(4)); reveal.addView(tv("💡 ${q.explanation}")) }
                    reveal.addView(space(8))
                    if (q.rubric.isNotEmpty()) {
                        reveal.addView(tv("Tự chấm theo từng tiêu chí rubric:", 15f, navy, true)); reveal.addView(space(6))
                        val ratings = DoubleArray(q.rubric.size) { -1.0 }
                        q.rubric.forEachIndexed { i, crit ->
                            reveal.addView(tv("${i + 1}. $crit", 15f, ink, true)); reveal.addView(space(4))
                            val row = LinearLayout(this); row.orientation = LinearLayout.HORIZONTAL
                            val btns = mutableListOf<Button>()
                            listOf("✅ Đạt" to 1.0, "🟡 Một phần" to 0.5, "❌ Chưa" to 0.0)
                                .forEachIndexed { k, (label, v) ->
                                    lateinit var b: Button
                                    b = btn(label, false) {
                                        ratings[i] = v
                                        btns.forEachIndexed { kk, bb -> styleSel(bb, kk == k) }
                                    }
                                    b.textSize = 14f
                                    b.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply {
                                        if (k < 2) rightMargin = dp(6)
                                    }
                                    btns.add(b); row.addView(b)
                                }
                            reveal.addView(row); reveal.addView(space(4))
                        }
                        reveal.addView(btn("🏁 Chấm theo rubric") {
                            if (ratings.any { it < 0 })
                                Toast.makeText(this, "Em chấm đủ ${q.rubric.size} tiêu chí nhé.", Toast.LENGTH_SHORT).show()
                            else commit(ratings.average(), et.text.toString())
                        })
                    } else {
                        reveal.addView(tv("Em tự chấm bài của mình:", 15f, navy, true)); reveal.addView(space(6))
                        reveal.addView(btn("✅ Đạt (1 điểm)") { commit(1.0, et.text.toString()) })
                        reveal.addView(btn("🟡 Đạt một phần (0,5 điểm)", false) { commit(0.5, et.text.toString()) })
                        reveal.addView(btn("❌ Chưa đạt (0 điểm)", false) { commit(0.0, et.text.toString()) })
                    }
                })
                c.addView(reveal)
            }
        }
        c.addView(feedback)
        if (already) showFeedback(s.points[q.id] ?: 0.0)

        // đánh dấu khó
        val isMarked = marked.contains(q.id)
        c.addView(btn(if (isMarked) "⭐ Đã đánh dấu (bấm để bỏ)" else "☆ Đánh dấu câu khó", false) {
            if (isMarked) marked.remove(q.id) else marked.add(q.id)
            saveProgress(); showQuestion()
        })
        root.addView(c)

        // điều hướng
        val nav = LinearLayout(this); nav.orientation = LinearLayout.HORIZONTAL; nav.tag = "nav"
        root.addView(nav)
        refreshNav(s)
        if (!s.immediate) {
            root.addView(space(4))
            root.addView(btn("📤 Nộp bài") {
                val unanswered = s.qs.count { !s.given.containsKey(it.id) && !s.graded.contains(it.id) }
                AlertDialog.Builder(this).setTitle("Nộp bài?")
                    .setMessage(if (unanswered > 0) "Còn $unanswered câu chưa trả lời. Nộp luôn nhé?"
                                else "Em đã làm đủ ${s.qs.size} câu. Nộp bài nhé?")
                    .setPositiveButton("Nộp bài") { _, _ -> finishSession() }
                    .setNegativeButton("Làm tiếp", null).show()
            })
        }
        root.addView(btn("🏠 Thoát về trang chính", false) { onBackPressed() })
    }

    private fun refreshNav(s: Session) {
        // tìm hàng điều hướng theo tag trong root
        var nav: LinearLayout? = null
        for (i in 0 until root.childCount) {
            val v = root.getChildAt(i)
            if (v is LinearLayout && v.tag == "nav") nav = v
        }
        val n = nav ?: return
        n.removeAllViews()
        val prev = btn("⬅ Câu trước", false) { if (s.idx > 0) { s.idx--; showQuestion() } }
        prev.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
        prev.isEnabled = s.idx > 0
        n.addView(prev)
        if (s.idx < s.qs.size - 1) {
            val next = btn("Câu sau ➡") { s.idx++; showQuestion() }
            next.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
            n.addView(next)
        } else {
            val done = btn(if (s.immediate) "🏁 Xem kết quả" else "📤 Nộp bài") { finishSession() }
            done.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
            n.addView(done)
        }
    }

    private fun finishSession() {
        val s = session ?: return
        handler.removeCallbacks(tick)
        // chấm các câu chưa chấm (bài bấm giờ): dạng tự động chấm theo gradeQuestion
        // (kể cả điểm tỉ lệ), tự luận/viết đoạn chưa tự chấm = 0
        for (q in s.qs) {
            if (!s.graded.contains(q.id)) {
                val g = s.given[q.id] ?: ""
                val pts = gradeQuestion(q, g)
                s.graded.add(q.id); s.points[q.id] = pts
                if (g.isNotBlank() || q.type !in selfTypes) recordAnswer(q, pts)
            }
        }
        s.finished = true
        val totalPts = s.qs.sumOf { s.points[it.id] ?: 0.0 }
        val score10 = if (s.qs.isEmpty()) 0.0 else totalPts / s.qs.size * 10.0
        val correct = s.qs.count { (s.points[it.id] ?: 0.0) >= 0.99 }
        val duration = ((System.currentTimeMillis() - s.startedAt) / 1000).toInt()

        // lưu lượt làm bài (cùng schema Attempt của bản Windows)
        val att = JSONObject()
        att.put("id", "android-" + System.currentTimeMillis())
        att.put("student_id", "android")
        att.put("kind", s.kind); att.put("subject", s.subject)
        if (s.topic.isNotEmpty()) att.put("topic", s.topic)
        att.put("started_at", isoTime(s.startedAt)); att.put("finished_at", isoTime(System.currentTimeMillis()))
        att.put("duration_sec", duration); att.put("score10", round(score10 * 10) / 10)
        att.put("correct", correct); att.put("total", s.qs.size)
        val ans = JSONArray()
        for (q in s.qs) {
            val a = JSONObject()
            a.put("question_id", q.id); a.put("subject", q.subject); a.put("topic", q.topic)
            a.put("level", q.level); a.put("type", q.type); a.put("given", s.given[q.id] ?: "")
            a.put("correct", (s.points[q.id] ?: 0.0) >= 0.99)
            a.put("points", s.points[q.id] ?: 0.0); a.put("max_points", 1.0)
            if (q.type in selfTypes) a.put("self_graded", true)
            ans.put(a)
        }
        if (s.assignmentCode.isNotEmpty()) {
            att.put("assignment_code", s.assignmentCode)
            att.put("assignment_title", s.assignmentTitle)
            att.put("class_name", s.className)
        }
        att.put("answers", ans)
        attempts.put(att); saveProgress()

        clear { showHome() }
        header("🏁 Kết quả: ${s.title}", "Thời gian làm bài: ${fmtTime(duration)}")
        val c = card()
        c.addView(tv("Điểm: ${fmtScore(score10)} / 10", 30f, navy, true)); c.addView(space(6))
        c.addView(tv("Đúng $correct/${s.qs.size} câu" +
            if (s.qs.any { it.type in selfTypes }) " • tự luận/viết đoạn do em tự chấm theo đáp án mẫu/rubric" else ""))
        c.addView(space(4))
        c.addView(tv(when {
            score10 >= 9 -> "🌟 Xuất sắc! Giữ phong độ này nhé."
            score10 >= 8 -> "🎉 Rất tốt! Ôn thêm câu sai là chạm 9–10."
            score10 >= 6.5 -> "👍 Khá rồi. Xem lại các câu sai bên dưới nhé."
            score10 >= 5 -> "💪 Cố lên! Luyện lại chuyên đề yếu sẽ tiến bộ nhanh."
            else -> "📚 Đừng nản — xem kiến thức chuyên đề rồi luyện từng phần nhỏ."
        }, 16f, navy2, true))
        root.addView(c)

        root.addView(tv("Xem lại từng câu", 17f, navy, true)); root.addView(space(8))
        s.qs.forEachIndexed { i, q ->
            val pts = s.points[q.id] ?: 0.0
            val rc = card()
            rc.addView(tv("${if (pts >= 0.99) "✅" else if (pts > 0) "🟡" else "❌"} Câu ${i + 1} • " +
                "${topicName(q.topic)} • ${levelName(q.level)}", 14f, muted, true))
            rc.addView(space(4))
            if (q.passage.isNotBlank()) { rc.addView(tv("📄 ${q.passage}", 14f, muted)); rc.addView(space(4)) }
            rc.addView(tv(q.question, 16f, ink, true)); rc.addView(space(4))
            val g = s.given[q.id] ?: ""
            if (g.isNotBlank()) rc.addView(tv("Em trả lời: $g"))
            rc.addView(tv("Đáp án đúng: ${answerDisplay(q)}", 15f, navy, true))
            if (q.explanation.isNotBlank()) { rc.addView(space(2)); rc.addView(tv("💡 ${q.explanation}")) }
            root.addView(rc)
        }
        if (s.kind == "giao-bai") {
            root.addView(btn("📤 Chia sẻ kết quả bài giao cho giáo viên") {
                shareText("Kết quả bài giao ${s.assignmentCode}",
                    assignmentResultText(s, score10, correct, duration))
            })
        }
        val wrongQs = s.qs.filter { (s.points[it.id] ?: 0.0) < 0.99 }
        if (wrongQs.isNotEmpty())
            root.addView(btn("🔁 Làm lại ${wrongQs.size} câu chưa đúng") {
                startSession(Session("lam-lai", "Làm lại câu sai", s.subject, s.topic,
                    wrongQs.shuffled(), true, 0))
            })
        root.addView(btn("🏠 Về trang chính", false) { endSession(); showHome() })
        session = null
    }

    private fun isoTime(ms: Long): String {
        val f = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.US)
        f.timeZone = TimeZone.getTimeZone("Asia/Ho_Chi_Minh")
        return f.format(Date(ms))
    }

    // ================= sổ câu sai / đánh dấu =================
    private fun questionListScreen(title: String, sub: String, qs: List<Question>, emptyMsg: String,
                                   kind: String = "lam-lai") {
        clear { showHome() }
        header(title, sub)
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        if (qs.isEmpty()) {
            val c = card(); c.addView(tv(emptyMsg)); root.addView(c); return
        }
        root.addView(btn("✏️ Luyện ${min(qs.size, 15)} câu này (chấm ngay)") {
            startSession(Session(kind, title, "", "",
                if (kind == "on-ngat-quang") qs.take(15) else qs.shuffled().take(15), true, 0))
        })
        for (q in qs) {
            val c = card()
            c.addView(tv("${subjectName(q.subject)} • ${topicName(q.topic)} • ${levelName(q.level)}" +
                " • ${typeName(q.type)}" +
                (if (wrong.has(q.id)) " • sai ${wrong.optInt(q.id)} lần" else "") +
                reviewInfoText(q), 13f, muted))
            c.addView(space(4))
            if (q.passage.isNotBlank()) { c.addView(tv("📄 ${q.passage}", 14f, muted)); c.addView(space(4)) }
            c.addView(tv(q.question, 16f, ink, true)); c.addView(space(6))
            val holder = LinearLayout(this); holder.orientation = LinearLayout.VERTICAL
            c.addView(btn("👀 Xem đáp án", false) {
                holder.removeAllViews()
                holder.addView(tv("Đáp án: ${answerDisplay(q)}", 15f, navy, true))
                if (q.explanation.isNotBlank()) { holder.addView(space(2)); holder.addView(tv("💡 ${q.explanation}")) }
            })
            c.addView(holder)
            root.addView(c)
        }
    }

    private fun showWrongBook() {
        val qs = questions.filter { wrong.has(it.id) }
            .sortedByDescending { wrong.optInt(it.id) }
        questionListScreen("❌ Sổ câu sai",
            "Câu sai được hẹn ôn ngắt quãng 1 → 3 → 7 ngày; đúng tăng mốc, sai hẹn lại từ đầu",
            qs, "🎉 Sổ câu sai đang trống. Làm bài luyện/thi thử, câu sai sẽ tự vào đây để ôn lại.")
    }

    private fun showReviewDue() {
        val qs = dueReviewQuestions()
        questionListScreen("🔁 Ôn câu đến hạn hôm nay",
            "Ôn ngắt quãng 1/3/7 ngày: làm đúng sẽ hẹn mốc xa hơn (3 rồi 7 ngày), " +
                "làm sai hẹn lại sau 1 ngày. Đúng qua mốc 7 ngày thì câu rời lịch ôn.",
            qs, "🎉 Hôm nay không có câu nào đến hạn ôn. Câu làm sai sẽ được hẹn ôn lại sau 1 ngày, " +
                "đúng thì giãn ra 3 ngày rồi 7 ngày.",
            kind = "on-ngat-quang")
    }

    private fun showMarked() {
        val qs = questions.filter { marked.contains(it.id) }
        questionListScreen("⭐ Câu đã đánh dấu", "Bấm ☆ trong lúc làm bài để đánh dấu câu khó",
            qs, "Chưa đánh dấu câu nào. Khi làm bài, bấm “☆ Đánh dấu câu khó” để lưu câu cần xem lại.")
    }

    // ================= biểu đồ mạnh / yếu =================
    private fun barRow(label: String, correct: Int, total: Int): LinearLayout {
        val wrap = LinearLayout(this); wrap.orientation = LinearLayout.VERTICAL
        val pct = if (total == 0) 0 else correct * 100 / total
        wrap.addView(tv("$label — " + if (total == 0) "chưa làm" else "$correct/$total đúng ($pct%)", 14f))
        val bar = LinearLayout(this); bar.orientation = LinearLayout.HORIZONTAL
        bar.background = bgRound(Color.rgb(221, 228, 240), 6)
        val lp = LinearLayout.LayoutParams(-1, dp(14)); lp.topMargin = dp(4); lp.bottomMargin = dp(10)
        bar.layoutParams = lp
        if (total > 0 && pct > 0) {
            val fill = View(this)
            fill.background = bgRound(when { pct >= 80 -> green; pct >= 55 -> accent; else -> red }, 6)
            fill.layoutParams = LinearLayout.LayoutParams(0, -1, pct.toFloat())
            bar.addView(fill)
            val rest = View(this); rest.layoutParams = LinearLayout.LayoutParams(0, -1, (100 - pct).toFloat())
            bar.addView(rest)
        }
        wrap.addView(bar)
        return wrap
    }

    private fun showProgress() {
        clear { showHome() }
        header("📊 Mạnh / yếu của em", "Tính từ mọi câu đã làm trên điện thoại này")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        val c = card(); c.addView(tv("Theo môn", 17f, navy, true)); c.addView(space(8))
        for (s in listOf("toan", "van", "anh")) {
            var cor = 0; var tot = 0
            for (k in topicStats.keys()) if (k.startsWith("$s/")) {
                val a = topicStats.optJSONArray(k) ?: continue
                cor += a.optInt(0); tot += a.optInt(1)
            }
            c.addView(barRow("${subjectIcon(s)} ${subjectName(s)}", cor, tot))
        }
        root.addView(c)

        val weak = mutableListOf<Triple<Topic, Int, Int>>()
        val c2 = card(); c2.addView(tv("Theo chuyên đề", 17f, navy, true)); c2.addView(space(8))
        for (t in topics) {
            val a = topicStats.optJSONArray(t.subject + "/" + t.id)
            val cor = a?.optInt(0) ?: 0; val tot = a?.optInt(1) ?: 0
            if (tot >= 3 && cor * 100 / tot < 60) weak.add(Triple(t, cor, tot))
            c2.addView(barRow("${subjectName(t.subject)} • ${t.name}", cor, tot))
        }
        root.addView(c2)
        if (weak.isNotEmpty()) {
            val c3 = card()
            c3.addView(tv("🎯 Nên ôn trước (đúng dưới 60%)", 17f, red, true)); c3.addView(space(6))
            for ((t, cor, tot) in weak.sortedBy { it.second * 100 / max(1, it.third) }) {
                c3.addView(tv("• ${subjectName(t.subject)} — ${t.name}: $cor/$tot đúng"))
                c3.addView(space(4))
                c3.addView(btn("✏️ Luyện ${t.name}", false) { showPracticePick(t) })
            }
            root.addView(c3)
        }
        // lịch sử
        val c4 = card(); c4.addView(tv("🗂 Lịch sử bài làm (mới nhất trước)", 17f, navy, true)); c4.addView(space(6))
        if (attempts.length() == 0) c4.addView(tv("Chưa có lượt bài nào."))
        val kindName = mapOf("luyen" to "Luyện chuyên đề", "test-nhanh" to "Test nhanh",
            "thi-thu" to "Thi thử", "lam-lai" to "Làm lại câu sai",
            "on-ngat-quang" to "Ôn ngắt quãng", "giao-bai" to "Bài giáo viên giao",
            "de-mau" to "Đề mẫu kho đề")
        for (i in attempts.length() - 1 downTo max(0, attempts.length() - 20)) {
            val a = attempts.optJSONObject(i) ?: continue
            val whenTxt = a.optString("finished_at").replace("T", " ").take(16)
            c4.addView(tv("• $whenTxt — ${kindName[a.optString("kind")] ?: a.optString("kind")}" +
                (if (a.optString("subject").isNotEmpty()) " ${subjectName(a.optString("subject"))}" else "") +
                ": ${fmtScore(a.optDouble("score10"))}/10 (${a.optInt("correct")}/${a.optInt("total")} đúng)"))
            c4.addView(space(4))
        }
        root.addView(c4)
    }

    // ================= đồng bộ với Windows =================
    // Định dạng xuất dùng đúng schema Store của bản Windows (students/attempts/
    // wrong_book/marked) để file JSON mang qua lại được; bản Windows hiện chưa có
    // nút nhập file này thì vẫn xem/lưu trữ được, và nhập ngược vào điện thoại luôn được.
    private fun exportJson(): String {
        val o = JSONObject()
        o.put("app", "QuangDevOnThi10"); o.put("version", "0.6"); o.put("source", "android")
        o.put("exported_at", isoTime(System.currentTimeMillis()))
        val st = JSONObject()
        st.put("id", "android"); st.put("name", studentName.ifBlank { "Học sinh (điện thoại)" })
        st.put("exam_date", examDate); st.put("target_score", 0.0)
        st.put("target_scores", JSONObject().put("toan", targetToan).put("van", targetVan).put("anh", targetAnh))
        st.put("daily_goal_min", dailyGoalMin)
        st.put("reminder_at", reminderAt); st.put("created_at", isoTime(System.currentTimeMillis()))
        o.put("students", JSONArray().put(st))
        o.put("attempts", attempts)
        val wb = JSONArray()
        for (id in wrong.keys()) {
            val q = questions.firstOrNull { it.id == id }
            val e = JSONObject()
            e.put("question_id", id); e.put("subject", q?.subject ?: ""); e.put("topic", q?.topic ?: "")
            e.put("level", q?.level ?: ""); e.put("wrong_count", wrong.optInt(id))
            e.put("last_wrong", isoTime(System.currentTimeMillis()))
            review.optJSONObject(id)?.let {
                e.put("next_review", it.optLong("nextReview")); e.put("review_stage", it.optInt("stage"))
            }
            wb.put(e)
        }
        o.put("wrong_book", JSONObject().put("android", wb))
        o.put("marked", JSONObject().put("android", JSONArray(marked.toList())))
        o.put("topic_stats", topicStats)
        o.put("review", review)   // lịch ôn ngắt quãng (nextReview epochDay + stage)
        o.put("flash", flashProgress); o.put("listening", listeningLog)
        o.put("essay_log", JSONObject().put("android", essayLog))
        o.put("speaking_log", JSONObject().put("android", speakingLog))
        o.put("exam_date", examDate)
        o.put("target_toan", targetToan); o.put("target_van", targetVan); o.put("target_anh", targetAnh)
        o.put("daily_goal_min", dailyGoalMin); o.put("reminder_at", reminderAt)  // v0.3
        o.put("student_name", studentName)
        o.put("exam_date", examDate)
        o.put("target_toan", targetToan); o.put("target_van", targetVan); o.put("target_anh", targetAnh)
        o.put("daily_goal_min", dailyGoalMin); o.put("reminder_at", reminderAt)
        return o.toString(2)
    }

    private fun importJson(raw: String): String {
        val o = JSONObject(raw.trim())
        var addedAttempts = 0
        val knownIds = (0 until attempts.length())
            .mapNotNull { attempts.optJSONObject(it)?.optString("id") }.toMutableSet()
        val inc = o.optJSONArray("attempts") ?: JSONArray()
        for (i in 0 until inc.length()) {
            val a = inc.optJSONObject(i) ?: continue
            val id = a.optString("id")
            if (id.isNotEmpty() && knownIds.contains(id)) continue
            attempts.put(a); knownIds.add(id); addedAttempts++
            // cộng dồn thống kê chuyên đề từ đáp án của lượt bài nhập vào
            val ans = a.optJSONArray("answers") ?: continue
            for (j in 0 until ans.length()) {
                val r = ans.optJSONObject(j) ?: continue
                val key = r.optString("subject") + "/" + r.optString("topic")
                if (key == "/") continue
                val arr = topicStats.optJSONArray(key) ?: JSONArray().put(0).put(0)
                arr.put(0, arr.optInt(0) + if (r.optBoolean("correct")) 1 else 0)
                arr.put(1, arr.optInt(1) + 1)
                topicStats.put(key, arr)
            }
        }
        var addedWrong = 0
        val wbObj = o.optJSONObject("wrong_book")
        if (wbObj != null) for (sid in wbObj.keys()) {
            val arr = wbObj.optJSONArray(sid) ?: continue
            for (i in 0 until arr.length()) {
                val e = arr.optJSONObject(i) ?: continue
                val qid = e.optString("question_id"); if (qid.isEmpty()) continue
                val merged = max(wrong.optInt(qid), e.optInt("wrong_count", 1))
                if (merged != wrong.optInt(qid)) addedWrong++
                wrong.put(qid, merged)
                if (e.has("next_review") && !review.has(qid))
                    review.put(qid, JSONObject().put("nextReview", e.optLong("next_review"))
                        .put("stage", e.optInt("review_stage")))
            }
        }
        var addedMarked = 0
        val mkObj = o.optJSONObject("marked")
        if (mkObj != null) for (sid in mkObj.keys()) {
            val arr = mkObj.optJSONArray(sid) ?: continue
            for (i in 0 until arr.length()) if (marked.add(arr.optString(i))) addedMarked++
        }
        val incReview = o.optJSONObject("review")
        if (incReview != null) for (qid in incReview.keys()) {
            val r = incReview.optJSONObject(qid) ?: continue
            val cur = review.optJSONObject(qid)
            // giữ lịch đến hạn sớm hơn để không bỏ lỡ buổi ôn
            if (cur == null || r.optLong("nextReview", Long.MAX_VALUE) < cur.optLong("nextReview", Long.MAX_VALUE))
                review.put(qid, r)
        }
        val incFlash = o.optJSONObject("flash")
        if (incFlash != null) for (cid in incFlash.keys()) {
            val incSt = incFlash.optJSONObject(cid) ?: continue
            val curSt = flashProgress.optJSONObject(cid)
            if (curSt == null || incSt.optInt("reviews") > curSt.optInt("reviews"))
                flashProgress.put(cid, incSt)
        }
        // v0.6: gộp lịch sử bài văn/luyện nói (map Windows hoặc mảng Android)
        fun mergeLog(incoming: JSONArray?, target: JSONArray, keyOf: (JSONObject) -> String) {
            if (incoming == null) return
            val seen = (0 until target.length()).mapNotNull { target.optJSONObject(it) }
                .map(keyOf).toMutableSet()
            for (i in 0 until incoming.length()) {
                val rec = incoming.optJSONObject(i) ?: continue
                if (seen.add(keyOf(rec))) target.put(rec)
            }
        }
        fun flattenLog(v: Any?): JSONArray? = when (v) {
            is JSONArray -> v
            is JSONObject -> JSONArray().also { out -> for (sid in v.keys()) {
                val arr = v.optJSONArray(sid) ?: continue
                for (i in 0 until arr.length()) arr.optJSONObject(i)?.let { out.put(it) } } }
            else -> null
        }
        mergeLog(flattenLog(o.opt("essay_log")), essayLog) {
            it.optString("prompt") + it.optLong("at") + it.optString("essay").take(40) }
        mergeLog(flattenLog(o.opt("speaking_log")), speakingLog) {
            it.optString("item_id") + it.optLong("at") + it.optString("heard") }
        if (examDate.isBlank()) examDate = o.optString("exam_date")
        if (targetToan == 0.0) targetToan = o.optDouble("target_toan")
        if (targetVan == 0.0) targetVan = o.optDouble("target_van")
        if (targetAnh == 0.0) targetAnh = o.optDouble("target_anh")
        if (reminderAt.isBlank()) reminderAt = o.optString("reminder_at")
        val name = o.optString("student_name")
        if (studentName.isBlank() && name.isNotBlank()) studentName = name
        saveProgress()
        return "Đã nhập: +$addedAttempts lượt bài, sổ câu sai cập nhật $addedWrong câu, +$addedMarked câu đánh dấu."
    }

    private val reqCreateDoc = 101
    private val reqOpenDoc = 102

    // ================= v0.5: Phòng thi trực tuyến + thi đấu 1-1 =================
    // Điện thoại cùng Wi-Fi với máy tính chủ phòng: nhập địa chỉ máy chủ
    // (IP:cổng giáo viên đưa, ví dụ 192.168.1.10:8796) + mã phòng/mã thách
    // đấu 6 ký tự, app mở trang nhẹ /phong ngay trong app (WebView) hoặc
    // trình duyệt ngoài. Quét QR trên màn hình giáo viên bằng camera điện
    // thoại cũng mở thẳng trang vào phòng. Giới hạn: cần cùng mạng LAN,
    // máy chủ phải đang chạy bản Windows; điểm thưởng/xếp hạng lưu trên
    // máy chủ, không đồng bộ về tiến độ offline của điện thoại.
    private fun showArena() {
        clear { showHome() }
        header("🏫 Phòng thi & thi đấu 1-1",
            "Cùng Wi-Fi với máy tính chủ phòng. Nhập địa chỉ máy chủ + mã 6 ký tự.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        val prefs = getSharedPreferences("onthi10", MODE_PRIVATE)
        val c = card()
        c.addView(tv("Địa chỉ máy chủ (IP:cổng)", 15f, navy, true)); c.addView(space(4))
        val server = EditText(this)
        server.setText(prefs.getString("arena_server", ""))
        server.hint = "Ví dụ: 192.168.1.10:8796"
        c.addView(server); c.addView(space(8))
        c.addView(tv("Mã phòng / mã thách đấu (6 ký tự)", 15f, navy, true)); c.addView(space(4))
        val code = EditText(this); code.hint = "Ví dụ: K7QX2M"
        c.addView(code); c.addView(space(10))
        fun joinUrl(kind: String): String? {
            var host = server.text.toString().trim()
                .removePrefix("http://").removePrefix("https://").trimEnd('/')
            val cd = code.text.toString().trim().uppercase()
            if (host.isBlank() || cd.length != 6) {
                Toast.makeText(this, "Nhập đủ địa chỉ máy chủ và mã 6 ký tự", Toast.LENGTH_LONG).show()
                return null
            }
            if (!host.contains(":")) host += ":8796"
            prefs.edit().putString("arena_server", host).apply()
            return "http://$host/phong?$kind=$cd"
        }
        c.addView(btn("🏫 Vào phòng thi (trong app)") { joinUrl("code")?.let { openArenaWeb(it) } })
        c.addView(btn("⚔️ Nhận thách đấu 1-1 (trong app)", false) { joinUrl("duel")?.let { openArenaWeb(it) } })
        c.addView(btn("🌐 Mở bằng trình duyệt ngoài", false) {
            joinUrl("code")?.let {
                try { startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(it))) }
                catch (e: Exception) { Toast.makeText(this, "Không mở được trình duyệt", Toast.LENGTH_LONG).show() }
            }
        })
        root.addView(c)
        val c2 = card()
        c2.addView(tv("ℹ️ Cách dùng & giới hạn", 16f, navy, true)); c2.addView(space(4))
        c2.addView(tv("• Giáo viên tạo phòng/trận trên máy tính (tab Phòng thi & Thi đấu) rồi đọc mã + địa chỉ máy chủ, hoặc chiếu QR để quét bằng camera điện thoại (mở trình duyệt vào thẳng phòng).\n" +
            "• Điện thoại và máy chủ phải cùng Wi-Fi; khác mạng/4G không vào được.\n" +
            "• Đồng hồ, chấm điểm, xếp hạng theo máy chủ; điểm thưởng lưu trên máy chủ.\n" +
            "• Đấu cùng máy hai lượt luân phiên chơi trên bản Windows (tab Phòng thi & Thi đấu)."))
        root.addView(c2)
    }

    private fun openArenaWeb(url: String) {
        clear { showArena() }
        header("🏫 Phòng thi trực tuyến", url)
        root.addView(btn("⬅ Quay lại nhập mã", false) { showArena() })
        val wv = WebView(this)
        wv.settings.javaScriptEnabled = true
        wv.settings.domStorageEnabled = true
        wv.webViewClient = WebViewClient()
        wv.layoutParams = LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, dp(640))
        root.addView(wv)
        wv.loadUrl(url)
    }

    private fun showSync() {
        clear { showHome() }
        header("🔄 Đồng bộ với máy tính",
            "Xuất tiến độ thành file/chuỗi JSON mang sang Windows và ngược lại. Không cần mạng, không tài khoản.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })

        val c = card()
        c.addView(tv("📤 Xuất tiến độ", 17f, navy, true)); c.addView(space(6))
        c.addView(tv("Gồm: ${attempts.length()} lượt bài, sổ câu sai ${wrong.length()} câu, " +
            "${marked.size} câu đánh dấu. Định dạng JSON cùng schema bản Windows."))
        c.addView(space(8))
        val out = EditText(this); out.setText(exportJson()); out.textSize = 11f
        out.minLines = 5; out.maxLines = 10
        out.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
        c.addView(out); c.addView(space(8))
        c.addView(btn("📋 Sao chép chuỗi JSON") {
            val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
            cm.setPrimaryClip(ClipData.newPlainText("QuangDevOnThi10", exportJson()))
            Toast.makeText(this, "Đã sao chép. Dán vào Zalo/email/file để mang sang máy tính.", Toast.LENGTH_LONG).show()
        })
        c.addView(btn("↗️ Chia sẻ qua ứng dụng khác", false) {
            val i = Intent(Intent.ACTION_SEND); i.type = "text/plain"
            i.putExtra(Intent.EXTRA_SUBJECT, "Tiến độ QuangDev Ôn Thi 10")
            i.putExtra(Intent.EXTRA_TEXT, exportJson())
            startActivity(Intent.createChooser(i, "Chia sẻ tiến độ"))
        })
        c.addView(btn("💾 Lưu thành file .json", false) {
            val i = Intent(Intent.ACTION_CREATE_DOCUMENT)
            i.addCategory(Intent.CATEGORY_OPENABLE); i.type = "application/json"
            i.putExtra(Intent.EXTRA_TITLE, "quangdev-on-thi-10-tien-do.json")
            try { startActivityForResult(i, reqCreateDoc) }
            catch (e: Exception) { Toast.makeText(this, "Máy không hỗ trợ lưu file, hãy dùng Sao chép.", Toast.LENGTH_LONG).show() }
        })
        root.addView(c)

        val c2 = card()
        c2.addView(tv("📥 Nhập tiến độ", 17f, navy, true)); c2.addView(space(6))
        c2.addView(tv("Dán chuỗi JSON xuất từ máy tính/điện thoại khác, hoặc chọn file .json. " +
            "Dữ liệu được gộp thêm, không xóa tiến độ hiện có; lượt bài trùng mã sẽ bỏ qua."))
        c2.addView(space(8))
        val inp = EditText(this); inp.hint = "Dán chuỗi JSON vào đây…"; inp.textSize = 12f
        inp.minLines = 4; inp.maxLines = 8
        inp.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
        c2.addView(inp); c2.addView(space(8))
        c2.addView(btn("📥 Nhập từ chuỗi đã dán") {
            try {
                val msg = importJson(inp.text.toString())
                Toast.makeText(this, msg, Toast.LENGTH_LONG).show(); showSync()
            } catch (e: Exception) {
                Toast.makeText(this, "Chuỗi JSON không đọc được: ${e.message}", Toast.LENGTH_LONG).show()
            }
        })
        c2.addView(btn("📂 Nhập từ file .json", false) {
            val i = Intent(Intent.ACTION_OPEN_DOCUMENT)
            i.addCategory(Intent.CATEGORY_OPENABLE); i.type = "*/*"
            try { startActivityForResult(i, reqOpenDoc) }
            catch (e: Exception) { Toast.makeText(this, "Máy không hỗ trợ chọn file, hãy dán chuỗi JSON.", Toast.LENGTH_LONG).show() }
        })
        root.addView(c2)

        val c3 = card()
        c3.addView(tv("ℹ️ Giới hạn đồng bộ v0.4", 16f, navy, true)); c3.addView(space(4))
        c3.addView(tv("• Đồng bộ thủ công bằng file/chuỗi JSON (chưa tự động qua mạng/tài khoản).\n" +
            "• File xuất dùng đúng schema dữ liệu của bản Windows (students/attempts/wrong_book/marked). " +
            "Nếu bản Windows chưa có nút nhập, file vẫn lưu trữ/xem được và nhập ngược vào điện thoại luôn hoạt động.\n" +
            "• Gộp dữ liệu theo mã lượt bài: nhập lại cùng một file nhiều lần không bị nhân đôi."))
        root.addView(c3)
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == reqSpeech) {
            if (resultCode == RESULT_OK) {
                val heard = data?.getStringArrayListExtra(
                    android.speech.RecognizerIntent.EXTRA_RESULTS)?.firstOrNull() ?: ""
                if (heard.isNotBlank()) {
                    pendingSpeakHeard?.setText(heard)
                    scoreSpeakingNow()
                } else Toast.makeText(this, "Không nghe rõ — đọc to, rõ rồi thử lại nhé.",
                    Toast.LENGTH_LONG).show()
            } else Toast.makeText(this, "Đã hủy ghi âm hoặc máy không nhận dạng được " +
                "(dịch vụ nhận dạng thường cần mạng).", Toast.LENGTH_LONG).show()
            return
        }
        if (requestCode == reqV09Image) {
            val imgUri = data?.data
            if (resultCode == RESULT_OK && imgUri != null) gradeHandwritingImage(imgUri)
            else Toast.makeText(this, "Đã hủy chọn ảnh.", Toast.LENGTH_SHORT).show()
            return
        }
        if (resultCode != RESULT_OK) return
        val uri: Uri = data?.data ?: return
        try {
            when (requestCode) {
                reqCreateDoc -> {
                    contentResolver.openOutputStream(uri)?.use { it.write(exportJson().toByteArray(Charsets.UTF_8)) }
                    Toast.makeText(this, "Đã lưu file tiến độ.", Toast.LENGTH_LONG).show()
                }
                reqOpenDoc -> {
                    val raw = contentResolver.openInputStream(uri)?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: ""
                    Toast.makeText(this, importJson(raw), Toast.LENGTH_LONG).show()
                    showSync()
                }
            }
        } catch (e: Exception) {
            Toast.makeText(this, "Không xử lý được file: ${e.message}", Toast.LENGTH_LONG).show()
        }
    }

    // ================= v0.3: Flashcard / Nghe / In ấn / Kho đề =================
    private data class FlashCard(
        val id: String, val deck: String, val topic: String,
        val front: String, val back: String, val extra: String = ""
    )
    private data class ListeningItem(
        val id: String, val title: String, val level: String,
        val text: String, val cloze: String, val answer: String
    )

    private fun buildFlashcards(): List<FlashCard> {
        val out = mutableListOf<FlashCard>()
        for (t in topics.filter { it.subject == "toan" }) {
            t.formulas.forEachIndexed { i, f ->
                out.add(FlashCard(
                    "fc-toan-${t.id}-${i + 1}", "toan", t.name,
                    "Công thức / ghi nhớ — ${t.name} (thẻ ${i + 1}/${t.formulas.size}). Tự nhớ rồi lật thẻ!",
                    f, "Ví dụ: ${t.exQ} → ${t.exA}"))
            }
        }
        for (v in vocab) out.add(FlashCard(
            "fc-" + v.optString("id"), "anh", v.optString("theme"),
            v.optString("word") + " (" + v.optString("pos") + ")",
            v.optString("meaning"), "Ví dụ: " + v.optString("example")))
        for (l in literature) out.add(FlashCard(
            "fc-" + l.optString("id"), "van",
            l.optString("work") + " — " + l.optString("author"),
            l.optString("front"), l.optString("back")))
        return out
    }

    private fun deckName(d: String) = when (d) {
        "toan" -> "🧮 Công thức Toán"; "anh" -> "🔤 Từ vựng Tiếng Anh"
        else -> "📖 Dẫn chứng Ngữ văn"
    }

    // Ôn ngắt quãng flashcard 1/3/7 ngày: thuộc giãn mốc, chưa thuộc về +1.
    private fun flashDue(cardId: String): Boolean {
        val st = flashProgress.optJSONObject(cardId) ?: return true
        if (st.optBoolean("known")) return false
        return st.optLong("nextReview", 0L) <= todayEpochDay()
    }

    private fun markFlash(card: FlashCard, known: Boolean) {
        val today = todayEpochDay()
        val prev = flashProgress.optJSONObject(card.id)
        val reviews = (prev?.optInt("reviews") ?: 0) + 1
        val st = JSONObject().put("reviews", reviews)
        if (!known) {
            st.put("stage", 0).put("known", false).put("nextReview", today + 1)
        } else if (prev == null) {
            st.put("stage", 0).put("known", false).put("nextReview", today + 1)
        } else when (prev.optInt("stage", 0)) {
            0 -> st.put("stage", 1).put("known", false).put("nextReview", today + 3)
            1 -> st.put("stage", 2).put("known", false).put("nextReview", today + 7)
            2 -> st.put("stage", 3).put("known", false).put("nextReview", today + 7)
            else -> st.put("stage", 3).put("known", true).put("nextReview", 0L)
        }
        flashProgress.put(card.id, st)
        saveProgress()
    }

    private var flashDeck = "anh"
    private var flashTopic = ""
    private var flashDueOnly = false
    private var flashCards: List<FlashCard> = emptyList()
    private var flashIdx = 0
    private var flashFlipped = false

    private fun showFlashHome() {
        clear { showHome() }
        val all = buildFlashcards()
        val due = all.count { flashDue(it.id) }
        val known = all.count { flashProgress.optJSONObject(it.id)?.optBoolean("known") == true }
        header("🃏 Flashcard", "Lật thẻ, đánh dấu thuộc/chưa thuộc, ôn ngắt quãng 1/3/7 ngày.\n" +
            "Tổng ${all.size} thẻ • đến hạn hôm nay: $due • đã thuộc hẳn: $known")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        for (d in listOf("toan", "anh", "van")) {
            val n = all.count { it.deck == d }
            val dn = all.count { it.deck == d && flashDue(it.id) }
            root.addView(btn("${deckName(d)} — $n thẻ (đến hạn $dn)") { showFlashTopics(d) })
        }
        root.addView(btn("🔁 Ôn thẻ đến hạn hôm nay ($due)", due > 0) {
            startFlash(all.filter { flashDue(it.id) }.shuffled(), "Thẻ đến hạn hôm nay")
        })
    }

    private fun showFlashTopics(deck: String) {
        flashDeck = deck
        clear { showFlashHome() }
        header(deckName(deck), "Chọn chuyên đề/chủ đề, hoặc học tất cả / xáo trộn")
        root.addView(btn("⬅ Chọn bộ thẻ khác", false) { showFlashHome() })
        val cards = buildFlashcards().filter { it.deck == deck }
        root.addView(btn("▶️ Học tất cả ${cards.size} thẻ") { startFlash(cards, deckName(deck)) })
        root.addView(btn("🔀 Xáo trộn tất cả", false) { startFlash(cards.shuffled(), deckName(deck) + " (xáo trộn)") })
        val due = cards.filter { flashDue(it.id) }
        root.addView(btn("🔁 Chỉ thẻ đến hạn hôm nay (${due.size})", due.isNotEmpty()) {
            startFlash(due.shuffled(), deckName(deck) + " — đến hạn")
        })
        root.addView(space(4))
        root.addView(tv("Theo chuyên đề / chủ đề", 17f, navy, true)); root.addView(space(8))
        for (topic in cards.map { it.topic }.distinct()) {
            val tc = cards.filter { it.topic == topic }
            root.addView(btn("$topic — ${tc.size} thẻ", false) {
                startFlash(tc.shuffled(), topic)
            })
        }
    }

    private fun startFlash(cards: List<FlashCard>, title: String) {
        if (cards.isEmpty()) {
            Toast.makeText(this, "Không có thẻ nào ở mục này.", Toast.LENGTH_SHORT).show(); return
        }
        flashCards = cards; flashIdx = 0; flashFlipped = false
        showFlashCard(title)
    }

    private fun showFlashCard(title: String) {
        clear { showFlashHome() }
        val c = flashCards[flashIdx]
        val st = flashProgress.optJSONObject(c.id)
        val stateTxt = when {
            st == null -> "thẻ mới"
            st.optBoolean("known") -> "đã thuộc hẳn ★"
            flashDue(c.id) -> "đến hạn ôn hôm nay • vòng ${(st.optInt("stage") + 1)}/4"
            else -> "ôn lại ngày ${fmtEpochDay(st.optLong("nextReview"))} • vòng ${(st.optInt("stage") + 1)}/4"
        }
        header("🃏 $title", "Thẻ ${flashIdx + 1}/${flashCards.size} • ${deckName(c.deck)} • ${c.topic} • $stateTxt")
        val cardBox = card()
        cardBox.background = bgRound(if (flashFlipped) Color.rgb(220, 252, 231) else Color.rgb(232, 238, 252))
        cardBox.addView(tv(if (flashFlipped) "Mặt sau — đáp án (bấm thẻ để lật lại)"
            else "Mặt trước — tự nhớ rồi bấm thẻ để lật", 13f, muted))
        cardBox.addView(space(10))
        cardBox.addView(tv(if (flashFlipped) c.back else c.front, 21f, ink, true))
        if (flashFlipped && c.extra.isNotBlank()) {
            cardBox.addView(space(8)); cardBox.addView(tv(c.extra, 15f, muted))
        }
        cardBox.setOnClickListener { flashFlipped = !flashFlipped; showFlashCard(title) }
        root.addView(cardBox)
        if (c.deck == "anh")
            root.addView(btn("🔊 Đọc từ tiếng Anh", false) { speakEn(c.front.substringBefore(" ("), 0.9f) })
        val row = LinearLayout(this); row.orientation = LinearLayout.HORIZONTAL
        val bNo = btn("✗ Chưa thuộc") {
            markFlash(c, false); Toast.makeText(this, "Hẹn ôn lại ngày mai.", Toast.LENGTH_SHORT).show()
            flashNext(title)
        }
        val bYes = btn("✓ Thuộc rồi") {
            markFlash(c, true)
            val nst = flashProgress.optJSONObject(c.id)
            Toast.makeText(this, if (nst?.optBoolean("known") == true) "Đã thuộc hẳn! ★"
                else "Ôn lại ngày ${fmtEpochDay(nst?.optLong("nextReview") ?: todayEpochDay())}.",
                Toast.LENGTH_SHORT).show()
            flashNext(title)
        }
        bNo.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
        bYes.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
        row.addView(bNo); row.addView(bYes); root.addView(row)
        val row2 = LinearLayout(this); row2.orientation = LinearLayout.HORIZONTAL
        val bPrev = btn("← Thẻ trước", false) {
            flashIdx = (flashIdx - 1 + flashCards.size) % flashCards.size
            flashFlipped = false; showFlashCard(title)
        }
        val bNext = btn("Thẻ tiếp →", false) { flashNext(title) }
        bPrev.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
        bNext.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
        row2.addView(bPrev); row2.addView(bNext); root.addView(row2)
        root.addView(btn("⬅ Về mục Flashcard", false) { showFlashHome() })
    }

    private fun flashNext(title: String) {
        if (flashIdx < flashCards.size - 1) {
            flashIdx++; flashFlipped = false; showFlashCard(title)
        } else {
            Toast.makeText(this, "Hết bộ thẻ này rồi!", Toast.LENGTH_LONG).show(); showFlashHome()
        }
    }

    // ---- Nghe tiếng Anh bằng TextToSpeech của máy ----
    private var tts: TextToSpeech? = null
    private var ttsReady = false
    private var ttsHasEnglish = false

    private fun initTts() {
        if (tts != null) return
        tts = TextToSpeech(this) { status ->
            ttsReady = status == TextToSpeech.SUCCESS
            if (ttsReady) {
                val r = tts?.setLanguage(Locale.US)
                ttsHasEnglish = r != TextToSpeech.LANG_MISSING_DATA &&
                    r != TextToSpeech.LANG_NOT_SUPPORTED
            }
        }
    }

    private fun speakEn(text: String, rate: Float) {
        initTts()
        val engine = tts
        if (engine == null || !ttsReady) {
            Toast.makeText(this, "Giọng đọc (TTS) đang khởi động hoặc máy chưa có TTS. " +
                "Cài giọng tiếng Anh trong Cài đặt → Ngôn ngữ → Chuyển văn bản thành giọng nói.",
                Toast.LENGTH_LONG).show()
            return
        }
        if (!ttsHasEnglish)
            Toast.makeText(this, "Máy chưa có giọng tiếng Anh — vẫn đọc bằng giọng mặc định. " +
                "Nên cài giọng English trong cài đặt TTS của máy.", Toast.LENGTH_LONG).show()
        engine.setSpeechRate(rate)
        engine.speak(text, TextToSpeech.QUEUE_FLUSH, null, "onthi10")
    }

    private fun normalizeWordsKt(s: String): List<String> =
        s.lowercase(Locale.ROOT).replace(Regex("[^a-z0-9' ]"), " ")
            .split(Regex("\\s+")).filter { it.isNotEmpty() }

    // Chấm chép chính tả theo dãy từ chung dài nhất (LCS).
    private fun gradeDictationKt(text: String, given: String): Double {
        val want = normalizeWordsKt(text); val got = normalizeWordsKt(given)
        if (want.isEmpty() || got.isEmpty()) return 0.0
        val dp = Array(want.size + 1) { IntArray(got.size + 1) }
        for (i in 1..want.size) for (j in 1..got.size) {
            dp[i][j] = if (want[i - 1] == got[j - 1]) dp[i - 1][j - 1] + 1
            else max(dp[i - 1][j], dp[i][j - 1])
        }
        return dp[want.size][got.size].toDouble() / want.size
    }

    private var listenRate = 0.9f

    private fun showListeningHome() {
        clear { showHome() }
        header("🎧 Nghe tiếng Anh", "Chép chính tả + điền từ còn thiếu, chấm ngay.\n" +
            "Bài nghe đọc bằng giọng đọc (TTS) của điện thoại — cần có giọng tiếng Anh trên máy " +
            "(Cài đặt → Ngôn ngữ → Chuyển văn bản thành giọng nói). Không cần mạng.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        if (listeningItems.isEmpty()) {
            val c = card(); c.addView(tv("Chưa có dữ liệu bài nghe trong bản này.", 16f, red, true))
            root.addView(c); return
        }
        for ((i, it) in listeningItems.withIndex()) {
            root.addView(btn("${it.title} — ${it.level} (${normalizeWordsKt(it.text).size} từ)", false) {
                showListeningItem(i, "dictation")
            })
        }
    }

    private fun showListeningItem(idx: Int, mode: String) {
        clear { showListeningHome() }
        val it = listeningItems[idx]
        header("🎧 ${it.title}", "${it.level} • " +
            if (mode == "cloze") "Nghe và điền từ còn thiếu" else "Nghe và chép lại cả câu/đoạn")
        root.addView(btn("⬅ Danh sách bài nghe", false) { showListeningHome() })
        val rowMode = LinearLayout(this); rowMode.orientation = LinearLayout.HORIZONTAL
        val bDic = btn("✍️ Chép chính tả", mode == "dictation") { showListeningItem(idx, "dictation") }
        val bCloze = btn("🧩 Điền từ còn thiếu", mode == "cloze") { showListeningItem(idx, "cloze") }
        bDic.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
        bCloze.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
        rowMode.addView(bDic); rowMode.addView(bCloze); root.addView(rowMode)

        val c = card()
        c.addView(tv("Tốc độ đọc: ${listenRate}× (bấm để đổi)", 15f, navy, true)); c.addView(space(6))
        val rowRate = LinearLayout(this); rowRate.orientation = LinearLayout.HORIZONTAL
        for (r in listOf(0.6f, 0.8f, 0.9f, 1.0f, 1.2f)) {
            val b = btn("${r}×", listenRate == r) { listenRate = r; showListeningItem(idx, mode) }
            b.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(6) }
            rowRate.addView(b)
        }
        c.addView(rowRate); c.addView(space(6))
        if (mode == "cloze") {
            c.addView(tv(it.cloze, 17f, ink, true)); c.addView(space(8))
        }
        val input = EditText(this)
        input.hint = if (mode == "cloze") "Gõ từ còn thiếu…" else "Gõ những gì em nghe được…"
        input.textSize = 16f
        if (mode == "dictation") { input.minLines = 3; input.maxLines = 6 }
        c.addView(input); c.addView(space(8))
        val result = LinearLayout(this); result.orientation = LinearLayout.VERTICAL
        c.addView(btn("🔊 Nghe bài") { speakEn(it.text, listenRate) })
        c.addView(btn("⏹ Dừng đọc", false) { tts?.stop() })
        c.addView(btn("✔ Kiểm tra ngay") {
            val given = input.text.toString()
            val ratio = if (mode == "cloze") {
                if (normalizeWordsKt(given) == normalizeWordsKt(it.answer)) 1.0 else 0.0
            } else gradeDictationKt(it.text, given)
            listeningLog.put(JSONObject().put("item_id", it.id).put("mode", mode)
                .put("ratio", ratio).put("at", System.currentTimeMillis()))
            saveProgress()
            result.removeAllViews(); result.addView(space(6))
            result.addView(tv(
                when {
                    ratio >= 0.99 -> "✅ Đúng hết! 🎉"
                    ratio > 0 -> "🟡 Đúng ${(ratio * 100).toInt()}% — nghe lại và sửa nhé."
                    else -> "❌ Chưa đúng — nghe lại chậm hơn nhé."
                }, 17f, if (ratio >= 0.99) green else if (ratio > 0) accent else red, true))
            result.addView(space(4))
            result.addView(tv("Câu/đoạn đúng: ${it.text}", 16f, navy, true))
            if (mode == "cloze") {
                result.addView(space(4)); result.addView(tv("Từ còn thiếu: ${it.answer}", 16f, navy, true))
            }
        })
        c.addView(result)
        root.addView(c)
        if (idx < listeningItems.size - 1)
            root.addView(btn("Bài tiếp →", false) { showListeningItem(idx + 1, mode) })
    }

    // ---- Sổ tay công thức + phiếu bài tập: in / chia sẻ ----
    private fun htmlEsc(s: String) = s.replace("&", "&amp;").replace("<", "&lt;")
        .replace(">", "&gt;").replace("\"", "&quot;")

    private var printWebView: WebView? = null

    private fun printHtml(title: String, html: String) {
        try {
            val webView = WebView(this)
            printWebView = webView
            webView.webViewClient = object : WebViewClient() {
                override fun onPageFinished(view: WebView, url: String?) {
                    val pm = getSystemService(Context.PRINT_SERVICE) as PrintManager
                    pm.print(title, view.createPrintDocumentAdapter(title), null)
                }
            }
            webView.loadDataWithBaseURL(null, html, "text/html", "UTF-8", null)
        } catch (e: Exception) {
            Toast.makeText(this, "Máy không in được trực tiếp, hãy dùng Chia sẻ để gửi file/text.",
                Toast.LENGTH_LONG).show()
        }
    }

    private fun shareText(title: String, text: String) {
        val i = Intent(Intent.ACTION_SEND)
        i.type = "text/plain"
        i.putExtra(Intent.EXTRA_SUBJECT, title)
        i.putExtra(Intent.EXTRA_TEXT, text)
        try { startActivity(Intent.createChooser(i, title)) }
        catch (e: Exception) {
            val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
            cm.setPrimaryClip(ClipData.newPlainText(title, text))
            Toast.makeText(this, "Đã sao chép nội dung vào bộ nhớ tạm.", Toast.LENGTH_LONG).show()
        }
    }

    private fun formulasText(subject: String?): String = buildString {
        append("SỔ TAY CÔNG THỨC — QuangDev Ôn Thi 10\n")
        for (t in topics.filter { subject == null || it.subject == subject }) {
            append("\n${subjectName(t.subject)} — ${t.name}\n${t.theory}\n")
            t.formulas.forEach { append("• $it\n") }
            if (t.exQ.isNotBlank()) append("Ví dụ: ${t.exQ} → ${t.exA}\n")
            if (t.errors.isNotEmpty()) append("Lỗi hay mắc: ${t.errors.joinToString("; ")}\n")
            if (t.tips.isNotEmpty()) append("Mẹo: ${t.tips.joinToString("; ")}\n")
        }
    }

    private fun formulasHtml(subject: String?): String =
        "<html><head><meta charset='utf-8'><style>body{font-family:sans-serif;line-height:1.55}" +
            "h1{color:#0b1f4b}h2{color:#14306e}.f{background:#f6f8ff;padding:8px 12px;margin:6px 0;border-radius:8px}</style></head><body>" +
            "<h1>Sổ tay công thức${if (subject != null) " — " + subjectName(subject) else ""}</h1>" +
            topics.filter { subject == null || it.subject == subject }.joinToString("") { t ->
                "<h2>${htmlEsc(subjectName(t.subject))} — ${htmlEsc(t.name)}</h2><p>${htmlEsc(t.theory)}</p>" +
                    t.formulas.joinToString("") { "<div class='f'>${htmlEsc(it)}</div>" } +
                    (if (t.exQ.isNotBlank()) "<p><b>Ví dụ:</b> ${htmlEsc(t.exQ)}<br><b>Lời giải:</b> ${htmlEsc(t.exA)}</p>" else "") +
                    (if (t.errors.isNotEmpty()) "<p><b>Lỗi hay mắc:</b> ${htmlEsc(t.errors.joinToString("; "))}</p>" else "") +
                    (if (t.tips.isNotEmpty()) "<p><b>Mẹo:</b> ${htmlEsc(t.tips.joinToString("; "))}</p>" else "")
            } + "</body></html>"

    private fun worksheetText(title: String, qs: List<Question>): String = buildString {
        append("$title\nHọ và tên: ………………… Lớp: …… Ngày: …/…/……\n")
        qs.forEachIndexed { i, q ->
            append("\nCâu ${i + 1}. ")
            if (q.passage.isNotBlank()) append("[${q.passage}]\n")
            append(q.question + "\n")
            q.items.forEachIndexed { j, item -> append("${j + 1}. $item\n") }
            q.options.forEachIndexed { j, o ->
                append(if (q.type == "ghep-noi" || q.type == "sap-xep") "${j + 1}. ${stripLetter(o)}\n"
                else "${'A' + j}. ${stripLetter(o)}\n")
            }
        }
        append("\n\n===== ĐÁP ÁN + LỜI GIẢI (trang cuối) =====\n")
        qs.forEachIndexed { i, q ->
            append("\nCâu ${i + 1}. ${answerDisplay(q)}")
            if (q.explanation.isNotBlank()) append("\n${q.explanation}")
            append("\n")
        }
    }

    private fun worksheetHtml(title: String, subtitle: String, qs: List<Question>): String =
        "<html><head><meta charset='utf-8'><style>body{font-family:sans-serif;line-height:1.55}" +
            "h1{color:#0b1f4b}.q{margin:14px 0;page-break-inside:avoid}.passage{background:#fffbeb;" +
            "border-left:4px solid #d97706;padding:8px 12px}.key{page-break-before:always}</style></head><body>" +
            "<h1>${htmlEsc(title)}</h1><p>${htmlEsc(subtitle)}</p>" +
            "<p>Họ và tên: ……………………… Lớp: …… Ngày: …/…/……</p>" +
            qs.mapIndexed { i, q ->
                "<div class='q'><b>Câu ${i + 1}.</b> " +
                    (if (q.passage.isNotBlank()) "<div class='passage'>${htmlEsc(q.passage)}</div>" else "") +
                    htmlEsc(q.question) +
                    (if (q.items.isNotEmpty()) "<br>" + q.items.mapIndexed { j, item ->
                        "${j + 1}. ${htmlEsc(item)}" }.joinToString("<br>") else "") +
                    (if (q.options.isNotEmpty()) "<br>" + q.options.mapIndexed { j, o ->
                        (if (q.type == "ghep-noi" || q.type == "sap-xep") "${j + 1}. " else "${'A' + j}. ") +
                            htmlEsc(stripLetter(o)) }.joinToString("<br>") else "") +
                    "</div>"
            }.joinToString("") +
            "<div class='key'><h1>Đáp án + lời giải</h1>" +
            qs.mapIndexed { i, q ->
                "<div class='q'><b>Câu ${i + 1}.</b> <b>${htmlEsc(answerDisplay(q))}</b>" +
                    (if (q.explanation.isNotBlank()) "<br>${htmlEsc(q.explanation)}" else "") + "</div>"
            }.joinToString("") + "</div></body></html>"

    private fun showPrintHome() {
        clear { showHome() }
        header("🖨 Sổ tay & phiếu bài tập", "In trực tiếp (máy in/PDF qua Android Print) hoặc chia sẻ text/HTML. " +
            "Đáp án phiếu bài tập nằm ở trang cuối.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        root.addView(tv("Sổ tay công thức theo chuyên đề", 17f, navy, true)); root.addView(space(8))
        for (s in listOf("toan", "van", "anh")) {
            val c = card()
            c.addView(tv("${subjectIcon(s)} Sổ tay ${subjectName(s)}", 16f, navy, true)); c.addView(space(6))
            c.addView(btn("🖨 In / lưu PDF sổ tay ${subjectName(s)}") {
                printHtml("Sổ tay công thức ${subjectName(s)}", formulasHtml(s))
            })
            c.addView(btn("📤 Chia sẻ text sổ tay ${subjectName(s)}", false) {
                shareText("Sổ tay công thức ${subjectName(s)}", formulasText(s))
            })
            root.addView(c)
        }
        root.addView(tv("Phiếu bài tập (đáp án trang cuối)", 17f, navy, true)); root.addView(space(8))
        for (s in listOf("toan", "van", "anh")) {
            for (n in listOf(10, 20)) {
                root.addView(btn("📝 Phiếu ${subjectName(s)} $n câu — in/chia sẻ", false) {
                    val qs = pickQuestions(s, n)
                    showWorksheetPreview("Phiếu bài tập ${subjectName(s)} ($n câu)", qs)
                })
            }
        }
    }

    private fun showWorksheetPreview(title: String, qs: List<Question>) {
        clear { showPrintHome() }
        header("📝 $title", "${qs.size} câu • đáp án ở trang cuối khi in/chia sẻ")
        root.addView(btn("⬅ Chọn phiếu khác", false) { showPrintHome() })
        root.addView(btn("🖨 In / lưu PDF phiếu này") {
            printHtml(title, worksheetHtml(title, "QuangDev Ôn Thi 10", qs))
        })
        root.addView(btn("📤 Chia sẻ text (kèm đáp án cuối)", false) {
            shareText(title, worksheetText(title, qs))
        })
        root.addView(btn("📤 Chia sẻ HTML (kèm đáp án cuối)", false) {
            shareText(title, worksheetHtml(title, "QuangDev Ôn Thi 10", qs))
        })
        val c = card()
        c.addView(tv(qs.mapIndexed { i, q -> "Câu ${i + 1}. ${q.question}" }.joinToString("\n\n")))
        root.addView(c)
    }

    // ---- Kho đề mẫu tỉnh/năm: ma trận chuyên đề/mức độ + seed cố định ----
    private val examBankYears = listOf("2024-2025", "2025-2026", "2026-2027")

    private fun examSetSeed(id: String): Int {
        var h = 7
        for (ch in id) h = h * 31 + ch.code
        return if (h == Int.MIN_VALUE) 0 else kotlin.math.abs(h)
    }

    private fun topicAllocationKt(subject: String, total: Int, seed: Int): Map<String, Int> {
        val ts = topics.filter { it.subject == subject }
        if (ts.isEmpty() || total <= 0) return emptyMap()
        val base = total / ts.size; val rem = total % ts.size
        val start = seed % ts.size
        return ts.mapIndexed { i, t ->
            val pos = (i - start + ts.size) % ts.size
            t.id to base + if (pos < rem) 1 else 0
        }.toMap()
    }

    // Bốc đề theo ma trận: đúng số câu từng chuyên đề, ưu tiên quota mức độ,
    // seed cố định nên cùng bộ đề luôn ra cùng câu hỏi.
    private fun pickMatrixQuestions(subject: String, total: Int, seed: Int): List<Question> {
        val rnd = kotlin.random.Random(seed)
        val alloc = topicAllocationKt(subject, total, seed)
        val quota = mutableMapOf(
            "nhan-biet" to kotlin.math.round(total * 0.30).toInt(),
            "thong-hieu" to kotlin.math.round(total * 0.30).toInt(),
            "van-dung" to kotlin.math.round(total * 0.25).toInt())
        quota["van-dung-cao"] = max(0, total - quota.values.sum())
        val used = HashSet<String>(); val out = mutableListOf<Question>()
        for (t in topics.filter { it.subject == subject }) {
            val cands = questions.filter { it.subject == subject && it.topic == t.id }
                .sortedBy { it.id }.shuffled(rnd).toMutableList()
            var need = alloc[t.id] ?: 0
            while (need > 0) {
                val best = cands.filter { it.id !in used }
                    .maxByOrNull { quota[it.level] ?: 0 } ?: break
                used.add(best.id); out.add(best); need--
                if ((quota[best.level] ?: 0) > 0) quota[best.level] = quota.getValue(best.level) - 1
            }
        }
        if (out.size < total) {
            val rest = questions.filter { it.subject == subject && it.id !in used }
                .sortedBy { it.id }.shuffled(rnd)
            for (q in rest) {
                if (out.size >= total) break
                used.add(q.id); out.add(q)
            }
        }
        return groupTogether(out)
    }

    private fun showExamBank() {
        clear { showHome() }
        header("🗂 Kho đề mẫu tỉnh/năm",
            "Đề mẫu tự biên soạn theo cấu trúc tham khảo, không phải đề chính thức của Sở GD&ĐT.\n" +
                "Mỗi bộ đề sinh theo ma trận chuyên đề/mức độ cố định + seed lưu sẵn nên làm lại vẫn đúng đề đó.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        for (st in examStructures.filter { it.name != "Chung" }) {
            for (year in examBankYears) {
                val c = card()
                c.addView(tv("Cấu trúc tham khảo ${st.name} — năm học $year", 17f, navy, true))
                c.addView(space(6))
                for (sub in listOf("toan", "van", "anh")) {
                    val n = st.counts[sub] ?: 20; val mins = st.minutes[sub] ?: 60
                    val id = "${st.name}-$year-$sub"
                    val seed = examSetSeed(id)
                    val matrix = topicAllocationKt(sub, n, seed).entries.joinToString(" · ") {
                        "${topicName(it.key)}: ${it.value}"
                    }
                    c.addView(tv("${subjectIcon(sub)} Đề mẫu ${subjectName(sub)} — $n câu • $mins phút • seed $seed",
                        15f, ink, true))
                    c.addView(tv("Ma trận chuyên đề: $matrix", 13f, muted))
                    c.addView(space(4))
                    val row = LinearLayout(this); row.orientation = LinearLayout.HORIZONTAL
                    val bDo = btn("Làm đề") {
                        startSession(Session("de-mau",
                            "Đề mẫu ${subjectName(sub)} — cấu trúc tham khảo ${st.name}, năm học $year",
                            sub, "", pickMatrixQuestions(sub, n, seed), false, mins * 60))
                    }
                    val bPrint = btn("🖨 In đề", false) {
                        val qs = pickMatrixQuestions(sub, n, seed)
                        val title = "Đề mẫu ${subjectName(sub)} — cấu trúc tham khảo ${st.name}, năm học $year"
                        printHtml(title, worksheetHtml(title,
                            "Thời gian $mins phút • seed $seed • Đề mẫu tự biên soạn theo cấu trúc tham khảo, không phải đề chính thức.",
                            qs))
                    }
                    bDo.layoutParams = LinearLayout.LayoutParams(0, -2, 1f).apply { rightMargin = dp(8) }
                    bPrint.layoutParams = LinearLayout.LayoutParams(0, -2, 1f)
                    row.addView(bDo); row.addView(bPrint); c.addView(row); c.addView(space(8))
                }
                root.addView(c)
            }
        }
    }

    // ================= v0.4: Lộ trình / báo cáo phụ huynh / bài giao =================
    // Tính từ tiến độ local trên điện thoại (attempts/topicStats/review/flash),
    // cùng logic bản Windows: điểm yếu môn/chuyên đề/mức độ, mục tiêu từng
    // môn, đếm ngược, kế hoạch tuần ưu tiên yếu + đến hạn + flashcard.

    private data class StatKt(var points: Double = 0.0, var max: Double = 0.0,
                              var correct: Int = 0, var total: Int = 0) {
        val percent: Double get() = if (max > 0) points / max * 100 else 0.0
    }

    private fun statsBy(keyOf: (JSONObject) -> String): Map<String, StatKt> {
        val m = LinkedHashMap<String, StatKt>()
        for (i in 0 until attempts.length()) {
            val ans = attempts.optJSONObject(i)?.optJSONArray("answers") ?: continue
            for (j in 0 until ans.length()) {
                val r = ans.optJSONObject(j) ?: continue
                val st = m.getOrPut(keyOf(r)) { StatKt() }
                st.points += r.optDouble("points"); st.max += r.optDouble("max_points", 1.0)
                st.total++; if (r.optBoolean("correct")) st.correct++
            }
        }
        return m
    }

    private fun targetOf(subject: String): Double = when (subject) {
        "toan" -> targetToan; "van" -> targetVan; else -> targetAnh
    }.let { if (it > 0) it else 8.0 }

    private fun daysLeftExam(): Int {
        if (examDate.isBlank()) return -1
        return try {
            (LocalDate.parse(examDate).toEpochDay() - todayEpochDay()).toInt()
        } catch (e: Exception) { -1 }
    }

    private fun weakestTopicsKt(): List<Triple<Topic, StatKt, Boolean>> {
        val byTopic = statsBy { it.optString("subject") + "/" + it.optString("topic") }
        return topics.map { t ->
            val st = byTopic[t.subject + "/" + t.id] ?: StatKt()
            Triple(t, st, st.total >= 3 && st.percent < 60)
        }.sortedWith(compareBy(
            { if (it.second.total == 0) 55.0 else it.second.percent },
            { it.first.name }))
    }

    private fun roadmapWeekLines(): List<Pair<String, List<String>>> {
        val ordered = weakestTopicsKt().map { it.first }
        val bySubj = statsBy { it.optString("subject") }
        val weakestSubj = listOf("toan", "van", "anh").maxByOrNull { s ->
            val cur = bySubj[s]?.let { if (it.total > 0) it.percent / 10 else 5.0 } ?: 5.0
            targetOf(s) - cur
        } ?: "toan"
        val flashDueCount = buildFlashcards().count { flashDue(it.id) }
        val daysLeft = daysLeftExam()
        val fmt = java.time.format.DateTimeFormatter.ofPattern("dd/MM")
        val weekdayNames = listOf("Thứ hai", "Thứ ba", "Thứ tư", "Thứ năm", "Thứ sáu", "Thứ bảy", "Chủ nhật")
        var topicIdx = 0
        return (0..6).map { d ->
            val date = LocalDate.now().plusDays(d.toLong())
            val remain = if (daysLeft >= 0) daysLeft - d else -999
            val items = mutableListOf<String>()
            when {
                remain == 0 -> items.add("Ngày thi: xem lại công thức + mẹo, chuẩn bị giấy tờ, ngủ sớm")
                remain == 1 -> {
                    items.add("Ôn nhẹ flashcard chưa thuộc (15 phút)")
                    items.add("Xem lại sổ câu sai (20 phút)")
                }
                else -> {
                    val dueCount = questions.count { q ->
                        val r = review.optJSONObject(q.id) ?: return@count false
                        val nd = r.optLong("nextReview", Long.MAX_VALUE)
                        if (d == 0) nd <= todayEpochDay() else nd == date.toEpochDay()
                    }
                    if (dueCount > 0) items.add("🔁 Ôn $dueCount câu sai đến hạn (ngắt quãng 1/3/7 ngày)")
                    if (flashDueCount > 0) items.add("🃏 Flashcard: ${min(20, flashDueCount)} thẻ đến hạn/chưa thuộc (10 phút)")
                    val nTopics = if (dailyGoalMin in 1..44) 1 else 2
                    repeat(nTopics) {
                        if (ordered.isNotEmpty()) {
                            val t = ordered[topicIdx % ordered.size]; topicIdx++
                            items.add("${subjectIcon(t.subject)} ${subjectName(t.subject)} — ${t.name}: đọc lý thuyết + luyện 10 câu")
                        }
                    }
                    if (date.dayOfWeek == java.time.DayOfWeek.SUNDAY ||
                        (daysLeft in 0..30 && date.dayOfWeek == java.time.DayOfWeek.WEDNESDAY)) {
                        items.add("📝 Thi thử ${subjectName(weakestSubj)} bấm giờ như thật + xem lại câu sai")
                    } else if (d % 2 == 0) {
                        items.add("⚡ Test nhanh 15 phút ${subjectName(weakestSubj)} (môn xa mục tiêu nhất)")
                    }
                }
            }
            "${weekdayNames[date.dayOfWeek.value - 1]} ${date.format(fmt)}" to items
        }
    }

    private fun showRoadmap() {
        clear { showHome() }
        val daysLeft = daysLeftExam()
        val phase = when {
            daysLeft < 0 -> "Chưa đặt ngày thi"
            daysLeft == 0 -> "Ngày thi"
            daysLeft <= 7 -> "Tuần cuối"
            daysLeft <= 30 -> "Nước rút"
            daysLeft <= 90 -> "Tăng tốc"
            else -> "Xây nền"
        }
        header("🗺 Lộ trình cá nhân hoá",
            (if (daysLeft >= 0) "Còn $daysLeft ngày đến ngày thi ($examDate) • giai đoạn $phase\n" else
                "Chưa đặt ngày thi — đặt trong Hồ sơ & mục tiêu để đếm ngược\n") +
                "Kế hoạch tự điều chỉnh từ lịch sử học trên điện thoại này")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        root.addView(btn("🎯 Hồ sơ & mục tiêu (ngày thi, điểm từng môn, giờ nhắc)") { showProfileSettings() })

        val bySubj = statsBy { it.optString("subject") }
        val c = card(); c.addView(tv("Mục tiêu điểm từng môn", 17f, navy, true)); c.addView(space(6))
        for (s in listOf("toan", "van", "anh")) {
            val st = bySubj[s]
            if (st == null || st.total == 0) {
                c.addView(barRow("${subjectIcon(s)} ${subjectName(s)} — mục tiêu ${fmtScore(targetOf(s))}, chưa có dữ liệu", 0, 0))
            } else {
                val cur = st.percent / 10
                val gap = targetOf(s) - cur
                c.addView(barRow("${subjectIcon(s)} ${subjectName(s)} — hiện ~${fmtScore(cur)}/10, mục tiêu ${fmtScore(targetOf(s))}" +
                    if (gap > 0) " (còn thiếu ${fmtScore(gap)})" else " (đã đạt mục tiêu)", st.correct, st.total))
            }
        }
        root.addView(c)

        val byLevel = statsBy { it.optString("level") }
        val c2 = card(); c2.addView(tv("Điểm yếu theo mức độ", 17f, navy, true)); c2.addView(space(6))
        for (lv in levelOrder) {
            val st = byLevel[lv]
            c2.addView(barRow(levelName(lv), st?.correct ?: 0, st?.total ?: 0))
        }
        root.addView(c2)

        val weak = weakestTopicsKt().filter { it.third }
        val c3 = card()
        c3.addView(tv("🎯 Chuyên đề yếu nhất — ôn trước", 17f, red, true)); c3.addView(space(6))
        if (weak.isEmpty()) c3.addView(tv("Chưa có chuyên đề nào dưới 60% (cần làm ít nhất 3 câu/chuyên đề để đánh giá)."))
        for ((t, st, _) in weak.take(8)) {
            c3.addView(tv("• ${subjectName(t.subject)} — ${t.name}: ${st.correct}/${st.total} đúng (${st.percent.toInt()}%)"))
            c3.addView(space(4))
            c3.addView(btn("✏️ Luyện ${t.name}", false) { showPracticePick(t) })
        }
        val due = dueReviewQuestions()
        val flashDueCount = buildFlashcards().count { flashDue(it.id) }
        c3.addView(tv("🔁 Câu sai đến hạn hôm nay: ${due.size} • 🃏 Flashcard đến hạn/chưa thuộc: $flashDueCount"))
        root.addView(c3)
        if (due.isNotEmpty()) root.addView(btn("🔁 Ôn câu đến hạn hôm nay (${due.size})") { showReviewDue() })
        root.addView(btn("🃏 Học flashcard đến hạn", false) { showFlashHome() })

        val c4 = card(); c4.addView(tv("📅 Kế hoạch 7 ngày tới (tự điều chỉnh)", 17f, navy, true)); c4.addView(space(6))
        for ((day, items) in roadmapWeekLines()) {
            c4.addView(tv(day, 15f, navy2, true))
            for (it in items) c4.addView(tv("• $it"))
            c4.addView(space(6))
        }
        c4.addView(tv("Mục tiêu mỗi ngày: khoảng ${if (dailyGoalMin > 0) dailyGoalMin else 60} phút" +
            if (reminderAt.isNotBlank()) " • nhắc học lúc $reminderAt" else "", 13f, muted))
        root.addView(c4)
        root.addView(btn("📨 Chia sẻ báo cáo tuần cho phụ huynh") { shareText("Báo cáo ôn thi lớp 10", parentReportText()) })
    }

    private fun showProfileSettings() {
        clear { showRoadmap() }
        header("🎯 Hồ sơ & mục tiêu", "Ngày thi, mục tiêu điểm từng môn và giờ nhắc học (thông báo trên điện thoại)")
        root.addView(btn("⬅ Về lộ trình", false) { showRoadmap() })
        val c = card()
        fun field(label: String, value: String, hint: String, numeric: Boolean = false): EditText {
            c.addView(tv(label, 14f, muted, true))
            val et = EditText(this); et.setText(value); et.hint = hint; et.textSize = 16f
            if (numeric) et.inputType = InputType.TYPE_CLASS_NUMBER or InputType.TYPE_NUMBER_FLAG_DECIMAL
            c.addView(et); c.addView(space(8))
            return et
        }
        val etName = field("Tên học sinh", studentName, "Ví dụ: Nguyễn Văn A")
        val etExam = field("Ngày thi (năm-tháng-ngày)", examDate, "Ví dụ: 2027-06-01")
        val etToan = field("Mục tiêu Toán (/10)", if (targetToan > 0) fmtScore(targetToan) else "8", "8", true)
        val etVan = field("Mục tiêu Ngữ văn (/10)", if (targetVan > 0) fmtScore(targetVan) else "8", "8", true)
        val etAnh = field("Mục tiêu Tiếng Anh (/10)", if (targetAnh > 0) fmtScore(targetAnh) else "8", "8", true)
        val etGoal = field("Mục tiêu phút học mỗi ngày", (if (dailyGoalMin > 0) dailyGoalMin else 60).toString(), "60", true)
        val etRemind = field("Giờ nhắc học (giờ:phút, để trống = tắt)", reminderAt, "19:30")
        root.addView(c)
        root.addView(btn("💾 Lưu mục tiêu") {
            val exam = etExam.text.toString().trim()
            if (exam.isNotEmpty()) {
                try { LocalDate.parse(exam) } catch (e: Exception) {
                    Toast.makeText(this, "Ngày thi cần dạng 2027-06-01", Toast.LENGTH_LONG).show(); return@btn
                }
            }
            val remind = etRemind.text.toString().trim()
            if (remind.isNotEmpty() && !Regex("^([01]?\\d|2[0-3]):[0-5]\\d$").matches(remind)) {
                Toast.makeText(this, "Giờ nhắc cần dạng 19:30", Toast.LENGTH_LONG).show(); return@btn
            }
            studentName = etName.text.toString().trim()
            examDate = exam
            targetToan = etToan.text.toString().toDoubleOrNull() ?: 8.0
            targetVan = etVan.text.toString().toDoubleOrNull() ?: 8.0
            targetAnh = etAnh.text.toString().toDoubleOrNull() ?: 8.0
            dailyGoalMin = etGoal.text.toString().toDoubleOrNull()?.toInt() ?: 60
            reminderAt = remind
            saveProgress(); scheduleReminder()
            Toast.makeText(this, "Đã lưu mục tiêu. Lộ trình đã tính lại.", Toast.LENGTH_SHORT).show()
            showRoadmap()
        })
        val c2 = card()
        c2.addView(tv("🔔 Nhắc học bằng thông báo", 16f, navy, true)); c2.addView(space(4))
        c2.addView(tv("Khi đặt giờ nhắc, điện thoại sẽ hiện thông báo học bài mỗi ngày vào giờ đó " +
            "(cần cho phép thông báo; một số máy tiết kiệm pin có thể báo chậm vài phút)."))
        root.addView(c2)
    }

    // Lên lịch thông báo nhắc học hằng ngày (inexact, không cần quyền báo thức chính xác).
    private fun scheduleReminder() {
        try {
            val am = getSystemService(Context.ALARM_SERVICE) as android.app.AlarmManager
            val intent = Intent(this, ReminderReceiver::class.java)
            val pi = android.app.PendingIntent.getBroadcast(
                this, 1001, intent,
                android.app.PendingIntent.FLAG_UPDATE_CURRENT or android.app.PendingIntent.FLAG_IMMUTABLE)
            if (reminderAt.isBlank()) { am.cancel(pi); return }
            val parts = reminderAt.split(":")
            val cal = java.util.Calendar.getInstance().apply {
                set(java.util.Calendar.HOUR_OF_DAY, parts[0].toInt())
                set(java.util.Calendar.MINUTE, parts[1].toInt())
                set(java.util.Calendar.SECOND, 0)
                if (timeInMillis <= System.currentTimeMillis()) add(java.util.Calendar.DAY_OF_YEAR, 1)
            }
            am.setAndAllowWhileIdle(android.app.AlarmManager.RTC_WAKEUP, cal.timeInMillis, pi)
            if (android.os.Build.VERSION.SDK_INT >= 33 &&
                checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS) !=
                android.content.pm.PackageManager.PERMISSION_GRANTED) {
                requestPermissions(arrayOf(android.Manifest.permission.POST_NOTIFICATIONS), 2001)
            }
        } catch (e: Exception) { /* máy không cho đặt lịch: nhắc trong app vẫn còn */ }
    }

    // Báo cáo tuần cho phụ huynh — chia sẻ qua intent (Zalo/email/Telegram…).
    private fun parentReportText(): String {
        val since = System.currentTimeMillis() - 7L * 24 * 3600 * 1000
        var n = 0; var sum = 0.0; var best = 0.0; var studySec = 0
        for (i in 0 until attempts.length()) {
            val a = attempts.optJSONObject(i) ?: continue
            val fin = try {
                SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.US).parse(a.optString("finished_at"))?.time ?: 0L
            } catch (e: Exception) { 0L }
            if (fin < since) continue
            n++; sum += a.optDouble("score10"); studySec += a.optInt("duration_sec")
            if (a.optDouble("score10") > best) best = a.optDouble("score10")
        }
        val bySubj = statsBy { it.optString("subject") }
        val weak = weakestTopicsKt().filter { it.third }.take(5)
        val flashAll = buildFlashcards()
        val flashKnown = flashAll.count { flashProgress.optJSONObject(it.id)?.optBoolean("known") == true }
        val flashDueCount = flashAll.count { flashDue(it.id) }
        return buildString {
            append("📚 Báo cáo ôn thi lớp 10 — ${studentName.ifBlank { "Học sinh" }}\n")
            append("Tuần qua: $n bài, điểm TB ${if (n > 0) fmtScore(sum / n) else "0"}/10, " +
                "cao nhất ${fmtScore(best)}, học khoảng ${studySec / 60} phút.\n")
            if (n == 0) append("Tuần qua chưa có bài làm nào — phụ huynh nhắc con học đều nhé.\n")
            for (s in listOf("toan", "van", "anh")) {
                val st = bySubj[s]
                if (st == null || st.total == 0) append("• ${subjectName(s)}: chưa có dữ liệu, mục tiêu ${fmtScore(targetOf(s))}.\n")
                else append("• ${subjectName(s)}: ước lượng ${fmtScore(st.percent / 10)}/10, mục tiêu ${fmtScore(targetOf(s))}, đúng ${st.correct}/${st.total} câu.\n")
            }
            if (weak.isNotEmpty()) {
                append("Chuyên đề yếu cần ôn trước:\n")
                for ((t, st, _) in weak) append("  - ${subjectName(t.subject)} — ${t.name}: ${st.percent.toInt()}% (${st.correct}/${st.total} câu đúng)\n")
            }
            append("Sổ câu sai: ${wrong.length()} câu, ${dueReviewQuestions().size} câu đến hạn ôn hôm nay. " +
                "Flashcard: thuộc $flashKnown/${flashAll.size} thẻ, $flashDueCount thẻ đến hạn.\n")
            val dl = daysLeftExam()
            if (dl >= 0) append("Còn $dl ngày đến ngày thi ($examDate).\n")
            append("Kế hoạch hôm nay: ${roadmapWeekLines().firstOrNull()?.second?.joinToString("; ") ?: ""}\n")
            append("— QuangDev Ôn Thi 10")
        }
    }

    // ---- Bài giáo viên giao: nhập mã bài điện thoại QDOT1.… ----
    private fun showAssignmentCode() {
        clear { showHome() }
        header("📋 Bài giáo viên giao", "Dán mã bài giáo viên cấp (chuỗi QDOT1.… chứa đúng danh sách câu) để làm offline")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        val c = card()
        c.addView(tv("Mã bài điện thoại", 15f, navy, true)); c.addView(space(4))
        c.addView(tv("Giáo viên tạo bài trên máy tính sẽ có mã ngắn BAI-XXXXXX (làm trên máy/LAN) " +
            "và mã điện thoại QDOT1.… — dán mã điện thoại vào đây. Làm xong bấm Chia sẻ kết quả gửi lại giáo viên.",
            13f, muted))
        c.addView(space(8))
        val et = EditText(this); et.hint = "Dán mã QDOT1.… tại đây"; et.textSize = 13f
        et.minLines = 3; et.maxLines = 6
        et.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
        c.addView(et); c.addView(space(8))
        root.addView(c)
        root.addView(btn("▶️ Bắt đầu làm bài giao") {
            startAssignmentFromCode(et.text.toString())
        })
        // Lịch sử bài giao đã làm trên máy này
        val done = mutableListOf<JSONObject>()
        for (i in 0 until attempts.length()) {
            val a = attempts.optJSONObject(i) ?: continue
            if (a.optString("kind") == "giao-bai") done.add(a)
        }
        if (done.isNotEmpty()) {
            val c2 = card(); c2.addView(tv("Bài giao đã làm (${done.size})", 16f, navy, true)); c2.addView(space(6))
            for (a in done.reversed().take(10)) {
                c2.addView(tv("• ${a.optString("assignment_title").ifBlank { a.optString("assignment_code") }}: " +
                    "${fmtScore(a.optDouble("score10"))}/10 (${a.optInt("correct")}/${a.optInt("total")} đúng) — " +
                    a.optString("finished_at").replace("T", " ").take(16)))
                c2.addView(space(4))
            }
            root.addView(c2)
        }
    }

    private fun startAssignmentFromCode(raw: String) {
        val code = raw.trim()
        if (!code.startsWith("QDOT1.")) {
            Toast.makeText(this,
                "Mã này không phải mã bài điện thoại (cần chuỗi bắt đầu QDOT1.). " +
                    "Mã ngắn BAI-XXXXXX làm trên máy tính/LAN của giáo viên.",
                Toast.LENGTH_LONG).show()
            return
        }
        try {
            val json = String(android.util.Base64.decode(
                code.removePrefix("QDOT1."),
                android.util.Base64.URL_SAFE or android.util.Base64.NO_PADDING), Charsets.UTF_8)
            val o = JSONObject(json)
            val ids = o.optJSONArray("question_ids") ?: JSONArray()
            val qs = (0 until ids.length()).mapNotNull { id ->
                questions.firstOrNull { it.id == ids.optString(id) }
            }
            if (qs.isEmpty()) {
                Toast.makeText(this, "Bài giao không có câu nào khớp ngân hàng trên máy này.", Toast.LENGTH_LONG).show()
                return
            }
            val title = o.optString("title").ifBlank { "Bài giáo viên giao" }
            val s = Session("giao-bai", title, o.optString("subject"), o.optString("topic"),
                groupTogether(qs), false, o.optInt("minutes") * 60)
            s.assignmentCode = o.optString("code")
            s.assignmentTitle = title
            s.className = o.optString("class_name")
            startSession(s)
        } catch (e: Exception) {
            Toast.makeText(this, "Mã bài bị cắt/hỏng — dán lại toàn bộ chuỗi QDOT1.…", Toast.LENGTH_LONG).show()
        }
    }

    private fun assignmentResultText(s: Session, score10: Double, correct: Int, duration: Int): String {
        val wrongTopics = s.qs.filter { (s.points[it.id] ?: 0.0) < 0.99 }
            .groupBy { topicName(it.topic) }.entries
            .joinToString(", ") { "${it.key} (${it.value.size} câu)" }
        return buildString {
            append("📋 Kết quả bài giao — QuangDev Ôn Thi 10\n")
            append("Học sinh: ${studentName.ifBlank { "(chưa đặt tên)" }}\n")
            if (s.className.isNotBlank()) append("Lớp: ${s.className}\n")
            append("Bài: ${s.assignmentTitle.ifBlank { s.title }} (mã ${s.assignmentCode})\n")
            append("Điểm: ${fmtScore(score10)}/10 — đúng $correct/${s.qs.size} câu, thời gian ${fmtTime(duration)}\n")
            if (wrongTopics.isNotBlank()) append("Chuyên đề còn sai: $wrongTopics\n")
            append("Nộp lúc: ${isoTime(System.currentTimeMillis()).replace("T", " ").take(16)}")
        }
    }


    // ================= v0.6: Chấm bài văn + Luyện nói tiếng Anh =================
    // Chấm văn: Gemini nếu học sinh/phụ huynh tự nhập API key trong app
    // (lưu mã hoá AES-GCM bằng khóa AndroidKeyStore, không hiện lại, cần
    // mạng) hoặc chấm offline theo rubric tự chấm + kiểm tra cơ bản;
    // hoặc xuất/chia sẻ bài. Luyện nói: TTS + SpeechRecognizer của
    // Android (quyền micro chỉ xin khi bấm ghi; app không lưu bản ghi,
    // giọng nói đi tới dịch vụ nhận dạng của máy, thường cần mạng).

    private data class EssayPromptKt(val id: String, val kind: String, val title: String,
        val text: String, val words: String)
    private data class SpeakingItemKt(val id: String, val topic: String, val title: String,
        val text: String, val vi: String)

    private val essayPromptsKt = listOf(
        EssayPromptKt("de-xh-01","nghi-luan-xa-hoi","Ý nghĩa của lòng biết ơn","Viết bài văn nghị luận trình bày suy nghĩ của em về ý nghĩa của lòng biết ơn trong cuộc sống.","400–600 chữ"),
        EssayPromptKt("de-xh-02","nghi-luan-xa-hoi","Tác hại của việc nghiện điện thoại","Viết bài văn nghị luận về tác hại của việc học sinh sử dụng điện thoại quá mức và cách khắc phục.","400–600 chữ"),
        EssayPromptKt("de-xh-03","nghi-luan-xa-hoi","Tinh thần vượt khó","Viết bài văn nghị luận về vai trò của tinh thần vượt khó đối với học sinh trong học tập và cuộc sống.","400–600 chữ"),
        EssayPromptKt("de-xh-04","nghi-luan-xa-hoi","Bảo vệ môi trường sống quanh em","Viết bài văn nghị luận trình bày suy nghĩ về trách nhiệm của học sinh trong việc bảo vệ môi trường.","400–600 chữ"),
        EssayPromptKt("de-vh-01","nghi-luan-van-hoc","Tình đồng chí trong bài thơ Đồng chí","Phân tích tình đồng chí của người lính trong bài thơ \"Đồng chí\" của Chính Hữu.","400–600 chữ"),
        EssayPromptKt("de-vh-02","nghi-luan-van-hoc","Vẻ đẹp người lao động trong Đoàn thuyền đánh cá","Cảm nhận của em về vẻ đẹp của người lao động và thiên nhiên trong bài thơ \"Đoàn thuyền đánh cá\" của Huy Cận.","400–600 chữ"),
        EssayPromptKt("de-vh-03","nghi-luan-van-hoc","Nhân vật ông Hai (Làng)","Phân tích diễn biến tâm trạng của nhân vật ông Hai trong truyện ngắn \"Làng\" của Kim Lân.","400–600 chữ"),
        EssayPromptKt("de-dv-01","doan-van","Đoạn văn: vai trò của sách","Viết đoạn văn (khoảng 200 chữ) trình bày suy nghĩ về vai trò của sách đối với học sinh.","khoảng 200 chữ"),
        EssayPromptKt("de-dv-02","doan-van","Đoạn văn: tình bạn đẹp","Viết đoạn văn (khoảng 200 chữ) nêu suy nghĩ của em về một tình bạn đẹp.","khoảng 200 chữ"),
        EssayPromptKt("de-dv-03","doan-van","Đoạn văn: học từ thất bại","Viết đoạn văn (khoảng 200 chữ) về bài học em rút ra từ một lần thất bại.","khoảng 200 chữ")
    )
    private val speakingItemsKt = listOf(
        SpeakingItemKt("spk-01","Trường học","My school","My school is not far from my house, so I usually walk there with my friends.","Trường em không xa nhà nên em thường đi bộ tới trường cùng bạn."),
        SpeakingItemKt("spk-02","Trường học","Favourite subject","English is my favourite subject because it helps me talk to people from other countries.","Tiếng Anh là môn em thích nhất vì giúp em nói chuyện với người nước ngoài."),
        SpeakingItemKt("spk-03","Trường học","After school","After school, I often play football with my classmates in the school yard.","Sau giờ học, em thường đá bóng với bạn cùng lớp ở sân trường."),
        SpeakingItemKt("spk-04","Trường học","Exam preparation","I am preparing for the entrance exam, so I study a little every day.","Em đang ôn thi vào lớp mười nên ngày nào em cũng học một ít."),
        SpeakingItemKt("spk-05","Gia đình","My family","There are four people in my family: my parents, my younger sister and me.","Gia đình em có bốn người: bố mẹ, em gái và em."),
        SpeakingItemKt("spk-06","Gia đình","Weekend at home","At the weekend, my family often cooks together and watches a film in the evening.","Cuối tuần, gia đình em thường nấu ăn cùng nhau và xem phim vào buổi tối."),
        SpeakingItemKt("spk-07","Gia đình","Helping parents","I help my mother wash the dishes and clean the house every day.","Em giúp mẹ rửa bát và dọn nhà mỗi ngày."),
        SpeakingItemKt("spk-08","Sở thích","Reading books","I love reading books because every story teaches me something new about life.","Em thích đọc sách vì mỗi câu chuyện dạy em điều mới về cuộc sống."),
        SpeakingItemKt("spk-09","Sở thích","Music","Listening to music helps me relax after a long day at school.","Nghe nhạc giúp em thư giãn sau một ngày dài ở trường."),
        SpeakingItemKt("spk-10","Sở thích","Playing sports","Playing sports keeps me healthy and makes me feel happy and strong.","Chơi thể thao giúp em khỏe mạnh, vui vẻ và mạnh mẽ."),
        SpeakingItemKt("spk-11","Môi trường","Protecting the environment","We should protect the environment by planting more trees and saving water.","Chúng ta nên bảo vệ môi trường bằng cách trồng thêm cây và tiết kiệm nước."),
        SpeakingItemKt("spk-12","Môi trường","Plastic bags","Using fewer plastic bags is a simple way to keep our town clean.","Dùng ít túi ni lông hơn là cách đơn giản để giữ thị trấn sạch đẹp."),
        SpeakingItemKt("spk-13","Môi trường","Clean air","Trees give us clean air and shade on hot summer days.","Cây xanh cho chúng ta không khí sạch và bóng mát vào những ngày hè nóng."),
        SpeakingItemKt("spk-14","Công nghệ","The Internet","The Internet helps students find information and learn new skills quickly.","Internet giúp học sinh tìm thông tin và học kỹ năng mới nhanh chóng."),
        SpeakingItemKt("spk-15","Công nghệ","Smartphones","Smartphones are useful, but we should not spend too much time on them.","Điện thoại thông minh rất hữu ích, nhưng chúng ta không nên dùng quá nhiều."),
        SpeakingItemKt("spk-16","Công nghệ","Online learning","Online lessons allow me to review difficult topics at home.","Bài học trực tuyến giúp em ôn lại những chủ đề khó ở nhà."),
        SpeakingItemKt("spk-17","Quê hương","My hometown","My hometown is a small town with green fields and friendly people.","Quê em là một thị trấn nhỏ với cánh đồng xanh và những người thân thiện."),
        SpeakingItemKt("spk-18","Quê hương","Tet holiday","During Tet, families gather together, cook special food and visit relatives.","Dịp Tết, các gia đình sum họp, nấu món ăn đặc biệt và thăm họ hàng."),
        SpeakingItemKt("spk-19","Quê hương","Traffic in the city","Traffic in big cities is busy, so people should drive carefully.","Giao thông ở thành phố lớn rất đông, nên mọi người cần lái xe cẩn thận."),
        SpeakingItemKt("spk-20","Ước mơ","My dream job","In the future, I want to become a teacher and help children love learning.","Tương lai em muốn trở thành giáo viên và giúp trẻ em yêu việc học."),
        SpeakingItemKt("spk-21","Ước mơ","Learning English","If I speak English well, I will have more chances to study abroad.","Nếu em nói tiếng Anh tốt, em sẽ có nhiều cơ hội du học hơn."),
        SpeakingItemKt("spk-22","Sức khỏe","Healthy habits","Eating vegetables, drinking enough water and sleeping early keep us healthy.","Ăn rau, uống đủ nước và ngủ sớm giúp chúng ta khỏe mạnh."),
        SpeakingItemKt("spk-23","Sức khỏe","Morning exercise","I get up early and do exercise in the park every morning.","Em dậy sớm và tập thể dục ở công viên mỗi buổi sáng."),
        SpeakingItemKt("spk-24","Du lịch","A trip to the beach","Last summer, my family travelled to the beach and swam in the clear blue sea.","Mùa hè trước, gia đình em đi biển và bơi trong làn nước xanh trong.")
    )
    // id, tên, điểm tối đa, 3 mục rubric tự chấm (khớp bản Windows)
    private val essayCriteriaKt = listOf(
        arrayOf("noi-dung", "Nội dung & luận điểm", "3",
            "Bài trả lời đúng trọng tâm đề, không lạc đề",
            "Có luận điểm/ý chính rõ ràng, các ý phụ bám luận điểm",
            "Có phân tích/bình luận, không chỉ kể lại hay liệt kê"),
        arrayOf("cau-truc", "Cấu trúc bài", "2",
            "Mở bài giới thiệu được vấn đề/tác phẩm",
            "Thân bài chia đoạn theo ý, đoạn nào cũng có câu chủ đề",
            "Kết bài khẳng định lại ý chính, không cụt"),
        arrayOf("dan-chung", "Dẫn chứng", "2",
            "Có dẫn chứng/ví dụ cụ thể, không nói chung chung",
            "Dẫn chứng đúng, tiêu biểu, gắn với luận điểm",
            "Sau dẫn chứng có câu phân tích ý nghĩa"),
        arrayOf("dien-dat", "Diễn đạt & liên kết", "2",
            "Câu văn rõ nghĩa, không cụt/lủng củng",
            "Có từ nối liên kết giữa các câu/đoạn (trước hết, bên cạnh đó, vì vậy…)",
            "Không lặp đi lặp lại một từ/một kiểu câu"),
        arrayOf("chinh-ta", "Chính tả & trình bày", "1",
            "Hầu như không sai chính tả",
            "Viết hoa đầu câu/tên riêng và dấu câu đúng",
            "Chia đoạn rõ, không viết một khối dài không ngắt")
    )

    // ---- API key Gemini lưu mã hoá bằng AndroidKeyStore (AES-GCM) ----
    private fun geminiKeyAlias() = "quangdev-onthi10-gemini"
    private fun geminiSecretKey(): javax.crypto.SecretKey {
        val ks = java.security.KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getEntry(geminiKeyAlias(), null) as? java.security.KeyStore.SecretKeyEntry)?.let { return it.secretKey }
        val gen = javax.crypto.KeyGenerator.getInstance(
            android.security.keystore.KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        gen.init(android.security.keystore.KeyGenParameterSpec.Builder(geminiKeyAlias(),
            android.security.keystore.KeyProperties.PURPOSE_ENCRYPT or
                android.security.keystore.KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes(android.security.keystore.KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(android.security.keystore.KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256).build())
        return gen.generateKey()
    }
    private fun saveGeminiKeyKt(key: String) {
        val prefs = getSharedPreferences("onthi10-secrets", MODE_PRIVATE)
        if (key.isBlank()) { prefs.edit().remove("gemini_key_enc").apply(); return }
        val cipher = javax.crypto.Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(javax.crypto.Cipher.ENCRYPT_MODE, geminiSecretKey())
        val enc = android.util.Base64.encodeToString(cipher.iv, android.util.Base64.NO_WRAP) + ":" +
            android.util.Base64.encodeToString(
                cipher.doFinal(key.toByteArray(Charsets.UTF_8)), android.util.Base64.NO_WRAP)
        prefs.edit().putString("gemini_key_enc", enc).apply()
    }
    private fun loadGeminiKeyKt(): String {
        val enc = getSharedPreferences("onthi10-secrets", MODE_PRIVATE)
            .getString("gemini_key_enc", null) ?: return ""
        return try {
            val parts = enc.split(":")
            val cipher = javax.crypto.Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(javax.crypto.Cipher.DECRYPT_MODE, geminiSecretKey(),
                javax.crypto.spec.GCMParameterSpec(128,
                    android.util.Base64.decode(parts[0], android.util.Base64.NO_WRAP)))
            String(cipher.doFinal(android.util.Base64.decode(parts[1], android.util.Base64.NO_WRAP)),
                Charsets.UTF_8)
        } catch (e: Exception) { "" }
    }

    // v0.7: chế độ AI — "proxy" máy chủ QuangDev (mã lớp) hoặc "own" key riêng.
    private fun aiModeKt() =
        getSharedPreferences("onthi10", MODE_PRIVATE).getString("ai_mode", "own") ?: "own"
    private fun proxyUrlKt() =
        getSharedPreferences("onthi10", MODE_PRIVATE).getString("proxy_url", "") ?: ""
    private fun saveSecretKt(pref: String, value: String) {
        val prefs = getSharedPreferences("onthi10-secrets", MODE_PRIVATE)
        if (value.isBlank()) { prefs.edit().remove(pref).apply(); return }
        val cipher = javax.crypto.Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(javax.crypto.Cipher.ENCRYPT_MODE, geminiSecretKey())
        val enc = android.util.Base64.encodeToString(cipher.iv, android.util.Base64.NO_WRAP) + ":" +
            android.util.Base64.encodeToString(
                cipher.doFinal(value.toByteArray(Charsets.UTF_8)), android.util.Base64.NO_WRAP)
        prefs.edit().putString(pref, enc).apply()
    }
    private fun loadSecretKt(pref: String): String {
        val enc = getSharedPreferences("onthi10-secrets", MODE_PRIVATE)
            .getString(pref, null) ?: return ""
        return try {
            val parts = enc.split(":")
            val cipher = javax.crypto.Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(javax.crypto.Cipher.DECRYPT_MODE, geminiSecretKey(),
                javax.crypto.spec.GCMParameterSpec(128,
                    android.util.Base64.decode(parts[0], android.util.Base64.NO_WRAP)))
            String(cipher.doFinal(android.util.Base64.decode(parts[1], android.util.Base64.NO_WRAP)),
                Charsets.UTF_8)
        } catch (e: Exception) { "" }
    }
    private fun proxyCodeKt() = loadSecretKt("proxy_code_enc")
    private fun deviceIdKt(): String {
        val prefs = getSharedPreferences("onthi10", MODE_PRIVATE)
        var id = prefs.getString("device_id", null)
        if (id.isNullOrBlank()) {
            id = "android-" + java.util.UUID.randomUUID().toString().take(12)
            prefs.edit().putString("device_id", id).apply()
        }
        return id
    }
    private fun aiReadyKt() = if (aiModeKt() == "proxy")
        proxyUrlKt().isNotBlank() && proxyCodeKt().isNotBlank()
        else loadGeminiKeyKt().isNotBlank()

    private fun countMarkersKt(lower: String, markers: List<String>) =
        markers.sumOf { lower.split(it).size - 1 }

    // Chấm offline rút gọn cùng nguyên tắc bản Windows: dấu hiệu đo được
    // trộn 40% rubric tự chấm. Trả text kết quả + tổng điểm.
    private fun gradeEssayOfflineKt(kind: String, essay: String,
            rubric: Map<String, List<Boolean>>): Pair<Double, String> {
        val paras = essay.split("\n").map { it.trim() }.filter { it.isNotEmpty() }
        val words = essay.trim().split(Regex("\\s+")).filter { it.isNotEmpty() }
        val lower = essay.lowercase(Locale.ROOT)
        val targetMin = if (kind == "doan-van") 150 else 350
        val lengthRatio = min(1.0, words.size.toDouble() / targetMin)
        val nConn = countMarkersKt(lower, listOf("trước hết", "đầu tiên", "thứ nhất", "thứ hai",
            "bên cạnh đó", "ngoài ra", "hơn nữa", "tuy nhiên", "mặt khác", "vì vậy", "do đó",
            "đặc biệt", "tóm lại", "như vậy", "có thể nói", "thật vậy"))
        val nEvidence = countMarkersKt(lower, listOf("ví dụ", "chẳng hạn", "dẫn chứng", "tiêu biểu",
            "cụ thể là", "số liệu", "thống kê", "trong tác phẩm", "chi tiết", "hình ảnh",
            "câu thơ", "nhân vật", "minh chứng"))
        val nAnalysis = countMarkersKt(lower, listOf("điều đó cho thấy", "qua đó", "ý nghĩa",
            "thể hiện", "khẳng định", "bài học", "nhận thức", "giúp em hiểu", "là minh chứng"))
        val sentences = max(1, essay.split(Regex("[.!?…]+")).count { it.trim().split(Regex("\\s+")).size >= 2 })
        val avgSent = words.size.toDouble() / sentences
        val hasIntro = paras.isNotEmpty() && paras[0].split(Regex("\\s+")).size >= 25
        val hasConclusion = paras.isNotEmpty() && countMarkersKt(paras.last().lowercase(Locale.ROOT),
            listOf("tóm lại", "như vậy", "kết lại", "có thể khẳng định", "bản thân em", "em sẽ",
                "chúng ta cần", "mỗi học sinh cần")) > 0
        val repeats = words.map { it.lowercase(Locale.ROOT).trim('.', ',', ';', ':', '!', '?') }
            .zipWithNext().count { it.first == it.second && it.first.isNotEmpty() }
        val issues = repeats + if (essay.trim().lastOrNull() in listOf('.', '!', '?', '…')) 0 else 1
        val wantParas = if (kind == "doan-van") 1.0 else 4.0
        var paraRatio = min(1.0, paras.size / wantParas)
        if (kind == "doan-van" && paras.size > 2) paraRatio = 0.6
        val ratio = mutableMapOf(
            "noi-dung" to 0.45 * lengthRatio + 0.3 * min(1.0, nAnalysis / 3.0) + 0.25 * min(1.0, avgSent / 14),
            "cau-truc" to 0.5 * paraRatio + (if (hasIntro) 0.25 else 0.0) + (if (hasConclusion) 0.25 else 0.0),
            "dan-chung" to 0.65 * min(1.0, nEvidence / 4.0) + 0.35 * min(1.0, nAnalysis / 3.0),
            "dien-dat" to 0.6 * min(1.0, nConn / 5.0) + 0.4 * (if (avgSent in 7.0..32.0) 1.0 else 0.55),
            "chinh-ta" to 1.0 - min(0.8, issues * 0.18))
        val sb = StringBuilder()
        var total = 0.0
        for (c in essayCriteriaKt) {
            val maxPts = c[2].toDouble()
            var r = ratio[c[0]] ?: 0.0
            val ticks = rubric[c[0]]
            if (!ticks.isNullOrEmpty()) r = 0.6 * r + 0.4 * (ticks.count { it } / 3.0)
            val score = round(r * maxPts * 100) / 100
            total += score
            sb.append("• ${c[1]}: $score/$maxPts")
            if (!ticks.isNullOrEmpty()) sb.append(" (tự chấm đạt ${ticks.count { it }}/3 mục)")
            sb.append("\n")
        }
        total = round(total * 100) / 100
        sb.append("\nBài dài ${words.size} chữ, ${paras.size} đoạn, $sentences câu; " +
            "từ nối $nConn chỗ, dấu hiệu dẫn chứng $nEvidence, phân tích $nAnalysis.\n")
        if (words.size < targetMin) sb.append("⚠️ Bài hơi ngắn — nên viết khoảng $targetMin chữ trở lên cho dạng này.\n")
        if (kind != "doan-van" && paras.size < 3) sb.append("⚠️ Nên có ít nhất 3 đoạn (mở – thân – kết).\n")
        if (kind == "doan-van" && paras.size > 1) sb.append("⚠️ Đoạn văn khoảng 200 chữ thường viết thành MỘT đoạn.\n")
        if (nEvidence == 0) sb.append("⚠️ Chưa thấy dẫn chứng/ví dụ cụ thể — bổ sung ví dụ hoặc chi tiết tác phẩm.\n")
        if (nConn < 2) sb.append("⚠️ Ít từ nối — thêm: trước hết, bên cạnh đó, tuy nhiên, vì vậy, tóm lại…\n")
        if (repeats > 0) sb.append("⚠️ Có $repeats chỗ lặp từ liên tiếp — kiểm tra lại.\n")
        sb.append("\nĐiểm offline tham khảo để tự sửa bài. Có API key Gemini + mạng sẽ được " +
            "chấm sâu từng tiêu chí, gợi ý sửa từng đoạn và bài mẫu cải thiện.")
        return total to sb.toString()
    }

    // v0.6.1: model mặc định gemini-3.8-flash; app không nhúng sẵn API
    // key — người dùng tự nhập key trong app, lưu mã hoá như trước.
    private val geminiModelsKt = listOf("gemini-3.8-flash", "gemini-3-flash-preview",
        "gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-2.0-flash")
    private fun geminiModelKt(): String {
        val saved = getSharedPreferences("onthi10", MODE_PRIVATE).getString("gemini_model", null)
        return if (saved.isNullOrBlank() || saved == "gemini-2.0-flash") "gemini-3.8-flash" else saved
    }

    private fun essayGeminiPromptKt(kind: String, prompt: String, essay: String): String {
        val kindName = when (kind) {
            "nghi-luan-van-hoc" -> "Nghị luận văn học"
            "doan-van" -> "Đoạn văn (khoảng 200 chữ)"
            else -> "Nghị luận xã hội"
        }
        val crit = essayCriteriaKt.joinToString("\n") { "- ${it[0]} (${it[1]}): tối đa ${it[2]} điểm" }
        return "Bạn là giáo viên Ngữ văn lớp 9 tại Việt Nam, chấm bài ôn thi vào lớp 10.\n" +
            "Dạng bài: $kindName.\nĐề bài: $prompt\n\nTiêu chí chấm (thang 10):\n$crit\n\n" +
            "Bài làm của học sinh (giữa hai dòng ---):\n---\n$essay\n---\n\n" +
            "Hãy chấm nghiêm túc nhưng khích lệ, chỉ dựa trên bài làm. Chỉ trả về JSON thuần " +
            "(không markdown), đúng cấu trúc: {\"criteria\":[{\"id\":\"noi-dung\",\"score\":2.5," +
            "\"comment\":\"nhận xét ngắn\"}, ... đủ 5 tiêu chí đúng id ở trên, score không vượt tối đa]," +
            "\"comment\":\"nhận xét chung\",\"strengths\":[\"...\"],\"improvements\":[\"...\"]," +
            "\"paragraph_tips\":[{\"paragraph\":1,\"tip\":\"gợi ý sửa đoạn 1\"}]," +
            "\"improved_essay\":\"bài mẫu cải thiện viết lại từ chính ý của học sinh\"}"
    }

    // Gọi Gemini trên luồng nền; onDone nhận (tổng điểm, text kết quả) hoặc lỗi rõ ràng.
    private fun gradeEssayGeminiKt(kind: String, prompt: String, essay: String,
            onDone: (Double?, String) -> Unit) {
        if (aiModeKt() == "proxy") { gradeEssayProxyKt(kind, prompt, essay, onDone); return }
        val key = loadGeminiKeyKt()
        if (key.isBlank()) {
            onDone(null, "Chưa nhập API key Gemini trong app. Bấm \"Nhập API key Gemini\" " +
                "(key lưu mã hoá trên điện thoại này, cần mạng khi chấm), hoặc chấm offline theo rubric.")
            return
        }
        Thread {
            try {
                val body = JSONObject()
                    .put("contents", JSONArray().put(JSONObject().put("parts",
                        JSONArray().put(JSONObject().put("text", essayGeminiPromptKt(kind, prompt, essay))))))
                    // Model Gemini 3.x: bỏ temperature (tham số sampling
                    // bị bỏ qua/không khuyến nghị), chỉ giữ responseMimeType.
                    .put("generationConfig", JSONObject()
                        .put("responseMimeType", "application/json").also {
                            if (!geminiModelKt().startsWith("gemini-3")) it.put("temperature", 0.4)
                        })
                val conn = java.net.URL(
                    "https://generativelanguage.googleapis.com/v1beta/models/" +
                        geminiModelKt() + ":generateContent")
                    .openConnection() as java.net.HttpURLConnection
                conn.requestMethod = "POST"; conn.connectTimeout = 30000; conn.readTimeout = 90000
                conn.setRequestProperty("Content-Type", "application/json")
                conn.setRequestProperty("x-goog-api-key", key)
                conn.doOutput = true
                conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
                val code = conn.responseCode
                val raw = (if (code == 200) conn.inputStream else conn.errorStream)
                    ?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: ""
                if (code != 200) {
                    val msg = try { JSONObject(raw).optJSONObject("error")?.optString("message") ?: "" }
                        catch (e: Exception) { "" }
                    val friendly = when (code) {
                        400, 401, 403 -> "Gemini từ chối (API key sai/hết quyền): $msg"
                        429 -> "Gemini hết hạn mức miễn phí tạm thời (429) — chờ một lúc rồi thử lại. $msg"
                        else -> "Gemini lỗi $code: $msg"
                    }
                    handler.post { onDone(null, friendly) }
                    return@Thread
                }
                val text = JSONObject(raw).optJSONArray("candidates")?.optJSONObject(0)
                    ?.optJSONObject("content")?.optJSONArray("parts")?.optJSONObject(0)
                    ?.optString("text") ?: ""
                val jsonText = text.substring(text.indexOf('{'), text.lastIndexOf('}') + 1)
                val g = JSONObject(jsonText)
                val byId = mutableMapOf<String, JSONObject>()
                val critArr = g.optJSONArray("criteria") ?: JSONArray()
                for (i in 0 until critArr.length()) {
                    val c = critArr.optJSONObject(i) ?: continue
                    byId[c.optString("id")] = c
                }
                val sb = StringBuilder(); var total = 0.0
                for (c in essayCriteriaKt) {
                    val maxPts = c[2].toDouble()
                    val got = byId[c[0]]
                    val score = if (got == null) 0.0
                        else round(min(maxPts, max(0.0, got.optDouble("score"))) * 100) / 100
                    total += score
                    sb.append("• ${c[1]}: $score/$maxPts — ${got?.optString("comment") ?: "Gemini không chấm tiêu chí này"}\n")
                }
                total = round(total * 100) / 100
                sb.append("\nNhận xét chung: ${g.optString("comment")}\n")
                fun listText(name: String, title: String) {
                    val arr = g.optJSONArray(name) ?: return
                    if (arr.length() == 0) return
                    sb.append("\n$title\n")
                    for (i in 0 until arr.length()) sb.append("- ${arr.optString(i)}\n")
                }
                listText("strengths", "Điểm mạnh:"); listText("improvements", "Cần sửa:")
                val tips = g.optJSONArray("paragraph_tips")
                if (tips != null && tips.length() > 0) {
                    sb.append("\nGợi ý sửa từng đoạn:\n")
                    for (i in 0 until tips.length()) {
                        val t = tips.optJSONObject(i) ?: continue
                        sb.append("- Đoạn ${t.optInt("paragraph")}: ${t.optString("tip")}\n")
                    }
                }
                val improved = g.optString("improved_essay")
                if (improved.isNotBlank()) sb.append("\nBài mẫu cải thiện:\n$improved\n")
                sb.append("\nĐiểm do Gemini chấm — tham khảo để sửa bài, không thay điểm của giáo viên.")
                handler.post { onDone(total, sb.toString()) }
            } catch (e: Exception) {
                handler.post { onDone(null,
                    "Không gọi được Gemini (kiểm tra mạng): ${e.message}. Hoặc chấm offline theo rubric.") }
            }
        }.start()
    }

    // Chấm văn qua máy chủ QuangDev: chỉ gửi mã lớp + mã thiết bị,
    // API key nằm trên máy chủ, không lộ về điện thoại.
    private fun gradeEssayProxyKt(kind: String, prompt: String, essay: String,
            onDone: (Double?, String) -> Unit) {
        val base = proxyUrlKt().trim().trimEnd('/')
        val code = proxyCodeKt()
        if (base.isBlank() || code.isBlank()) {
            onDone(null, "Chưa nhập địa chỉ máy chủ QuangDev + mã truy cập lớp. " +
                "Nhập ở màn hình Chấm bài văn, hoặc chấm offline theo rubric.")
            return
        }
        Thread {
            try {
                val body = JSONObject().put("code", code).put("device_id", deviceIdKt())
                    .put("kind", "grade-essay")
                    .put("prompt", essayGeminiPromptKt(kind, prompt, essay))
                val conn = java.net.URL("$base/api/ai").openConnection() as java.net.HttpURLConnection
                conn.requestMethod = "POST"; conn.connectTimeout = 30000; conn.readTimeout = 100000
                conn.setRequestProperty("Content-Type", "application/json")
                conn.doOutput = true
                conn.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
                val httpCode = conn.responseCode
                val raw = (if (httpCode == 200) conn.inputStream else conn.errorStream)
                    ?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: ""
                val out = try { JSONObject(raw) } catch (e: Exception) { JSONObject() }
                if (httpCode != 200) {
                    val msg = out.optString("error").ifBlank { "Máy chủ AI lỗi $httpCode" }
                    handler.post { onDone(null, msg) }
                    return@Thread
                }
                val text = out.optString("text")
                val jsonText = text.substring(text.indexOf('{'), text.lastIndexOf('}') + 1)
                val g = JSONObject(jsonText)
                val byId = mutableMapOf<String, JSONObject>()
                val critArr = g.optJSONArray("criteria") ?: JSONArray()
                for (i in 0 until critArr.length()) {
                    val c = critArr.optJSONObject(i) ?: continue
                    byId[c.optString("id")] = c
                }
                val sb = StringBuilder(); var total = 0.0
                for (c in essayCriteriaKt) {
                    val maxPts = c[2].toDouble()
                    val got = byId[c[0]]
                    val score = if (got == null) 0.0
                        else round(min(maxPts, max(0.0, got.optDouble("score"))) * 100) / 100
                    total += score
                    sb.append("• ${c[1]}: $score/$maxPts — ${got?.optString("comment") ?: "AI không chấm tiêu chí này"}\n")
                }
                total = round(total * 100) / 100
                sb.append("\nNhận xét chung: ${g.optString("comment")}\n")
                val improved = g.optString("improved_essay")
                if (improved.isNotBlank()) sb.append("\nBài mẫu cải thiện:\n$improved\n")
                sb.append("\nĐiểm do AI chấm qua máy chủ QuangDev — tham khảo để sửa bài, không thay điểm của giáo viên.")
                handler.post { onDone(total, sb.toString()) }
            } catch (e: Exception) {
                handler.post { onDone(null,
                    "Không kết nối được máy chủ AI $base (kiểm tra địa chỉ/mạng/máy chủ đã bật chưa). Hoặc chấm offline theo rubric.") }
            }
        }.start()
    }

    private fun showEssayHome() {
        clear { showHome() }
        header("✍️ Chấm bài văn theo tiêu chí",
            "5 tiêu chí: nội dung • cấu trúc • dẫn chứng • diễn đạt • chính tả (thang 10).\n" +
            "Gemini AI: cần API key tự nhập trong app (lưu mã hoá trên máy) + mạng.\n" +
            "Offline: chấm theo rubric tự chấm + kiểm tra độ dài/cấu trúc, không cần key/mạng.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        val keyCard = card()
        keyCard.addView(tv("API key Gemini: " +
            if (loadGeminiKeyKt().isNotBlank()) "đã nhập ✓ (lưu mã hoá AndroidKeyStore, không hiện lại)"
            else "chưa nhập — vẫn chấm offline được", 15f, navy, true))
        keyCard.addView(space(6))
        keyCard.addView(btn("🔑 Nhập / xoá API key Gemini", false) {
            val et = EditText(this)
            et.hint = "Dán API key (để trống + Lưu = xoá key)"
            et.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD
            AlertDialog.Builder(this).setTitle("API key Gemini của bạn").setView(et)
                .setMessage("Key chỉ lưu mã hoá trên điện thoại này và chỉ gửi tới Google Gemini " +
                    "khi chấm bài. Cần mạng khi chấm bằng AI.")
                .setPositiveButton("Lưu (mã hoá)") { _, _ ->
                    try { saveGeminiKeyKt(et.text.toString().trim()) }
                    catch (e: Exception) {
                        Toast.makeText(this, "Không lưu được key: ${e.message}", Toast.LENGTH_LONG).show()
                    }
                    showEssayHome()
                }.setNegativeButton("Hủy", null).show()
        })
        keyCard.addView(space(6))
        keyCard.addView(tv("Chế độ AI: " + if (aiModeKt() == "proxy")
            "🏫 Máy chủ QuangDev (mã lớp)" else "🔑 Key riêng", 15f, navy, true))
        keyCard.addView(btn("🔀 Đổi chế độ AI (máy chủ QuangDev / key riêng)", false) {
            val items = arrayOf("🏫 Máy chủ QuangDev — mã lớp, không cần API key",
                "🔑 Key riêng — tự nhập Gemini API key")
            AlertDialog.Builder(this).setTitle("Chế độ AI")
                .setSingleChoiceItems(items, if (aiModeKt() == "proxy") 0 else 1) { d, which ->
                    getSharedPreferences("onthi10", MODE_PRIVATE).edit()
                        .putString("ai_mode", if (which == 0) "proxy" else "own").apply()
                    d.dismiss(); showEssayHome()
                }.setNegativeButton("Hủy", null).show()
        })
        keyCard.addView(tv("Máy chủ QuangDev: " + proxyUrlKt().ifBlank { "chưa nhập địa chỉ" } +
            " · mã lớp: " + if (proxyCodeKt().isNotBlank()) "đã nhập ✓ (mã hoá, không hiện lại)" else "chưa nhập",
            15f, navy, true))
        keyCard.addView(btn("🏫 Nhập địa chỉ máy chủ + mã lớp", false) {
            val layout = android.widget.LinearLayout(this).apply {
                orientation = android.widget.LinearLayout.VERTICAL }
            val urlEt = EditText(this).apply {
                hint = "https://ai.example.vn hoặc http://192.168.1.10:8899"
                setText(proxyUrlKt()) }
            val codeEt = EditText(this).apply {
                hint = "Mã truy cập lớp QD-XXXX-XXXX (để trống = giữ nguyên)"
                inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD }
            layout.addView(urlEt); layout.addView(codeEt)
            AlertDialog.Builder(this).setTitle("Máy chủ QuangDev").setView(layout)
                .setMessage("API key nằm trên máy chủ của giáo viên; điện thoại chỉ giữ mã lớp lưu mã hoá.")
                .setPositiveButton("Lưu") { _, _ ->
                    getSharedPreferences("onthi10", MODE_PRIVATE).edit()
                        .putString("proxy_url", urlEt.text.toString().trim().trimEnd('/'))
                        .putString("ai_mode", "proxy").apply()
                    if (codeEt.text.toString().isNotBlank()) {
                        try { saveSecretKt("proxy_code_enc", codeEt.text.toString().trim()) }
                        catch (e: Exception) {
                            Toast.makeText(this, "Không lưu được mã lớp: ${e.message}", Toast.LENGTH_LONG).show()
                        }
                    }
                    showEssayHome()
                }.setNegativeButton("Hủy", null).show()
        })
        keyCard.addView(space(6))
        keyCard.addView(tv("Model Gemini (key riêng): ${geminiModelKt()} (mặc định gemini-3.8-flash)", 15f, navy, true))
        keyCard.addView(btn("🤖 Chọn model Gemini", false) {
            val items = geminiModelsKt.toTypedArray()
            AlertDialog.Builder(this).setTitle("Model Gemini")
                .setSingleChoiceItems(items, geminiModelsKt.indexOf(geminiModelKt())) { d, which ->
                    getSharedPreferences("onthi10", MODE_PRIVATE).edit().putString("gemini_model", items[which]).apply()
                    d.dismiss(); showEssayHome()
                }.setNegativeButton("Hủy", null).show()
        })
        root.addView(keyCard)
        root.addView(tv("Chọn đề mẫu để viết/chấm", 17f, navy, true)); root.addView(space(8))
        for (p in essayPromptsKt) {
            root.addView(btn("${p.title} — ${p.words}", false) { showEssayWrite(p) })
        }
        root.addView(btn("✏️ Tự nhập đề khác") {
            showEssayWrite(EssayPromptKt("", "nghi-luan-xa-hoi", "Đề tự nhập", "", "400–600 chữ"))
        })
        if (essayLog.length() > 0) {
            root.addView(space(6))
            root.addView(tv("Lịch sử bài văn đã chấm (${essayLog.length()} bài)", 17f, navy, true))
            root.addView(space(8))
            for (i in essayLog.length() - 1 downTo max(0, essayLog.length() - 10)) {
                val rec = essayLog.optJSONObject(i) ?: continue
                root.addView(btn("${rec.optDouble("total")}/10 • ${rec.optString("source")} • " +
                    rec.optString("prompt").take(60), false) {
                    AlertDialog.Builder(this).setTitle("Bài đã chấm: ${rec.optDouble("total")}/10")
                        .setMessage("Đề: ${rec.optString("prompt")}\n\n${rec.optString("result")}\n\n" +
                            "Bài làm:\n${rec.optString("essay")}")
                        .setPositiveButton("Đóng", null).show()
                })
            }
        }
    }

    private fun showEssayWrite(p: EssayPromptKt) {
        clear { showEssayHome() }
        header("✍️ ${p.title}", "Dạng bài gợi ý độ dài: ${p.words}")
        root.addView(btn("⬅ Danh sách đề", false) { showEssayHome() })
        val c = card()
        c.addView(tv("Đề bài", 15f, navy, true)); c.addView(space(4))
        val promptEt = EditText(this); promptEt.setText(p.text)
        promptEt.hint = "Nhập đề bài…"; promptEt.minLines = 2; promptEt.maxLines = 4
        promptEt.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
        c.addView(promptEt); c.addView(space(8))
        c.addView(tv("Bài làm của em (dán hoặc viết, chia đoạn bằng Enter)", 15f, navy, true))
        c.addView(space(4))
        val essayEt = EditText(this); essayEt.hint = "Viết bài văn tại đây…"
        essayEt.minLines = 10; essayEt.maxLines = 20; essayEt.textSize = 16f
        essayEt.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
        essayEt.gravity = Gravity.TOP
        c.addView(essayEt)
        val wordTv = tv("0 chữ", 13f, muted); c.addView(wordTv)
        essayEt.addTextChangedListener(object : TextWatcher {
            override fun afterTextChanged(e: Editable?) {
                val n = e.toString().trim().split(Regex("\\s+")).count { it.isNotEmpty() }
                wordTv.text = "$n chữ"
            }
            override fun beforeTextChanged(s: CharSequence?, a: Int, b: Int, n: Int) {}
            override fun onTextChanged(s: CharSequence?, a: Int, b: Int, n: Int) {}
        })
        c.addView(space(8))
        c.addView(tv("Rubric tự chấm (tick trung thực — dùng cho chấm offline)", 15f, navy, true))
        val checks = mutableMapOf<String, MutableList<CheckBox>>()
        for (crit in essayCriteriaKt) {
            c.addView(space(6))
            c.addView(tv("${crit[1]} (tối đa ${crit[2]} điểm)", 15f, ink, true))
            checks[crit[0]] = mutableListOf()
            for (i in 3..5) {
                val cb = CheckBox(this); cb.text = crit[i]; cb.textSize = 14f
                checks[crit[0]]!!.add(cb); c.addView(cb)
            }
        }
        val result = LinearLayout(this); result.orientation = LinearLayout.VERTICAL
        fun showResult(total: Double, source: String, text: String) {
            essayLog.put(JSONObject().put("kind", p.kind)
                .put("prompt", promptEt.text.toString().trim())
                .put("essay", essayEt.text.toString().trim())
                .put("total", total).put("source", source).put("result", text)
                .put("at", System.currentTimeMillis()))
            while (essayLog.length() > 100) essayLog.remove(0)
            saveProgress()
            result.removeAllViews(); result.addView(space(8))
            result.addView(tv("⭐ $total/10 — $source", 20f, navy, true)); result.addView(space(6))
            result.addView(tv(text, 15f, ink))
            result.addView(space(8))
            result.addView(btn("↗️ Chia sẻ bài + kết quả", false) {
                shareText("Bài văn — QuangDev Ôn Thi 10",
                    "Đề: ${promptEt.text}\n\n${essayEt.text}\n\nKết quả chấm: $total/10 ($source)\n$text")
            })
        }
        fun validEssay(): String? {
            val essay = essayEt.text.toString().trim()
            if (promptEt.text.toString().isBlank()) {
                Toast.makeText(this, "Nhập đề bài trước nhé", Toast.LENGTH_LONG).show(); return null
            }
            if (essay.split(Regex("\\s+")).count { it.isNotEmpty() } < 30) {
                Toast.makeText(this, "Bài còn quá ngắn (dưới 30 chữ) — viết thêm rồi chấm nhé",
                    Toast.LENGTH_LONG).show(); return null
            }
            return essay
        }
        c.addView(space(8))
        c.addView(btn("🤖 Chấm bằng Gemini AI (cần key + mạng)") {
            val essay = validEssay() ?: return@btn
            result.removeAllViews(); result.addView(tv("Đang gửi bài cho Gemini chấm…", 15f, muted))
            gradeEssayGeminiKt(p.kind, promptEt.text.toString().trim(), essay) { total, text ->
                if (total == null) {
                    result.removeAllViews()
                    result.addView(tv("⚠️ Chưa chấm được: $text", 15f, red, true))
                } else showResult(total, "Gemini AI", text)
            }
        })
        c.addView(btn("📋 Chấm offline theo rubric (không cần key/mạng)") {
            val essay = validEssay() ?: return@btn
            val rubric = checks.mapValues { (_, list) -> list.map { it.isChecked } }
            val (total, text) = gradeEssayOfflineKt(p.kind, essay, rubric)
            showResult(total, "Offline theo rubric", text)
        })
        c.addView(btn("↗️ Xuất / chia sẻ bài văn", false) {
            shareText("Bài văn — QuangDev Ôn Thi 10",
                "Đề: ${promptEt.text}\n\n${essayEt.text}")
        })
        c.addView(result)
        root.addView(c)
    }

    // ---- Luyện nói: so khớp phát âm (LCS, khớp bản Windows) ----
    private fun speakingWordsKt(s: String): List<String> {
        val contractions = mapOf("don't" to "do not", "doesn't" to "does not", "didn't" to "did not",
            "can't" to "cannot", "won't" to "will not", "isn't" to "is not", "aren't" to "are not",
            "i'm" to "i am", "it's" to "it is", "i've" to "i have", "we're" to "we are",
            "they're" to "they are", "i'll" to "i will", "you're" to "you are",
            "that's" to "that is", "there's" to "there is", "let's" to "let us",
            "couldn't" to "could not", "shouldn't" to "should not", "wouldn't" to "would not",
            "haven't" to "have not")
        val out = mutableListOf<String>()
        for (w in normalizeWordsKt(s)) {
            val t = w.trim('\'')
            val exp = contractions[t]
            if (exp != null) out.addAll(exp.split(" ")) else if (t.isNotEmpty()) out.add(t)
        }
        return out
    }

    // Trả về (phần trăm, danh sách từ mẫu kèm đúng/sai, từ cần luyện, từ thừa)
    private fun scorePronunciationKt(target: String, heard: String):
            Triple<Int, List<Pair<String, Boolean>>, Pair<List<String>, List<String>>> {
        val want = speakingWordsKt(target); val got = speakingWordsKt(heard)
        if (want.isEmpty()) return Triple(0, emptyList(), emptyList<String>() to emptyList())
        val dp = Array(want.size + 1) { IntArray(got.size + 1) }
        for (i in 1..want.size) for (j in 1..got.size) {
            dp[i][j] = if (want[i - 1] == got[j - 1]) dp[i - 1][j - 1] + 1
                else max(dp[i - 1][j], dp[i][j - 1])
        }
        val correct = BooleanArray(want.size); val usedGot = BooleanArray(got.size)
        var i = want.size; var j = got.size
        while (i > 0 && j > 0) {
            when {
                want[i - 1] == got[j - 1] -> { correct[i - 1] = true; usedGot[j - 1] = true; i--; j-- }
                dp[i - 1][j] >= dp[i][j - 1] -> i--
                else -> j--
            }
        }
        val words = want.mapIndexed { idx, w -> w to correct[idx] }
        val practice = words.filter { !it.second }.map { it.first }
        val extra = got.filterIndexed { idx, _ -> !usedGot[idx] }
        val percent = (correct.count { it } * 100.0 / want.size + 0.5).toInt()
        return Triple(percent, words, practice to extra)
    }

    private var pendingSpeakItem: SpeakingItemKt? = null
    private var pendingSpeakHeard: EditText? = null
    private var pendingSpeakResult: LinearLayout? = null
    private val reqSpeech = 103
    private val reqMicPermission = 104

    private fun showSpeakingHome() {
        clear { showHome() }
        header("🎤 Luyện nói tiếng Anh",
            "Nghe câu mẫu (TTS), bấm Ghi âm rồi đọc theo — chấm % từng từ.\n" +
            "Quyền micro chỉ xin khi bấm ghi. App không lưu bản ghi; giọng nói chỉ đi tới " +
            "dịch vụ nhận dạng của điện thoại (thường cần mạng).")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        var lastTopic = ""
        for (it in speakingItemsKt) {
            if (it.topic != lastTopic) {
                lastTopic = it.topic
                root.addView(space(6))
                root.addView(tv("Chủ đề: ${it.topic}", 16f, navy, true)); root.addView(space(6))
            }
            root.addView(btn("${it.title} — ${speakingWordsKt(it.text).size} từ", false) {
                showSpeakingItem(it)
            })
        }
        if (speakingLog.length() > 0) {
            root.addView(space(8))
            root.addView(tv("Lịch sử luyện nói gần đây", 16f, navy, true)); root.addView(space(6))
            for (i in speakingLog.length() - 1 downTo max(0, speakingLog.length() - 10)) {
                val rec = speakingLog.optJSONObject(i) ?: continue
                root.addView(tv("• ${rec.optInt("percent")}% — ${rec.optString("topic")} — " +
                    "\"${rec.optString("heard")}\"", 14f, muted))
            }
        }
    }

    private fun showSpeakingItem(item: SpeakingItemKt) {
        clear { showSpeakingHome() }
        header("🎤 ${item.title}", "Chủ đề: ${item.topic}")
        root.addView(btn("⬅ Danh sách câu mẫu", false) { showSpeakingHome() })
        val c = card()
        c.addView(tv(item.text, 19f, ink, true)); c.addView(space(6))
        c.addView(tv(item.vi, 14f, muted)); c.addView(space(10))
        val heardEt = EditText(this)
        heardEt.hint = "Máy nghe được sẽ hiện tại đây (hoặc tự gõ câu đã đọc)"
        heardEt.minLines = 2; heardEt.maxLines = 4
        heardEt.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
        val result = LinearLayout(this); result.orientation = LinearLayout.VERTICAL
        pendingSpeakItem = item; pendingSpeakHeard = heardEt; pendingSpeakResult = result
        c.addView(btn("🔊 Nghe chậm") { speakEn(item.text, 0.75f) })
        c.addView(btn("🔊 Nghe tốc độ thường", false) { speakEn(item.text, 1.0f) })
        c.addView(btn("🎤 Ghi âm & đọc theo") { startSpeechRecognition() })
        c.addView(space(6)); c.addView(heardEt); c.addView(space(6))
        c.addView(btn("✔ Chấm phát âm") { scoreSpeakingNow() })
        c.addView(result)
        root.addView(c)
        val idx = speakingItemsKt.indexOf(item)
        if (idx < speakingItemsKt.size - 1)
            root.addView(btn("Câu tiếp →", false) { showSpeakingItem(speakingItemsKt[idx + 1]) })
    }

    private fun startSpeechRecognition() {
        if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) !=
                android.content.pm.PackageManager.PERMISSION_GRANTED) {
            requestPermissions(arrayOf(android.Manifest.permission.RECORD_AUDIO), reqMicPermission)
            return
        }
        launchRecognizer()
    }

    private fun launchRecognizer() {
        val intent = Intent(android.speech.RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
            putExtra(android.speech.RecognizerIntent.EXTRA_LANGUAGE_MODEL,
                android.speech.RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            putExtra(android.speech.RecognizerIntent.EXTRA_LANGUAGE, "en-US")
            putExtra(android.speech.RecognizerIntent.EXTRA_PROMPT, "Đọc to câu tiếng Anh mẫu…")
        }
        try {
            startActivityForResult(intent, reqSpeech)
        } catch (e: Exception) {
            pendingSpeakResult?.let {
                it.removeAllViews()
                it.addView(tv("⚠️ Máy chưa có dịch vụ nhận dạng giọng nói (SpeechRecognizer). " +
                    "Hãy cài/bật ứng dụng giọng nói của Google, hoặc luyện đọc theo TTS rồi " +
                    "tự gõ câu đã đọc vào ô trên để chấm.", 15f, red, true))
            }
        }
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>,
            grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == reqMicPermission) {
            if (grantResults.isNotEmpty() &&
                    grantResults[0] == android.content.pm.PackageManager.PERMISSION_GRANTED) {
                launchRecognizer()
            } else {
                Toast.makeText(this, "Chưa cấp quyền micro — vẫn nghe TTS đọc theo và " +
                    "tự gõ câu đã đọc để chấm được.", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun scoreSpeakingNow() {
        val item = pendingSpeakItem ?: return
        val heard = pendingSpeakHeard?.text?.toString()?.trim() ?: ""
        val result = pendingSpeakResult ?: return
        if (heard.isBlank()) {
            Toast.makeText(this, "Chưa nghe được giọng nói nào — bấm Ghi âm đọc theo, " +
                "hoặc gõ câu em đã đọc.", Toast.LENGTH_LONG).show()
            return
        }
        val (percent, words, practiceExtra) = scorePronunciationKt(item.text, heard)
        val (practice, extra) = practiceExtra
        speakingLog.put(JSONObject().put("item_id", item.id).put("topic", item.topic)
            .put("percent", percent).put("heard", heard).put("at", System.currentTimeMillis()))
        while (speakingLog.length() > 200) speakingLog.remove(0)
        saveProgress()
        result.removeAllViews(); result.addView(space(8))
        result.addView(tv("⭐ $percent% — đúng ${words.count { it.second }}/${words.size} từ",
            20f, navy, true))
        result.addView(space(6))
        result.addView(tv(words.joinToString("  ") { if (it.second) "✅${it.first}" else "❌${it.first}" },
            16f, ink))
        result.addView(space(6))
        result.addView(tv(when {
            percent >= 90 -> "Phát âm rất tốt! Thử câu tiếp theo nhé."
            percent >= 70 -> "Khá tốt — luyện lại các từ ❌ bên dưới."
            percent >= 40 -> "Đang tiến bộ — nghe TTS, đọc theo từng cụm ngắn rồi ghi âm lại."
            else -> "Chưa khớp nhiều — nghe chậm, đọc to rõ từng từ, kiểm tra micro/tiếng ồn."
        }, 15f, ink))
        if (practice.isNotEmpty()) {
            result.addView(space(6))
            result.addView(tv("Từ cần luyện lại (bấm để nghe):", 15f, navy, true))
            for (w in practice.distinct()) {
                result.addView(btn("🔊 $w", false) { speakEn(w, 0.7f) })
            }
        }
        if (extra.isNotEmpty()) {
            result.addView(space(4))
            result.addView(tv("Từ thừa máy nghe được: ${extra.joinToString(", ")}", 13f, muted))
        }
        result.addView(space(4))
        result.addView(tv("Máy nghe được: \"$heard\"", 13f, muted))
    }

    // ================= hướng dẫn sử dụng (v0.7.1) =================
    // Nguồn chung data/guide.json với bản Windows (copy vào assets khi build).
    private fun noAccent(s: String): String {
        val n = Normalizer.normalize(s.lowercase(Locale.ROOT), Normalizer.Form.NFD)
        return n.replace(Regex("\\p{Mn}+"), "").replace('đ', 'd')
    }

    private fun guideReadSet(): MutableSet<String> =
        getSharedPreferences("onthi10", MODE_PRIVATE)
            .getStringSet("guide_read", emptySet())?.toMutableSet() ?: mutableSetOf()

    private fun guideMarkRead(id: String) {
        val set = guideReadSet(); set.add(id)
        getSharedPreferences("onthi10", MODE_PRIVATE).edit()
            .putStringSet("guide_read", set).apply()
    }

    private fun helpHere() {
        val t = noAccent(currentScreenTitle)
        val phrase = when {
            t.contains("flashcard") -> "flashcard"
            t.contains("nghe") -> "nghe tieng anh"
            t.contains("cham bai van") || t.contains("cham van") -> "cham bai van"
            t.contains("luyen noi") -> "luyen noi"
            t.contains("phong thi") || t.contains("thi dau") -> "phong thi truc tuyen"
            t.contains("kho de") -> "kho de"
            t.contains("lo trinh") -> "lo trinh"
            t.contains("so cau sai") || t.contains("on cau") || t.contains("danh dau") -> "so tay cau sai"
            t.contains("dong bo") -> "dong bo"
            t.contains("bai giao") || t.contains("lop") -> "quan ly lop"
            t.contains("so tay") || t.contains("phieu") -> "in an"
            t.contains("thi thu") -> "thi thu"
            t.contains("test nhanh") -> "test nhanh"
            t.contains("bieu do") || t.contains("tien do") -> "tien do"
            t.contains("toan") || t.contains("ngu van") || t.contains("tieng anh") -> "kien thuc cong thuc"
            else -> "ho so hoc sinh"
        }
        val q = noAccent(phrase)
        val best = guideSections.firstOrNull { noAccent(it.title).contains(q) }
            ?: guideSections.firstOrNull { noAccent(it.title + " " + it.keywords).contains(q) }
        if (best != null) showGuideSection(best) else showGuide(phrase)
    }

    private fun showGuide(initialSearch: String = "") {
        clear { showHome() }
        header("📖 Hướng dẫn sử dụng chi tiết",
            "Từng bước bấm gì, nhập gì, kết quả ra sao cho mọi tính năng.\n" +
                "Tìm kiếm không dấu cũng được, ví dụ: phong thi, flashcard, ma lop.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        root.addView(btn("▶ Xem lại tour giới thiệu", false) { startTour() })
        root.addView(btn("🖨 In / xuất PDF toàn bộ hướng dẫn", false) {
            printHtml("Hướng dẫn QuangDev Ôn Thi 10", guideHtml(null))
        })
        root.addView(btn("📤 Chia sẻ hướng dẫn (text)", false) {
            shareText("Hướng dẫn QuangDev Ôn Thi 10", guideText(null))
        })
        val read = guideReadSet()
        root.addView(tv("Đã đọc ${read.size}/${guideSections.size} mục hướng dẫn.",
            14f, muted)); root.addView(space(8))
        val et = EditText(this)
        et.hint = "🔎 Tìm trong hướng dẫn…"
        et.setText(initialSearch)
        et.setPadding(dp(14), dp(12), dp(14), dp(12))
        et.background = bgRound(Color.WHITE, 12)
        root.addView(et); root.addView(space(10))
        val listBox = LinearLayout(this); listBox.orientation = LinearLayout.VERTICAL
        root.addView(listBox)
        fun renderList() {
            listBox.removeAllViews()
            val q = noAccent(et.text.toString().trim())
            var group = ""; var shown = 0
            guideSections.forEachIndexed { i, sec ->
                val hay = noAccent(sec.title + " " + sec.group + " " + sec.keywords + " " + sec.body)
                if (q.isNotEmpty() && !hay.contains(q)) return@forEachIndexed
                shown++
                if (sec.group != group) {
                    group = sec.group
                    listBox.addView(tv(group, 17f, navy, true)); listBox.addView(space(6))
                }
                val mark = if (sec.id in read) "  ✓ đã đọc" else ""
                listBox.addView(btn("${i + 1}. ${sec.icon} ${sec.title}$mark", false) {
                    showGuideSection(sec)
                })
            }
            if (shown == 0) listBox.addView(tv(
                "Không tìm thấy mục nào. Thử gõ ngắn hơn, ví dụ: thi, ai, in, lop.", 15f, muted))
        }
        et.addTextChangedListener(object : TextWatcher {
            override fun afterTextChanged(e: Editable?) { renderList() }
            override fun beforeTextChanged(c0: CharSequence?, a: Int, b: Int, c1: Int) {}
            override fun onTextChanged(c0: CharSequence?, a: Int, b: Int, c1: Int) {}
        })
        renderList()
    }

    private fun mdPlain(md: String): String = md
        .replace(Regex("\\*\\*([^*]+)\\*\\*"), "$1")
        .replace(Regex("`([^`]+)`"), "$1")

    private fun showGuideSection(sec: GuideSection) {
        guideMarkRead(sec.id)
        clear { showGuide() }
        val idx = guideSections.indexOf(sec)
        header("${sec.icon} ${sec.title}", "Mục ${idx + 1}/${guideSections.size} • ${sec.group}")
        root.addView(btn("⬅ Mục lục hướng dẫn", false) { showGuide() })
        val c = card()
        for (raw in sec.body.split("\n")) {
            val t = raw.trim()
            when {
                t.isEmpty() -> c.addView(space(6))
                t.startsWith("### ") -> { c.addView(space(8)); c.addView(tv(mdPlain(t.drop(4)), 16f, navy2, true)) }
                t.startsWith("## ") -> { c.addView(space(10)); c.addView(tv(mdPlain(t.drop(3)), 18f, navy, true)) }
                t.startsWith("# ") -> { c.addView(space(10)); c.addView(tv(mdPlain(t.drop(2)), 18f, navy, true)) }
                t.startsWith("- ") || t.startsWith("* ") ->
                    c.addView(tv("•  " + mdPlain(t.drop(2)), 16f))
                t.startsWith("> ") -> c.addView(tv("💡 " + mdPlain(t.drop(2)), 16f, navy2))
                t == "---" -> c.addView(space(8))
                else -> c.addView(tv(mdPlain(t), 16f))
            }
        }
        root.addView(c)
        root.addView(btn("🖨 In / xuất PDF mục này", false) {
            printHtml(sec.title, guideHtml(sec))
        })
        root.addView(btn("📤 Chia sẻ mục này (text)", false) {
            shareText(sec.title, guideText(sec))
        })
        if (idx > 0) root.addView(btn("⬅ ${guideSections[idx - 1].title}", false) {
            showGuideSection(guideSections[idx - 1])
        })
        if (idx < guideSections.size - 1) root.addView(btn("${guideSections[idx + 1].title} ➡") {
            showGuideSection(guideSections[idx + 1])
        })
    }

    private fun guideText(only: GuideSection?): String = buildString {
        append("HƯỚNG DẪN SỬ DỤNG QUANGDEV ÔN THI 10\n")
        val secs = if (only != null) listOf(only) else guideSections
        for (sec in secs) {
            append("\n${sec.icon} ${sec.title}\n")
            append(mdPlain(sec.body.replace(Regex("^#{1,3} ", RegexOption.MULTILINE), "")))
            append("\n")
        }
    }

    private fun guideHtml(only: GuideSection?): String = buildString {
        append("<html><head><meta charset='utf-8'><style>body{font-family:sans-serif;line-height:1.65;color:#16213c}" +
            "h1,h2{color:#0b1f4b}blockquote{background:#fff7e0;border-left:4px solid #f5b301;padding:8px 14px;margin:10px 0}</style></head><body>")
        append("<h1>📖 Hướng dẫn sử dụng QuangDev Ôn Thi 10</h1>")
        val secs = if (only != null) listOf(only) else guideSections
        for (sec in secs) {
            append("<h2>${htmlEsc(sec.icon)} ${htmlEsc(sec.title)}</h2>")
            var inList = false
            for (raw in sec.body.split("\n")) {
                val t = raw.trim()
                val isItem = t.startsWith("- ") || t.startsWith("* ") ||
                    Regex("^\\d+[.)] ").containsMatchIn(t)
                if (isItem && !inList) { append("<ul>"); inList = true }
                if (!isItem && inList) { append("</ul>"); inList = false }
                when {
                    t.isEmpty() -> {}
                    t.startsWith("## ") || t.startsWith("# ") ->
                        append("<h3>${htmlEsc(mdPlain(t.replace(Regex("^#{1,3} "), "")))}</h3>")
                    t.startsWith("### ") ->
                        append("<h4>${htmlEsc(mdPlain(t.drop(4)))}</h4>")
                    t.startsWith("> ") ->
                        append("<blockquote>${htmlEsc(mdPlain(t.drop(2)))}</blockquote>")
                    isItem -> append("<li>${htmlEsc(mdPlain(t.replace(Regex("^(- |\\* |\\d+[.)] )"), "")))}</li>")
                    t == "---" -> append("<hr>")
                    else -> append("<p>${htmlEsc(mdPlain(t))}</p>")
                }
            }
            if (inList) append("</ul>")
        }
        append("</body></html>")
    }

    // ---- tour giới thiệu lần đầu mở app ----
    private val tourSteps = listOf(
        "🎓 Chào mừng đến QuangDev Ôn Thi 10" to
            "App ôn thi vào lớp 10 đủ 3 môn Toán, Ngữ văn, Tiếng Anh: 22 chuyên đề, 1.930 câu hỏi, học offline không cần mạng.",
        "👤 Bước 1: Tên học sinh" to
            "Bấm nút Tên học sinh ở trang chính để nhập tên. Điểm, sổ câu sai và kế hoạch ôn lưu theo máy này.",
        "📚 Bước 2: Học kiến thức rồi luyện tập" to
            "Chọn môn, chọn chuyên đề để xem lý thuyết, công thức, ví dụ. Luyện tập chấm ngay từng câu; câu sai vào sổ tay ôn lại sau 1, 3, 7 ngày.",
        "📝 Bước 3: Test nhanh và thi thử" to
            "Test nhanh 15 phút kiểm tra hằng ngày. Thi thử bấm giờ đúng thời gian thật theo cấu trúc Chung, Hà Nội, TP.HCM, Đà Nẵng.",
        "🃏 Bước 4: Flashcard, nghe, nói, chấm văn" to
            "Flashcard học thuộc công thức và từ vựng; Nghe Anh chép chính tả; Luyện nói chấm phát âm; Chấm văn AI chấm theo 5 tiêu chí.",
        "📖 Cần giúp đỡ bất cứ lúc nào" to
            "Bấm ❓ Trợ giúp màn hình này để mở đúng mục hướng dẫn, hoặc vào 📖 Hướng dẫn sử dụng chi tiết ở trang chính."
    )

    private fun maybeTour() {
        val done = getSharedPreferences("onthi10", MODE_PRIVATE)
            .getBoolean("tour_done", false)
        if (!done) startTour()
    }

    private fun startTour() { showTourStep(0) }

    private fun showTourStep(i: Int) {
        val (title, body) = tourSteps[i]
        val dlg = AlertDialog.Builder(this)
            .setTitle(title)
            .setMessage(body + "\n\nBước ${i + 1}/${tourSteps.size}")
            .setNegativeButton("Bỏ qua") { _, _ -> endTour() }
        if (i > 0) dlg.setNeutralButton("⬅ Trước") { _, _ -> showTourStep(i - 1) }
        if (i < tourSteps.size - 1) dlg.setPositiveButton("Tiếp ➡") { _, _ -> showTourStep(i + 1) }
        else dlg.setPositiveButton("📖 Mở hướng dẫn") { _, _ -> endTour(); showGuide() }
        dlg.setOnCancelListener { endTour() }
        dlg.show()
    }

    private fun endTour() {
        getSharedPreferences("onthi10", MODE_PRIVATE).edit()
            .putBoolean("tour_done", true).apply()
    }

}

// v0.4: nhận báo thức nhắc học, hiện thông báo và lên lịch lại ngày mai.
class ReminderReceiver : android.content.BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        try {
            val prefs = context.getSharedPreferences("onthi10", Context.MODE_PRIVATE)
            val raw = prefs.getString("progress", null) ?: return
            val o = JSONObject(raw)
            val reminderAt = o.optString("reminder_at")
            if (reminderAt.isBlank()) return
            val isBoot = intent.action == Intent.ACTION_BOOT_COMPLETED
            val nm = context.getSystemService(Context.NOTIFICATION_SERVICE)
                as android.app.NotificationManager
            if (android.os.Build.VERSION.SDK_INT >= 26) {
                nm.createNotificationChannel(android.app.NotificationChannel(
                    "nhac-hoc", "Nhắc học", android.app.NotificationManager.IMPORTANCE_DEFAULT))
            }
            val open = Intent(context, MainActivity::class.java).apply {
                flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
            }
            val pi = android.app.PendingIntent.getActivity(
                context, 1002, open,
                android.app.PendingIntent.FLAG_UPDATE_CURRENT or android.app.PendingIntent.FLAG_IMMUTABLE)
            val notif = android.app.Notification.Builder(context, "nhac-hoc")
                .setSmallIcon(android.R.drawable.ic_dialog_info)
                .setContentTitle("Đến giờ ôn thi lớp 10 rồi!")
                .setContentText("Mở QuangDev Ôn Thi 10 xem kế hoạch hôm nay: chuyên đề yếu, câu sai đến hạn, flashcard.")
                .setContentIntent(pi)
                .setAutoCancel(true)
                .build()
            if (!isBoot) nm.notify(1003, notif)
            // Lên lịch lại cho ngày mai cùng giờ.
            val parts = reminderAt.split(":")
            if (parts.size == 2) {
                val cal = java.util.Calendar.getInstance().apply {
                    set(java.util.Calendar.HOUR_OF_DAY, parts[0].toInt())
                    set(java.util.Calendar.MINUTE, parts[1].toInt())
                    set(java.util.Calendar.SECOND, 0)
                    if (isBoot) {
                        if (timeInMillis <= System.currentTimeMillis()) add(java.util.Calendar.DAY_OF_YEAR, 1)
                    } else {
                        add(java.util.Calendar.DAY_OF_YEAR, 1)
                    }
                }
                val am = context.getSystemService(Context.ALARM_SERVICE) as android.app.AlarmManager
                val next = android.app.PendingIntent.getBroadcast(
                    context, 1001, Intent(context, ReminderReceiver::class.java),
                    android.app.PendingIntent.FLAG_UPDATE_CURRENT or android.app.PendingIntent.FLAG_IMMUTABLE)
                am.setAndAllowWhileIdle(android.app.AlarmManager.RTC_WAKEUP, cal.timeInMillis, next)
            }
        } catch (e: Exception) { /* không để nhắc học làm crash app */ }
    }
}
