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
import android.text.InputType
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.Button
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
import kotlin.math.max
import kotlin.math.min
import kotlin.math.round

// QuangDev Ôn Thi 10 v0.1 — bản Android cho học sinh, offline hoàn toàn.
// Dữ liệu nhúng trong assets (topics.json + questions.json, cùng schema bản Windows).
// Tiến độ lưu SharedPreferences; xuất/nhập JSON đồng bộ với Windows (xem màn Đồng bộ).

data class Topic(
    val id: String, val subject: String, val name: String, val theory: String,
    val formulas: List<String>, val exQ: String, val exA: String,
    val errors: List<String>, val tips: List<String>
)

data class Question(
    val id: String, val subject: String, val topic: String, val level: String,
    val type: String, val question: String, val options: List<String>,
    val answer: String, val explanation: String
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
    private lateinit var root: LinearLayout
    private lateinit var scroll: ScrollView
    private var backAction: (() -> Unit)? = null

    // ---- tiến độ (lưu SharedPreferences dạng JSON) ----
    private var attempts = JSONArray()          // các lượt làm bài
    private var wrong = JSONObject()            // questionId -> số lần sai
    private var marked = mutableSetOf<String>() // câu đánh dấu khó
    private var topicStats = JSONObject()       // "subject/topic" -> [đúng, tổng]
    private var studentName = ""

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
        showHome()
    }

    override fun onDestroy() { handler.removeCallbacks(tick); super.onDestroy() }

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
                    o.optString("answer"), o.optString("explanation")
                )
            }
        } catch (e: Exception) {
            topics = emptyList(); questions = emptyList()
        }
    }

    private fun loadProgress() {
        val raw = getSharedPreferences("onthi10", MODE_PRIVATE).getString("progress", null) ?: return
        try {
            val o = JSONObject(raw)
            attempts = o.optJSONArray("attempts") ?: JSONArray()
            wrong = o.optJSONObject("wrong") ?: JSONObject()
            topicStats = o.optJSONObject("topic_stats") ?: JSONObject()
            studentName = o.optString("student_name")
            val m = o.optJSONArray("marked") ?: JSONArray()
            marked = (0 until m.length()).map { m.optString(it) }.toMutableSet()
        } catch (e: Exception) { /* dữ liệu hỏng: bắt đầu mới */ }
    }

    private fun saveProgress() {
        val o = JSONObject()
        o.put("attempts", attempts); o.put("wrong", wrong)
        o.put("topic_stats", topicStats); o.put("student_name", studentName)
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
        saveProgress()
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
        val h = LinearLayout(this); h.orientation = LinearLayout.VERTICAL
        h.background = bgRound(navy, 18); h.setPadding(dp(18), dp(16), dp(18), dp(16))
        val lp = LinearLayout.LayoutParams(-1, -2); lp.bottomMargin = dp(14); h.layoutParams = lp
        h.addView(tv(title, 22f, Color.WHITE, true))
        if (sub.isNotEmpty()) { h.addView(space(4)); h.addView(tv(sub, 14f, Color.rgb(191, 209, 235))) }
        root.addView(h)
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
                "${attempts.length()} lượt bài • sổ câu sai: ${wrong.length()} câu • đánh dấu: ${marked.size} câu"))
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
        root.addView(btn("📝 Thi thử bấm giờ (Toán 120′ • Văn 120′ • Anh 60′)", false) { showExamPick() })
        root.addView(space(4))
        root.addView(tv("Ôn lại & theo dõi", 17f, navy, true)); root.addView(space(8))
        root.addView(btn("❌ Sổ câu sai (${wrong.length()}) — làm lại", false) { showWrongBook() })
        root.addView(btn("⭐ Câu đã đánh dấu (${marked.size})", false) { showMarked() })
        root.addView(btn("📊 Biểu đồ mạnh / yếu & lịch sử bài làm", false) { showProgress() })
        root.addView(btn("🔄 Đồng bộ tiến độ với máy tính (Windows)", false) { showSync() })
        root.addView(btn("👤 Tên học sinh" + if (studentName.isNotBlank()) ": $studentName" else "", false) { editName() })
        root.addView(space(6))
        root.addView(tv("QuangDev Ôn Thi 10 v0.1 • Trợ lý Thơm AI • Dữ liệu lưu ngay trên điện thoại, không cần mạng.",
            12f, muted))
    }

    private fun editName() {
        val et = EditText(this); et.setText(studentName); et.hint = "Ví dụ: Nguyễn Văn A"
        AlertDialog.Builder(this).setTitle("Tên học sinh").setView(et)
            .setPositiveButton("Lưu") { _, _ ->
                studentName = et.text.toString().trim(); saveProgress(); showHome()
            }.setNegativeButton("Hủy", null).show()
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
            val b2 = btn("✏️ Luyện ngay", false) { startPractice(t) }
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
        root.addView(btn("✏️ Luyện chuyên đề này (10 câu, chấm ngay)") { startPractice(t) })
    }

    // ================= chọn bài kiểm tra =================
    private fun pickQuestions(subject: String?, count: Int, topic: String? = null): List<Question> {
        var pool = questions.filter {
            (subject == null || it.subject == subject) && (topic == null || it.topic == topic)
        }
        // trộn đều chuyên đề: xáo trộn rồi lấy vòng tròn theo chuyên đề
        pool = pool.shuffled()
        if (pool.size <= count) return pool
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
        return out.shuffled()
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

    private fun showExamPick() {
        clear { showHome() }
        header("📝 Thi thử bấm giờ", "Đề trộn chuyên đề, chấm thang 10. Tự luận hiện đáp án mẫu để tự chấm.")
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        root.addView(btn("➗ Thi thử Toán — 120 phút • 25 câu") {
            startSession(Session("thi-thu", "Thi thử Toán", "toan", "",
                pickQuestions("toan", 25), false, 120 * 60))
        })
        root.addView(btn("📖 Thi thử Ngữ văn — 120 phút • 15 câu") {
            startSession(Session("thi-thu", "Thi thử Ngữ văn", "van", "",
                pickQuestions("van", 15), false, 120 * 60))
        })
        root.addView(btn("🔤 Thi thử Tiếng Anh — 60 phút • 40 câu") {
            startSession(Session("thi-thu", "Thi thử Tiếng Anh", "anh", "",
                pickQuestions("anh", 40), false, 60 * 60))
        })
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
    private fun answerDisplay(q: Question): String {
        if (q.type != "trac-nghiem" || q.options.isEmpty()) return q.answer
        val i = correctLetter(q).firstOrNull()?.minus('A') ?: -1
        return if (i in q.options.indices) "${correctLetter(q)}. ${stripLetter(q.options[i])}" else q.answer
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
            when (q.type) { "tu-luan" -> " • Tự luận"; "dien-dap-an" -> " • Điền đáp án"; else -> " • Trắc nghiệm" },
            13f, muted))
        c.addView(space(6))
        c.addView(tv(q.question, 18f, ink, true))
        c.addView(space(10))

        val already = s.graded.contains(q.id)
        val feedback = LinearLayout(this); feedback.orientation = LinearLayout.VERTICAL

        fun showFeedback(pts: Double) {
            feedback.removeAllViews()
            feedback.addView(space(6))
            feedback.addView(tv(
                when { pts >= 0.99 -> "✅ Đúng rồi!"; pts > 0 -> "🟡 Đúng một phần."; else -> "❌ Chưa đúng." },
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

        when (q.type) {
            "trac-nghiem" -> {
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
            "dien-dap-an" -> {
                val et = EditText(this); et.hint = "Nhập đáp án của em…"; et.textSize = 17f
                et.setText(s.given[q.id] ?: "")
                et.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
                c.addView(et); c.addView(space(8))
                c.addView(btn("✔ Kiểm tra / Lưu đáp án") {
                    val g = et.text.toString()
                    if (s.immediate) commit(gradeObjective(q, g), g)
                    else { s.given[q.id] = g; Toast.makeText(this, "Đã lưu đáp án.", Toast.LENGTH_SHORT).show(); refreshNav(s) }
                })
            }
            else -> { // tu-luan
                val et = EditText(this); et.hint = "Viết bài làm của em ở đây (có thể viết ra giấy rồi tự chấm)…"
                et.textSize = 16f; et.minLines = 4
                et.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
                et.setText(s.given[q.id] ?: "")
                c.addView(et); c.addView(space(8))
                val reveal = LinearLayout(this); reveal.orientation = LinearLayout.VERTICAL
                c.addView(btn("👀 Xem đáp án mẫu & tự chấm", false) {
                    s.given[q.id] = et.text.toString()
                    reveal.removeAllViews()
                    reveal.addView(tv("Đáp án mẫu:", 16f, navy, true)); reveal.addView(space(4))
                    reveal.addView(tv(q.answer))
                    if (q.explanation.isNotBlank()) { reveal.addView(space(4)); reveal.addView(tv("💡 ${q.explanation}")) }
                    reveal.addView(space(8))
                    reveal.addView(tv("Em tự chấm bài của mình:", 15f, navy, true)); reveal.addView(space(6))
                    reveal.addView(btn("✅ Đạt (1 điểm)") { commit(1.0, et.text.toString()) })
                    reveal.addView(btn("🟡 Đạt một phần (0,5 điểm)", false) { commit(0.5, et.text.toString()) })
                    reveal.addView(btn("❌ Chưa đạt (0 điểm)", false) { commit(0.0, et.text.toString()) })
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
        // chấm các câu chưa chấm (bài bấm giờ): trắc nghiệm/điền tự chấm, tự luận chưa tự chấm = 0
        for (q in s.qs) {
            if (!s.graded.contains(q.id)) {
                val g = s.given[q.id] ?: ""
                val pts = when (q.type) {
                    "tu-luan" -> 0.0
                    "trac-nghiem" -> {
                        val li = g.trim().firstOrNull()?.uppercaseChar()?.minus('A') ?: -1
                        if (li in q.options.indices) gradeMc(q, li) else 0.0
                    }
                    else -> gradeObjective(q, g)
                }
                s.graded.add(q.id); s.points[q.id] = pts
                if (g.isNotBlank() || q.type != "tu-luan") recordAnswer(q, pts)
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
            if (q.type == "tu-luan") a.put("self_graded", true)
            ans.put(a)
        }
        att.put("answers", ans)
        attempts.put(att); saveProgress()

        clear { showHome() }
        header("🏁 Kết quả: ${s.title}", "Thời gian làm bài: ${fmtTime(duration)}")
        val c = card()
        c.addView(tv("Điểm: ${fmtScore(score10)} / 10", 30f, navy, true)); c.addView(space(6))
        c.addView(tv("Đúng $correct/${s.qs.size} câu" +
            if (s.qs.any { it.type == "tu-luan" }) " • tự luận do em tự chấm theo đáp án mẫu" else ""))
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
            rc.addView(space(4)); rc.addView(tv(q.question, 16f, ink, true)); rc.addView(space(4))
            val g = s.given[q.id] ?: ""
            if (g.isNotBlank()) rc.addView(tv("Em trả lời: $g"))
            rc.addView(tv("Đáp án đúng: ${answerDisplay(q)}", 15f, navy, true))
            if (q.explanation.isNotBlank()) { rc.addView(space(2)); rc.addView(tv("💡 ${q.explanation}")) }
            root.addView(rc)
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
    private fun questionListScreen(title: String, sub: String, qs: List<Question>, emptyMsg: String) {
        clear { showHome() }
        header(title, sub)
        root.addView(btn("⬅ Về trang chính", false) { showHome() })
        if (qs.isEmpty()) {
            val c = card(); c.addView(tv(emptyMsg)); root.addView(c); return
        }
        root.addView(btn("✏️ Luyện ${min(qs.size, 15)} câu này (chấm ngay)") {
            startSession(Session("lam-lai", title, "", "", qs.shuffled().take(15), true, 0))
        })
        for (q in qs) {
            val c = card()
            c.addView(tv("${subjectName(q.subject)} • ${topicName(q.topic)} • ${levelName(q.level)}" +
                if (wrong.has(q.id)) " • sai ${wrong.optInt(q.id)} lần" else "", 13f, muted))
            c.addView(space(4)); c.addView(tv(q.question, 16f, ink, true)); c.addView(space(6))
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
        questionListScreen("❌ Sổ câu sai", "Câu làm đúng khi luyện lại sẽ tự rời khỏi sổ",
            qs, "🎉 Sổ câu sai đang trống. Làm bài luyện/thi thử, câu sai sẽ tự vào đây để ôn lại.")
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
                c3.addView(btn("✏️ Luyện ${t.name}", false) { startPractice(t) })
            }
            root.addView(c3)
        }
        // lịch sử
        val c4 = card(); c4.addView(tv("🗂 Lịch sử bài làm (mới nhất trước)", 17f, navy, true)); c4.addView(space(6))
        if (attempts.length() == 0) c4.addView(tv("Chưa có lượt bài nào."))
        val kindName = mapOf("luyen" to "Luyện chuyên đề", "test-nhanh" to "Test nhanh",
            "thi-thu" to "Thi thử", "lam-lai" to "Làm lại câu sai")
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
        o.put("app", "QuangDevOnThi10"); o.put("version", "0.1"); o.put("source", "android")
        o.put("exported_at", isoTime(System.currentTimeMillis()))
        val st = JSONObject()
        st.put("id", "android"); st.put("name", studentName.ifBlank { "Học sinh (điện thoại)" })
        st.put("exam_date", ""); st.put("target_score", 0.0); st.put("daily_goal_min", 0)
        st.put("reminder_at", ""); st.put("created_at", isoTime(System.currentTimeMillis()))
        o.put("students", JSONArray().put(st))
        o.put("attempts", attempts)
        val wb = JSONArray()
        for (id in wrong.keys()) {
            val q = questions.firstOrNull { it.id == id }
            val e = JSONObject()
            e.put("question_id", id); e.put("subject", q?.subject ?: ""); e.put("topic", q?.topic ?: "")
            e.put("level", q?.level ?: ""); e.put("wrong_count", wrong.optInt(id))
            e.put("last_wrong", isoTime(System.currentTimeMillis()))
            wb.put(e)
        }
        o.put("wrong_book", JSONObject().put("android", wb))
        o.put("marked", JSONObject().put("android", JSONArray(marked.toList())))
        o.put("topic_stats", topicStats)
        o.put("student_name", studentName)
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
            }
        }
        var addedMarked = 0
        val mkObj = o.optJSONObject("marked")
        if (mkObj != null) for (sid in mkObj.keys()) {
            val arr = mkObj.optJSONArray(sid) ?: continue
            for (i in 0 until arr.length()) if (marked.add(arr.optString(i))) addedMarked++
        }
        val name = o.optString("student_name")
        if (studentName.isBlank() && name.isNotBlank()) studentName = name
        saveProgress()
        return "Đã nhập: +$addedAttempts lượt bài, sổ câu sai cập nhật $addedWrong câu, +$addedMarked câu đánh dấu."
    }

    private val reqCreateDoc = 101
    private val reqOpenDoc = 102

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
        c3.addView(tv("ℹ️ Giới hạn đồng bộ v0.1", 16f, navy, true)); c3.addView(space(4))
        c3.addView(tv("• Đồng bộ thủ công bằng file/chuỗi JSON (chưa tự động qua mạng/tài khoản).\n" +
            "• File xuất dùng đúng schema dữ liệu của bản Windows (students/attempts/wrong_book/marked). " +
            "Nếu bản Windows chưa có nút nhập, file vẫn lưu trữ/xem được và nhập ngược vào điện thoại luôn hoạt động.\n" +
            "• Gộp dữ liệu theo mã lượt bài: nhập lại cùng một file nhiều lần không bị nhân đôi."))
        root.addView(c3)
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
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
}
