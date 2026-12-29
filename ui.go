package main

// Giao diện web tiếng Việt, responsive máy tính + điện thoại, tông navy.
// Logo Thơm AI ở /icon.png (lấy từ QuangDev Kids).

const appHTML = `<!DOCTYPE html>
<html lang="vi"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>QuangDev Ôn Thi 10</title>
<link rel="manifest" href="/manifest.json"><link rel="icon" href="/icon.png">
<style>
:root{--navy:#0b1f4b;--navy2:#14306e;--blue:#2563eb;--sky:#e8eefc;--ink:#16213c;--mut:#5b6b8c;--ok:#15803d;--bad:#dc2626;--warn:#d97706;--card:#fff;--line:#d7e0f2}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#eef2fb;color:var(--ink)}
header{background:linear-gradient(135deg,var(--navy),var(--navy2));color:#fff;padding:10px 14px;display:flex;align-items:center;gap:12px;flex-wrap:wrap;position:sticky;top:0;z-index:20}
header img{width:46px;height:46px;border-radius:50%;object-fit:cover;border:2px solid #fff}
header h1{font-size:19px;margin:0}header .sub{font-size:12px;opacity:.85}
header .sp{flex:1}
nav{display:flex;gap:6px;flex-wrap:wrap;background:var(--navy);padding:0 12px 10px;position:sticky;top:66px;z-index:19}
nav button{background:rgba(255,255,255,.12);color:#fff;border:0;padding:8px 13px;border-radius:20px;cursor:pointer;font-size:14px}
nav button.on{background:#fff;color:var(--navy);font-weight:700}
main{max-width:1080px;margin:0 auto;padding:14px}
.card{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:16px;margin-bottom:14px;box-shadow:0 1px 4px rgba(11,31,75,.06)}
.card h2{margin:0 0 10px;font-size:17px;color:var(--navy)}.card h3{margin:14px 0 6px;font-size:15px;color:var(--navy2)}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(230px,1fr));gap:12px}
button.btn{background:var(--blue);color:#fff;border:0;padding:10px 16px;border-radius:10px;cursor:pointer;font-size:14px;font-weight:600}
button.btn.ghost{background:var(--sky);color:var(--navy)}button.btn.danger{background:var(--bad)}button.btn.ok{background:var(--ok)}
button.btn:disabled{opacity:.5;cursor:default}
input,select,textarea{padding:9px 11px;border:1px solid var(--line);border-radius:9px;font-size:14px;width:100%;background:#fff;color:var(--ink)}
label{font-size:13px;color:var(--mut);display:block;margin:8px 0 4px}
.row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}.row>*{flex:1}.row .fix{flex:0 0 auto}
.badge{display:inline-block;background:var(--sky);color:var(--navy);border-radius:12px;padding:2px 10px;font-size:12px;font-weight:600;margin:2px}
.badge.ok{background:#dcfce7;color:var(--ok)}.badge.bad{background:#fee2e2;color:var(--bad)}.badge.warn{background:#fef3c7;color:var(--warn)}
.mut{color:var(--mut);font-size:13px}.big{font-size:30px;font-weight:800;color:var(--navy)}
.bar{height:14px;background:var(--sky);border-radius:8px;overflow:hidden;margin:4px 0 10px}
.bar>i{display:block;height:100%;background:linear-gradient(90deg,var(--blue),#38bdf8);border-radius:8px}
.bar.weak>i{background:linear-gradient(90deg,#f59e0b,#ef4444)}
.opt{display:block;width:100%;text-align:left;background:#f6f8ff;border:1.5px solid var(--line);border-radius:10px;padding:11px 13px;margin:7px 0;cursor:pointer;font-size:15px;color:var(--ink)}
.opt.sel{border-color:var(--blue);background:var(--sky);font-weight:600}
.opt.right{border-color:var(--ok);background:#dcfce7}.opt.wrong{border-color:var(--bad);background:#fee2e2}
.qnav{display:flex;flex-wrap:wrap;gap:6px;margin:10px 0}
.qnav button{width:38px;height:38px;border-radius:9px;border:1.5px solid var(--line);background:#fff;cursor:pointer;font-weight:600}
.qnav button.done{background:var(--sky);border-color:var(--blue)}
.qnav button.cur{outline:2px solid var(--navy)}
.qnav button.marked{background:#fef3c7;border-color:var(--warn)}
table{width:100%;border-collapse:collapse;font-size:14px}th,td{padding:8px;border-bottom:1px solid var(--line);text-align:left}
.notice{background:#fff7ed;border:1px solid #fed7aa;border-radius:12px;padding:12px 14px;margin-bottom:14px}
.notice.blue{background:var(--sky);border-color:var(--line)}
pre{white-space:pre-wrap;background:#f6f8ff;border-radius:10px;padding:12px;font-size:14px}
.passage{background:#fffbeb;border:1px solid #fde68a;border-left:4px solid var(--warn);border-radius:10px;padding:12px 14px;margin:10px 0;white-space:pre-wrap;line-height:1.55}
.itemrow{display:flex;gap:8px;align-items:center;background:#f6f8ff;border:1.5px solid var(--line);border-radius:10px;padding:9px 12px;margin:7px 0;flex-wrap:wrap}
.itemrow .grow{flex:1;min-width:180px}
.itemrow select{width:auto;max-width:100%;flex:1;min-width:160px}
.dsbtn{width:auto;padding:7px 14px}
.rubric{background:var(--sky);border-radius:10px;padding:10px 14px;margin:10px 0}
.rubric ul{margin:4px 0;padding-left:18px}
.blankrow{display:flex;gap:8px;align-items:center;margin:7px 0}.blankrow input{flex:1}
.hidden{display:none!important}
.timer{font-size:22px;font-weight:800;color:var(--navy)}.timer.low{color:var(--bad)}
.guide-body{line-height:1.7}.guide-body h3{margin-top:18px}.guide-body blockquote{background:#fff7e0;border-left:4px solid #f5b301;margin:10px 0;padding:8px 14px}
.guide-body code{background:var(--sky);padding:1px 5px;border-radius:5px}
.toc-item{display:block;width:100%;text-align:left;background:#fff;border:1px solid var(--line);border-radius:10px;padding:10px 12px;margin:6px 0;cursor:pointer;font-size:15px}
.toc-item:hover{border-color:var(--blue)}.read-mark{color:var(--ok);font-weight:700}
#tourOverlay{position:fixed;inset:0;background:rgba(11,31,75,.72);z-index:60;display:flex;align-items:center;justify-content:center;padding:16px}
#tourBox{background:#fff;border-radius:16px;max-width:520px;width:100%;padding:22px;line-height:1.65}
#tourBox h2{color:var(--navy);margin-top:0}
@media(max-width:640px){nav{top:62px}header h1{font-size:16px}.big{font-size:24px}main{padding:10px}}
</style></head><body>
<header>
<img src="/icon.png" alt="Thơm AI">
<div><h1>QuangDev Ôn Thi 10</h1><div class="sub">Ôn thi vào lớp 10 · Toán · Ngữ văn · Tiếng Anh · trợ lý Thơm AI</div></div>
<div class="sp"></div>
<select id="studentSel" style="width:auto;max-width:200px" onchange="pickStudent(this.value)"></select>
<button class="btn ghost fix" title="Hướng dẫn cho màn hình này" onclick="helpHere()">❓ Trợ giúp</button>
<button class="btn ghost fix" id="adminBtn" onclick="adminToggle()">Quản trị</button>
<button class="btn danger fix" onclick="shutdownApp()">Thoát hẳn</button>
</header>
<nav id="tabs"></nav>
<main>
<div id="banner"></div>
<section id="tab-home"></section>
<section id="tab-knowledge" class="hidden"></section>
<section id="tab-practice" class="hidden"></section>
<section id="tab-exam" class="hidden"></section>
<section id="tab-flash" class="hidden"></section>
<section id="tab-listen" class="hidden"></section>
<section id="tab-essay" class="hidden"></section>
<section id="tab-speak" class="hidden"></section>
<section id="tab-print" class="hidden"></section>
<section id="tab-bank" class="hidden"></section>
<section id="tab-specialist" class="hidden"></section>
<section id="tab-roadmap" class="hidden"></section>
<section id="tab-progress" class="hidden"></section>
<section id="tab-wrong" class="hidden"></section>
<section id="tab-ai" class="hidden"></section>
<section id="tab-parent" class="hidden"></section>
<section id="tab-class" class="hidden"></section>
<section id="tab-arena" class="hidden"></section>
<section id="tab-license" class="hidden"></section>
<section id="tab-v09" class="hidden"></section>
<section id="tab-guide" class="hidden"></section>
<section id="tab-admin" class="hidden"></section>
<div id="runner"></div>
</main>
<script>
var token=localStorage.getItem('qdot-token')||'';
var studentId=localStorage.getItem('qdot-student')||'';
var boot=null, progress=null, session=null, timerInt=null;
var TABS=[['home','Trang chủ'],['knowledge','Kiến thức'],['practice','Luyện tập'],['exam','Thi thử'],['flash','Flashcard'],['listen','Nghe Anh'],['essay','Chấm văn AI'],['speak','Luyện nói Anh'],['print','In ấn'],['bank','Kho đề'],['specialist','🎓 Đề chuyên'],['roadmap','Lộ trình'],['progress','Tiến độ'],['wrong','Sổ tay câu sai'],['class','Lớp học'],['arena','Phòng thi & Thi đấu'],['parent','Phụ huynh'],['ai','Trợ lý AI'],['license','Bản quyền'],['v09','🚀 Nâng cấp v0.9'],['guide','📖 Hướng dẫn'],['admin','Quản trị']];
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function api(path,opt){opt=opt||{};opt.headers=Object.assign({'Content-Type':'application/json'},opt.headers||{});
 if(token)opt.headers['X-Token']=token;
 return fetch(path,opt).then(function(r){return r.json().then(function(j){if(!r.ok)throw new Error(j.error||('Lỗi '+r.status));return j})})}
function post(path,body){return api(path,{method:'POST',body:JSON.stringify(body||{})})}
function fmtMoney(n){return Number(n||0).toLocaleString('vi-VN')+' đ'}
function subjectName(s){if(s==='tat-ca'||s==='hon-hop')return 'Tổng hợp 3 môn';return (boot&&boot.subjects[s])||s}
function levelName(s){return (boot&&boot.levels[s])||s}
function typeName(s){return (boot&&boot.types&&boot.types[s])||s}
function isMCType(t){return ['trac-nghiem','doc-hieu','phat-am','trong-am'].indexOf(t)>=0}
function isEssayType(t){return t==='tu-luan'||t==='viet-doan'}
function passageHTML(q){return q.passage?'<div class="passage">'+esc(q.passage)+'</div>':''}
function rubricHTML(q){return (q.rubric&&q.rubric.length)?
 '<div class="rubric"><b>Tiêu chí tự chấm:</b><ul>'+q.rubric.map(function(r){return '<li>'+esc(r)+'</li>'}).join('')+'</ul></div>':''}
/* Hiển thị đáp án/bài làm dạng mới cho dễ đọc (dữ liệu gốc vẫn giữ nguyên) */
function formatAnswer(q,val){
 if(val==null||val==='')return '(bỏ trống)';
 val=String(val);
 if(isMCType(q.type)){
  var idx=/^[A-Za-z]$/.test(val.trim())?val.trim().toUpperCase().charCodeAt(0)-65:parseInt(val,10);
  if(q.options&&idx>=0&&idx<q.options.length)return 'ABCD'.charAt(idx)+'. '+q.options[idx].replace(/^[A-D][.)]\s*/,'');
  return val;
 }
 if(q.type==='dung-sai'){
  return val.replace(/[^DSds-]/g,'').split('').map(function(c,i){
   return (i+1)+'. '+(c.toUpperCase()==='D'?'Đúng':(c.toUpperCase()==='S'?'Sai':'—'))}).join(' · ');
 }
 if(q.type==='ghep-noi'){
  return val.split(',').map(function(v,i){
   var n=parseInt(v,10),left=(q.items&&q.items[i])||('Ý '+(i+1));
   var right=(q.options&&n>=0&&n<q.options.length)?q.options[n]:'—';
   return left+' → '+right}).join(' · ');
 }
 if(q.type==='sap-xep'){
  var els=(q.items&&q.items.length)?q.items:(q.options||[]);
  return val.split(',').map(function(v){var n=parseInt(v,10);
   return (n>=0&&n<els.length)?els[n]:'—'}).join(' → ');
 }
 if(q.type==='dien-khuyet')return val.split(';;').map(function(p){return p.trim()||'—'}).join(' | ');
 return val;
}
var currentTab='home';
function showTab(id){currentTab=id;if(typeof arenaPoll!=='undefined'&&arenaPoll){clearInterval(arenaPoll);arenaPoll=null}
 TABS.forEach(function(t){document.getElementById('tab-'+t[0]).classList.toggle('hidden',t[0]!==id)});
 document.querySelectorAll('#tabs button').forEach(function(b){b.classList.toggle('on',b.dataset.tab===id)});
 document.getElementById('runner').innerHTML='';
 if(id==='home')renderHome(); if(id==='knowledge')renderKnowledge();
 if(id==='practice')renderPractice(); if(id==='exam')renderExamHome();
 if(id==='flash')renderFlash(); if(id==='listen')renderListen();
 if(id==='essay')renderEssay(); if(id==='speak')renderSpeak();
 if(id==='print')renderPrint(); if(id==='bank')renderBank();
 if(id==='specialist')renderSpecialist();
 if(id==='roadmap')renderRoadmap();
 if(id==='parent')renderParent();
 if(id==='class')renderClass();
 if(id==='arena')renderArena();
 if(id==='progress'||id==='wrong')loadProgress(id);
 if(id==='v09')renderV09();
 if(id==='guide')renderGuide();
 if(id==='ai')renderAI(); if(id==='license')renderLicense(); if(id==='admin')renderAdmin();
 window.scrollTo(0,0);
}
function buildTabs(){document.getElementById('tabs').innerHTML=TABS.map(function(t){
 return '<button data-tab="'+t[0]+'" onclick="showTab(\''+t[0]+'\')">'+t[1]+'</button>'}).join('')}
function curStudent(){if(!boot)return null;for(var i=0;i<boot.students.length;i++)if(boot.students[i].id===studentId)return boot.students[i];return null}
function pickStudent(id){studentId=id;localStorage.setItem('qdot-student',id);showTab('home')}
function refreshStudents(){
 var sel=document.getElementById('studentSel');
 sel.innerHTML='<option value="">— Chọn học sinh —</option>'+boot.students.map(function(s){
  return '<option value="'+s.id+'"'+(s.id===studentId?' selected':'')+'>'+esc(s.name)+'</option>'}).join('');
 if(!curStudent()&&boot.students.length){studentId=boot.students[0].id;localStorage.setItem('qdot-student',studentId);sel.value=studentId}
}
function banner(){
 var lic=boot.license,h='';
 if(lic.state==='grace'||lic.state==='locked'||lic.state==='revoked'||lic.state==='wrong-machine')
  h+='<div class="notice"><b>Bản quyền:</b> '+esc(lic.message)+' <button class="btn ghost" onclick="showTab(\'license\')">Mở mục Bản quyền</button></div>';
 else if(lic.state==='trial')h+='<div class="notice blue">'+esc(lic.message)+' Tính năng quản lý khóa sau khi hết hạn + 5 ngày ân hạn; xem kiến thức và làm bài cơ bản vẫn dùng được.</div>';
 if(boot.is_default_password)h+='<div class="notice blue">Đang dùng mật khẩu quản trị mặc định của bản DEV. Quản trị viên nên đổi mật khẩu trong mục Quản trị.</div>';
 document.getElementById('banner').innerHTML=h;
}
function loadBoot(){return api('/api/bootstrap').then(function(b){boot=b;refreshStudents();banner()})}

/* ---------- Trang chủ ---------- */
function renderHome(){
 var st=curStudent(),el=document.getElementById('tab-home');
 var counts=boot.question_counts;
 var cards=['toan','van','anh'].map(function(s){
  return '<div class="card"><h2>'+subjectName(s)+'</h2><div class="big">'+(counts[s]||0)+' câu</div>'+
  '<p class="mut">'+boot.topics.filter(function(t){return t.subject===s}).length+' chuyên đề</p>'+
  '<div class="row"><button class="btn" onclick="quickTest(\''+s+'\')">Test nhanh 15 phút</button>'+
  '<button class="btn ghost" onclick="startExam(\''+s+'\')">Thi thử</button></div></div>'}).join('');
 var stu='';
 if(!st){
  stu='<div class="card"><h2>Tạo hồ sơ học sinh</h2><p class="mut">Học sinh dùng không cần mật khẩu — chỉ chọn tên. Tạo hồ sơ để lưu điểm, sổ tay câu sai và kế hoạch ôn.</p>'+
  '<label>Tên học sinh</label><input id="newName" placeholder="Ví dụ: Minh Anh">'+
  '<div class="row"><div><label>Ngày thi</label><input id="newExam" type="date"></div>'+
  '<div><label>Mục tiêu điểm/môn</label><input id="newTarget" type="number" step="0.25" min="0" max="10" value="8"></div></div>'+
  '<p><button class="btn" onclick="createStudent()">Tạo hồ sơ và bắt đầu</button></p></div>';
 }else{
  stu='<div class="card"><h2>Xin chào '+esc(st.name)+'!</h2><div id="homeProgress" class="mut">Đang tải tiến độ…</div>'+
  '<div class="row"><button class="btn" onclick="showTab(\'practice\')">Luyện theo chuyên đề</button>'+
  '<button class="btn ghost" onclick="showTab(\'progress\')">Xem tiến độ & kế hoạch</button>'+
  '<button class="btn ghost" onclick="onDueWrong()">Ôn câu sai đến hạn hôm nay</button>'+
  '<button class="btn ghost" onclick="redoWrong()">Làm lại câu sai</button>'+
  '<button class="btn ghost" onclick="showTab(\'flash\')">Flashcard</button>'+
  '<button class="btn ghost" onclick="showTab(\'listen\')">Nghe tiếng Anh</button>'+
  '<button class="btn ghost" onclick="showTab(\'bank\')">Kho đề tỉnh/năm</button>'+
  '<button class="btn" onclick="showTab(\'specialist\')">🎓 Đề chuyên nâng cao (180 đề)</button>'+
  '<button class="btn ghost" onclick="showTab(\'print\')">In phiếu bài tập</button>'+
  '<button class="btn ghost" onclick="showTab(\'roadmap\')">Lộ trình cá nhân</button>'+
  '<button class="btn ghost" onclick="showTab(\'class\')">Lớp học / bài giao</button></div></div>';
 }
 el.innerHTML=stu+'<div class="grid">'+cards+'</div>'+
 '<div class="card"><h2>Kế hoạch ôn hôm nay</h2><div id="homePlan" class="mut">'+(st?'Đang tải…':'Tạo hồ sơ học sinh để có kế hoạch ôn theo ngày đến ngày thi.')+'</div></div>';
 if(st)loadProgressData().then(function(p){
  var hp=document.getElementById('homeProgress');if(!hp)return;
  hp.innerHTML='Đã làm <b>'+p.attempts_count+' bài</b> · điểm trung bình <b>'+p.avg_score+'/10</b> · sổ tay còn <b>'+p.wrong_book.length+' câu sai</b>'+
   ' · <b>'+(p.wrong_due_count||0)+' câu đến hạn ôn hôm nay</b>'+
   (p.days_left>=0?' · còn <b>'+p.days_left+' ngày</b> đến ngày thi':'')+
   (p.reminder_due?'<div class="notice" style="margin-top:10px">Đến giờ học rồi mà hôm nay chưa làm bài nào. Làm một test nhanh 15 phút nhé!</div>':'');
  var pl=document.getElementById('homePlan');
  if(p.plan&&p.plan.length)pl.innerHTML='<b>'+esc(p.plan[0].weekday)+' '+esc(p.plan[0].date)+'</b><ul>'+p.plan[0].tasks.map(function(t){return '<li>'+esc(t)+'</li>'}).join('')+'</ul>';
  else pl.innerHTML='Chưa đặt ngày thi. Vào Tiến độ → Hồ sơ để đặt ngày thi, app sẽ xếp kế hoạch từng ngày.';
 });
}
function createStudent(){
 var name=document.getElementById('newName').value.trim();
 if(!name){alert('Nhập tên học sinh trước nhé');return}
 post('/api/student',{name:name,exam_date:document.getElementById('newExam').value,
  target_score:parseFloat(document.getElementById('newTarget').value)||0,daily_goal_min:60,reminder_at:'19:30'})
 .then(function(s){studentId=s.id;localStorage.setItem('qdot-student',s.id);return loadBoot()})
 .then(function(){showTab('home')}).catch(function(e){alert(e.message)});
}
function needStudent(){if(!curStudent()){alert('Chọn hoặc tạo hồ sơ học sinh ở Trang chủ trước nhé');showTab('home');return true}return false}

/* ---------- Kiến thức ---------- */
function renderKnowledge(){
 var el=document.getElementById('tab-knowledge');
 el.innerHTML='<div class="card"><h2>Kiến thức theo chuyên đề</h2>'+
 '<div class="row"><select id="kSubject" onchange="loadTopics()"><option value="">Cả 3 môn</option>'+
 '<option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select>'+
 '<input id="kSearch" placeholder="Tìm chuyên đề, công thức…" oninput="loadTopics()"></div><div id="kList" style="margin-top:12px"></div></div>';
 loadTopics();
}
function loadTopics(){
 var s=document.getElementById('kSubject').value,q=document.getElementById('kSearch').value;
 api('/api/topics?subject='+encodeURIComponent(s)+'&q='+encodeURIComponent(q)).then(function(r){
  document.getElementById('kList').innerHTML=(r.topics||[]).map(function(x){var t=x.topic;
   return '<div class="card"><span class="badge">'+subjectName(t.subject)+'</span><span class="badge ok">'+x.questions+' câu</span>'+
   '<h2 style="margin-top:6px">'+esc(t.name)+'</h2><p>'+esc(t.theory)+'</p>'+
   (t.formulas&&t.formulas.length?'<h3>Công thức / kiến thức cốt lõi</h3><ul>'+t.formulas.map(function(f){return '<li>'+esc(f)+'</li>'}).join('')+'</ul>':'')+
   (t.example&&t.example.q?'<h3>Ví dụ</h3><p><b>Đề:</b> '+esc(t.example.q)+'</p><p><b>Lời giải:</b> '+esc(t.example.a)+'</p>':'')+
   (t.errors&&t.errors.length?'<h3>Lỗi hay mắc</h3><ul>'+t.errors.map(function(f){return '<li>'+esc(f)+'</li>'}).join('')+'</ul>':'')+
   (t.tips&&t.tips.length?'<h3>Mẹo làm bài</h3><ul>'+t.tips.map(function(f){return '<li>'+esc(f)+'</li>'}).join('')+'</ul>':'')+
   '<button class="btn" onclick="practiceTopic(\''+t.subject+'\',\''+t.id+'\')">Luyện chuyên đề này</button></div>'}).join('')
   ||'<p class="mut">Không tìm thấy chuyên đề phù hợp.</p>';
 }).catch(function(e){alert(e.message)});
}

/* ---------- Luyện tập / thi ---------- */
function topicOptions(subject,selId){
 return '<option value="">Tất cả chuyên đề</option>'+boot.topics.filter(function(t){return !subject||t.subject===subject})
 .map(function(t){return '<option value="'+t.id+'">'+subjectName(t.subject)+' — '+esc(t.name)+' ('+t.questions+' câu)</option>'}).join('');
}
function renderPractice(){
 document.getElementById('tab-practice').innerHTML=
 '<div class="card"><h2>Luyện theo chuyên đề + mức độ</h2><p class="mut">Chấm ngay từng câu kèm giải thích. Câu sai tự vào sổ tay.</p>'+
 '<label>Môn</label><select id="pSubject" onchange="document.getElementById(\'pTopic\').innerHTML=topicOptions(this.value)">'+
 '<option value="">Cả 3 môn</option><option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select>'+
 '<label>Chuyên đề</label><select id="pTopic">'+topicOptions('')+'</select>'+
 '<div class="row"><div><label>Mức độ</label><select id="pLevel"><option value="">Trộn mức độ</option>'+
 '<option value="nhan-biet">Nhận biết</option><option value="thong-hieu">Thông hiểu</option>'+
 '<option value="van-dung">Vận dụng</option><option value="van-dung-cao">Vận dụng cao</option></select></div>'+
 '<div><label>Thứ tự câu</label><select id="pOrder"><option value="">Trộn ngẫu nhiên</option>'+
 '<option value="tang-dan">Tăng dần độ khó (nhận biết → vận dụng cao)</option></select></div>'+
 '<div><label>Số câu</label><select id="pCount"><option>5</option><option selected>10</option><option>15</option><option>20</option></select></div></div>'+
 '<p><button class="btn" onclick="startPractice()">Bắt đầu luyện</button> '+
 '<button class="btn ghost" onclick="onDueWrong()">Ôn câu sai đến hạn hôm nay</button> '+
 '<button class="btn ghost" onclick="redoWrong()">Làm lại câu sai</button> '+
 '<button class="btn ghost" onclick="redoMarked()">Luyện câu đã đánh dấu khó</button></p>'+
 '<h3>Đề hỗn hợp liên chuyên đề (20 câu · 30 phút)</h3><div class="row">'+
 '<button class="btn ghost" onclick="startMixed(\'toan\')">Hỗn hợp Toán</button>'+
 '<button class="btn ghost" onclick="startMixed(\'van\')">Hỗn hợp Văn</button>'+
 '<button class="btn ghost" onclick="startMixed(\'anh\')">Hỗn hợp Anh</button>'+
 '<button class="btn ghost" onclick="startMixedAll()">Tổng hợp 3 môn (30 câu · 45 phút)</button></div></div>';
}
function practiceTopic(subject,topic){if(needStudent())return;
 startSession({kind:'luyen',subject:subject,topic:topic,count:10})}
function startPractice(){if(needStudent())return;
 startSession({kind:'luyen',subject:document.getElementById('pSubject').value,
 topic:document.getElementById('pTopic').value,level:document.getElementById('pLevel').value,
 order:document.getElementById('pOrder').value,
 count:parseInt(document.getElementById('pCount').value)})}
function quickTest(s){if(needStudent())return;startSession({kind:'test-nhanh',subject:s})}
function startExam(s){if(needStudent())return;
 var sel=document.getElementById('examStructure');
 startSession({kind:'thi-thu',subject:s,structure:sel?sel.value:'chung'})}
function startMixed(s){if(needStudent())return;startSession({kind:'hon-hop',subject:s})}
function startMixedAll(){if(needStudent())return;startSession({kind:'hon-hop',subject:'tat-ca'})}
function onDueWrong(){if(needStudent())return;startSession({kind:'on-cau-sai',student_id:studentId})}
function redoWrong(){if(needStudent())return;startSession({kind:'lam-lai',student_id:studentId})}
function redoMarked(){if(needStudent())return;
 loadProgressData().then(function(p){
  if(!p.marked.length){alert('Chưa có câu nào được đánh dấu khó');return}
  startSession({kind:'lam-lai',student_id:studentId,question_ids:p.marked.map(function(q){return q.id})});
 })}
function renderExamHome(){
 var structs=(boot&&boot.exam_structures)||[{id:'chung',name:'Cấu trúc chung',note:'',subjects:{}}];
 var cur=window._examStructure||'chung';
 var opts=structs.map(function(s){
  return '<option value="'+s.id+'"'+(s.id===cur?' selected':'')+'>'+esc(s.name)+'</option>'}).join('');
 document.getElementById('tab-exam').innerHTML='<div class="card"><h2>Thi thử bấm giờ như thật</h2>'+
 '<p class="mut">Đề trộn chuyên đề và mức độ (nhận biết → vận dụng cao), gồm nhiều dạng câu: trắc nghiệm, đúng/sai, ghép nối, điền khuyết, đọc hiểu… Nộp bài chấm thang 10, xem lại đáp án và lời giải. Hết giờ tự nộp.</p>'+
 '<label>Cấu trúc đề tỉnh/thành</label><select id="examStructure" onchange="window._examStructure=this.value;renderExamHome()">'+opts+'</select>'+
 '<div id="examStructInfo"></div>'+
 '<h3>Test nhanh 15 phút</h3><div class="row">'+
 '<button class="btn ghost" onclick="quickTest(\'toan\')">Toán 15 phút</button>'+
 '<button class="btn ghost" onclick="quickTest(\'van\')">Văn 15 phút</button>'+
 '<button class="btn ghost" onclick="quickTest(\'anh\')">Anh 15 phút</button></div>'+
 '<h3>Đề hỗn hợp liên chuyên đề (20 câu · 30 phút)</h3><div class="row">'+
 '<button class="btn ghost" onclick="startMixed(\'toan\')">Hỗn hợp Toán</button>'+
 '<button class="btn ghost" onclick="startMixed(\'van\')">Hỗn hợp Văn</button>'+
 '<button class="btn ghost" onclick="startMixed(\'anh\')">Hỗn hợp Anh</button>'+
 '<button class="btn ghost" onclick="startMixedAll()">Tổng hợp 3 môn (30 câu · 45 phút)</button></div></div>';
 renderExamStructInfo();
}
function renderExamStructInfo(){
 var structs=(boot&&boot.exam_structures)||[];
 var cur=window._examStructure||'chung',st=null;
 structs.forEach(function(s){if(s.id===cur)st=s});
 if(!st&&structs.length)st=structs[0];
 var box=document.getElementById('examStructInfo');if(!box||!st)return;
 var cards=['toan','van','anh'].map(function(s){
  var spec=(st.subjects&&st.subjects[s])||{};
  return '<div class="card"><h3>'+subjectName(s)+' — '+(spec.minutes||'')+' phút</h3>'+
  '<p class="mut">'+esc(spec.description||'')+'</p>'+
  '<button class="btn" onclick="startExam(\''+s+'\')">Vào thi '+subjectName(s)+'</button></div>'}).join('');
 box.innerHTML='<div class="notice blue" style="margin-top:10px"><b>'+esc(st.name)+':</b> '+
 esc(st.note||'Cấu trúc tham khảo, có thể thay đổi theo năm.')+'</div><div class="grid">'+cards+'</div>';
}
function startSession(body){
 body.student_id=studentId;
 post('/api/session/start',body).then(function(s){
  session={kind:s.kind,subject:s.subject,topic:s.topic,title:s.title,minutes:s.minutes,
   questions:s.questions,answers:{},self:{},checked:{},cur:0,startedAt:new Date(),deadline:null,
   assignment_id:s.assignment_id||'',assignment_code:s.assignment_code||'',class_id:s.class_id||''};
  if(s.minutes>0)session.deadline=Date.now()+s.minutes*60000;
  TABS.forEach(function(t){document.getElementById('tab-'+t[0]).classList.add('hidden')});
  renderRunner();startTimer();
 }).catch(function(e){alert(e.message)});
}
function startTimer(){
 clearInterval(timerInt);
 if(!session||!session.deadline)return;
 timerInt=setInterval(function(){
  var left=Math.max(0,Math.round((session.deadline-Date.now())/1000));
  var el=document.getElementById('timer');
  if(el){el.textContent=Math.floor(left/60)+':'+('0'+(left%60)).slice(-2);el.classList.toggle('low',left<300)}
  if(left<=0){clearInterval(timerInt);alert('Hết giờ! App tự nộp bài.');submitSession(true)}
 },500);
}
function renderRunner(){
 var s=session,q=s.questions[s.cur];
 var done=Object.keys(s.answers).filter(function(k){return s.answers[k]!==''&&s.answers[k]!=null}).length;
 var nav=s.questions.map(function(x,i){
  var cls=(i===s.cur?'cur ':'')+(s.answers[x.id]!=null&&s.answers[x.id]!==''?'done ':'')+(s.marked&&s.marked[x.id]?'marked':'');
  return '<button class="'+cls+'" onclick="gotoQ('+i+')">'+(i+1)+'</button>'}).join('');
 var body='';
 if(isMCType(q.type)){
  body=q.options.map(function(o,i){
   var cls='opt'+(String(s.answers[q.id])===String(i)?' sel':'');
   var chk=s.checked[q.id];
   if(chk){var ansIdx='ABCDEFGH'.indexOf(String(chk.answer).trim().toUpperCase());
     if(i===ansIdx)cls+=' right';else if(String(s.answers[q.id])===String(i))cls+=' wrong'}
   return '<button class="'+cls+'" onclick="answerMC('+i+')">'+esc(o)+'</button>'}).join('');
 }else if(q.type==='dung-sai'){
  var ds=String(s.answers[q.id]||'').split('');
  body='<p class="mut">Chọn Đúng hoặc Sai cho từng ý:</p>'+(q.items||[]).map(function(it,i){
   return '<div class="itemrow"><div class="grow"><b>'+(i+1)+'.</b> '+esc(it)+'</div>'+
   '<button class="btn dsbtn '+(ds[i]==='D'?'':'ghost')+'" onclick="answerDS('+i+',\'D\')">Đúng</button>'+
   '<button class="btn dsbtn '+(ds[i]==='S'?'danger':'ghost')+'" onclick="answerDS('+i+',\'S\')">Sai</button></div>'}).join('');
 }else if(q.type==='ghep-noi'){
  var pairs=String(s.answers[q.id]||'').split(',');
  body='<p class="mut">Ghép mỗi ý bên trái với vế phải đúng:</p>'+(q.items||[]).map(function(it,i){
   var opts='<option value="-1">— Chọn vế phải —</option>'+q.options.map(function(o,j){
    return '<option value="'+j+'"'+(String(pairs[i])===String(j)?' selected':'')+'>'+esc(o)+'</option>'}).join('');
   return '<div class="itemrow"><div class="grow"><b>'+(i+1)+'.</b> '+esc(it)+'</div>'+
   '<select onchange="answerPair('+i+',this.value)">'+opts+'</select></div>'}).join('');
 }else if(q.type==='dien-khuyet'){
  var blanks=q.blanks||(q.items?q.items.length:1);
  var vals=String(s.answers[q.id]||'').split(';;');
  body='<p class="mut">Điền vào từng chỗ trống:</p>';
  for(var bi=0;bi<blanks;bi++){
   var label=(q.items&&q.items[bi])?esc(q.items[bi]):('Chỗ trống '+(bi+1));
   body+='<div class="blankrow"><span class="badge fix">'+label+'</span>'+
   '<input placeholder="Nhập đáp án…" value="'+esc(vals[bi]||'')+'" oninput="answerBlank('+bi+',this.value)"></div>';
  }
 }else if(q.type==='sap-xep'){
  var els=(q.items&&q.items.length)?q.items:q.options;
  var order=String(s.answers[q.id]||'').split(',');
  body='<p class="mut">Chọn phần tử cho từng vị trí theo thứ tự đúng:</p>'+els.map(function(el,pos){
   var opts='<option value="-1">— Chọn phần tử —</option>'+els.map(function(e2,j){
    return '<option value="'+j+'"'+(String(order[pos])===String(j)?' selected':'')+'>'+esc(e2)+'</option>'}).join('');
   return '<div class="itemrow"><span class="badge fix">Vị trí '+(pos+1)+'</span>'+
   '<select onchange="answerOrder('+pos+',this.value)">'+opts+'</select></div>'}).join('')+
   '<p class="mut">Các phần tử: '+els.map(esc).join(' · ')+'</p>';
 }else if(isEssayType(q.type)){
  body='<textarea id="essayAns" rows="9" placeholder="Viết bài tại đây…" oninput="answerText(this.value)">'+esc(s.answers[q.id]||'')+'</textarea>'+
  rubricHTML(q)+
  '<label>Tự chấm theo đáp án mẫu'+(q.rubric&&q.rubric.length?' và tiêu chí trên':'')+' (sau khi xem gợi ý ở nút Kiểm tra): <span id="selfVal">'+Math.round((s.self[q.id]||0)*100)+'%</span></label>'+
  '<input type="range" min="0" max="100" step="10" value="'+Math.round((s.self[q.id]||0)*100)+'" oninput="selfGrade(this.value)">';
 }else{ /* dien-dap-an / thuc-te / viet-lai-cau */
  body='<input id="fillAns" placeholder="Nhập đáp án…" value="'+esc(s.answers[q.id]||'')+'" oninput="answerText(this.value)">';
 }
 var chk=s.checked[q.id];
 document.getElementById('runner').innerHTML='<div class="card">'+
 '<div class="row"><div><h2>'+esc(s.title)+'</h2><span class="mut">Đã làm '+done+'/'+s.questions.length+' câu</span></div>'+
 (s.deadline?'<div class="fix timer" id="timer">--:--</div>':'')+'</div>'+
 '<div class="qnav">'+nav+'</div>'+
 '<span class="badge">'+subjectName(q.subject)+'</span><span class="badge">'+esc(q.topic_name)+'</span>'+
 '<span class="badge warn">'+levelName(q.level)+'</span><span class="badge">'+typeName(q.type)+'</span><span class="badge ok">'+q.points+' điểm</span>'+
 '<h3>Câu '+(s.cur+1)+'</h3>'+passageHTML(q)+
 '<p style="font-size:16px;white-space:pre-wrap">'+esc(q.question)+'</p>'+body+
 (chk?'<div class="notice '+(chk.correct?'blue':'')+'"><b>'+
   (chk.correct?'Đúng rồi!':(chk.ratio>0?'Đúng một phần ('+Math.round(chk.ratio*100)+'% điểm câu này).':'Chưa đúng.'))+
   '</b> Đáp án: <b>'+esc(formatAnswer(q,chk.answer))+'</b><br>'+esc(chk.explanation)+'</div>':'')+
 '<div class="row" style="margin-top:12px">'+
 '<button class="btn ghost" onclick="gotoQ('+(s.cur-1)+')" '+(s.cur===0?'disabled':'')+'>← Câu trước</button>'+
 (s.kind==='luyen'||s.kind==='lam-lai'||s.kind==='on-cau-sai'?'<button class="btn" onclick="checkOne()">Kiểm tra + giải thích</button>':'')+
 '<button class="btn ghost" onclick="markHard()">Đánh dấu khó</button>'+
 '<button class="btn ghost" onclick="explainQ()">Thơm AI giải thích</button>'+
 '<button class="btn ghost" onclick="gotoQ('+(s.cur+1)+')" '+(s.cur>=s.questions.length-1?'disabled':'')+'>Câu tiếp →</button></div>'+
 '<div id="explainBox"></div>'+
 '<p style="margin-top:16px"><button class="btn ok" onclick="submitSession(false)">Nộp bài chấm điểm</button> '+
 '<button class="btn ghost" onclick="quitSession()">Thoát bài (không lưu)</button></p></div>';
}
function gotoQ(i){if(i<0||i>=session.questions.length)return;session.cur=i;renderRunner()}
function answerMC(i){var q=session.questions[session.cur];session.answers[q.id]=String(i);renderRunner()}
function answerText(v){var q=session.questions[session.cur];session.answers[q.id]=v}
function answerDS(i,v){var q=session.questions[session.cur];
 var a=String(session.answers[q.id]||'').split('');
 while(a.length<(q.items||[]).length)a.push('-');
 a[i]=v;session.answers[q.id]=a.join('');renderRunner()}
function answerPair(i,v){var q=session.questions[session.cur];
 var a=String(session.answers[q.id]||'').split(',');
 while(a.length<(q.items||[]).length)a.push('-1');
 a[i]=v;session.answers[q.id]=a.join(',');renderRunner()}
function answerOrder(pos,v){var q=session.questions[session.cur];
 var els=(q.items&&q.items.length)?q.items:q.options;
 var a=String(session.answers[q.id]||'').split(',');
 while(a.length<els.length)a.push('-1');
 a[pos]=v;session.answers[q.id]=a.join(',');renderRunner()}
function answerBlank(i,v){var q=session.questions[session.cur];
 var n=q.blanks||(q.items?q.items.length:1);
 var a=String(session.answers[q.id]||'').split(';;');
 while(a.length<n)a.push('');
 a[i]=v;session.answers[q.id]=a.join(';;')}
function selfGrade(v){var q=session.questions[session.cur];session.self[q.id]=v/100;
 var el=document.getElementById('selfVal');if(el)el.textContent=v+'%'}
function checkOne(){
 var q=session.questions[session.cur];
 post('/api/practice/check',{question_id:q.id,given:session.answers[q.id]||'',self_score:session.self[q.id]||0})
 .then(function(r){session.checked[q.id]=r;renderRunner()}).catch(function(e){alert(e.message)});
}
function markHard(){
 var q=session.questions[session.cur];
 post('/api/mark',{student_id:studentId,question_id:q.id}).then(function(r){
  session.marked=session.marked||{};session.marked[q.id]=r.marked;renderRunner();
  alert(r.marked?'Đã đánh dấu câu khó':'Đã bỏ đánh dấu');
 }).catch(function(e){alert(e.message)});
}
function explainQ(){
 var q=session.questions[session.cur];
 post('/api/ai/explain',{question_id:q.id}).then(function(r){
  document.getElementById('explainBox').innerHTML='<div class="notice blue"><b>Thơm AI giải thích (offline):</b><br>'+
  esc(r.explanation)+'<br><b>Đáp án:</b> '+esc(formatAnswer(q,r.answer))+
  (r.theory?'<br><b>Lý thuyết '+esc(r.topic_name)+':</b> '+esc(r.theory):'')+
  (r.tips&&r.tips.length?'<br><b>Mẹo:</b> '+r.tips.map(esc).join(' · '):'')+'</div>';
 }).catch(function(e){alert(e.message)});
}
function quitSession(){if(confirm('Thoát bài này? Bài chưa nộp sẽ không được lưu.')){clearInterval(timerInt);session=null;showTab('home')}}
function submitSession(auto){
 if(!session)return;
 if(!auto&&!confirm('Nộp bài và chấm điểm ngay?'))return;
 clearInterval(timerInt);
 var s=session;
 var answers=s.questions.map(function(q){return {question_id:q.id,given:s.answers[q.id]||'',
  self_score:s.self[q.id]||0,points:q.points}});
 post('/api/session/submit',{student_id:studentId,kind:s.kind,subject:s.subject,topic:s.topic,
  assignment_id:s.assignment_id||'',assignment_code:s.assignment_code||'',class_id:s.class_id||'',
  started_at:s.startedAt.toISOString(),duration_sec:Math.round((Date.now()-s.startedAt.getTime())/1000),answers:answers})
 .then(function(r){session=null;renderResult(r)}).catch(function(e){alert(e.message)});
}
function renderResult(r){
 var a=r.attempt;
 var review=r.review.map(function(x,i){var q=x.question;
  var partial=!x.correct&&x.points>0;
  return '<div class="card"><span class="badge '+(x.correct?'ok':(partial?'warn':'bad'))+'">'+
  (x.correct?'Đúng':(partial?'Đúng một phần':'Sai'))+' · '+x.points+'/'+x.max_points+' điểm</span>'+
  '<span class="badge">'+esc(q.topic_name)+'</span><span class="badge warn">'+levelName(q.level)+'</span>'+
  '<span class="badge">'+typeName(q.type)+'</span>'+
  '<h3>Câu '+(i+1)+'</h3>'+passageHTML(q)+'<p style="white-space:pre-wrap">'+esc(q.question)+'</p>'+
  (q.items&&q.items.length?'<p class="mut">'+q.items.map(function(it,j){return (j+1)+'. '+esc(it)}).join('<br>')+'</p>':'')+
  (q.options&&q.options.length?'<p class="mut">'+q.options.map(esc).join('<br>')+'</p>':'')+
  rubricHTML(q)+
  '<p>Bài làm: <b>'+esc(formatAnswer(q,x.given))+'</b><br>Đáp án: <b>'+esc(formatAnswer(q,x.answer))+'</b></p>'+
  '<p>'+esc(x.explanation)+'</p>'+
  '<button class="btn ghost" onclick="markById(\''+q.id+'\')">Đánh dấu khó</button></div>'}).join('');
 document.getElementById('runner').innerHTML='<div class="card" style="text-align:center">'+
 '<h2>Kết quả</h2><div class="big">'+a.score10+' / 10</div>'+
 '<p>Đúng '+a.correct+'/'+a.total+' câu · sổ tay còn '+r.wrong_left+' câu sai'+
 (r.wrong_due_count!=null?' · '+r.wrong_due_count+' câu đến hạn ôn hôm nay':'')+'</p>'+
 '<div class="row"><button class="btn" onclick="onDueWrong()">Ôn câu sai đến hạn hôm nay</button>'+
 '<button class="btn ghost" onclick="redoWrong()">Làm lại câu sai</button>'+
 '<button class="btn ghost" onclick="showTab(\'progress\')">Xem tiến độ</button>'+
 '<button class="btn ghost" onclick="showTab(\'home\')">Về trang chủ</button></div></div>'+review;
 window.scrollTo(0,0);
}
function markById(id){post('/api/mark',{student_id:studentId,question_id:id})
 .then(function(r){alert(r.marked?'Đã đánh dấu câu khó':'Đã bỏ đánh dấu')}).catch(function(e){alert(e.message)})}

/* ---------- Tiến độ / sổ tay ---------- */
function loadProgressData(){
 return api('/api/progress?student_id='+encodeURIComponent(studentId)).then(function(p){progress=p;return p});
}
function bars(list){
 if(!list||!list.length)return '<p class="mut">Chưa có dữ liệu — làm một bài luyện trước nhé.</p>';
 return list.map(function(b){
  return '<div class="row"><div>'+esc(b.name)+' <span class="mut">('+b.correct+'/'+b.total+' câu đúng)</span></div>'+
  '<div class="fix"><b>'+b.percent+'%</b></div></div>'+
  '<div class="bar'+(b.percent<50?' weak':'')+'"><i style="width:'+Math.min(100,b.percent)+'%"></i></div>'}).join('');
}
function loadProgress(tab){
 if(needStudent())return;
 loadProgressData().then(function(p){
  if(tab==='wrong')renderWrong(p);else renderProgress(p);
 }).catch(function(e){alert(e.message)});
}
function renderProgress(p){
 var st=p.student;
 var hist=p.history.map(function(h){
  return '<tr><td>'+new Date(h.finished_at).toLocaleString('vi-VN')+'</td><td>'+esc(h.kind)+'</td><td>'+
  subjectName(h.subject)+'</td><td><b>'+h.score10+'</b></td><td>'+h.correct+'/'+h.total+'</td></tr>'}).join('');
 var plan=(p.plan||[]).map(function(d){
  return '<tr><td><b>'+esc(d.weekday)+'</b><br>'+esc(d.date)+'</td><td><ul style="margin:0;padding-left:18px">'+
  d.tasks.map(function(t){return '<li>'+esc(t)+'</li>'}).join('')+'</ul></td></tr>'}).join('');
 document.getElementById('tab-progress').innerHTML=
 (p.reminder_due?'<div class="notice">Đến giờ nhắc học ('+esc(st.reminder_at)+') mà hôm nay chưa làm bài nào. Cố lên!</div>':'')+
 '<div class="card"><h2>Tiến độ của '+esc(st.name)+'</h2>'+
 '<div class="row"><div class="card" style="text-align:center"><div class="big">'+p.attempts_count+'</div>bài đã làm</div>'+
 '<div class="card" style="text-align:center"><div class="big">'+p.avg_score+'</div>điểm trung bình /10</div>'+
 '<div class="card" style="text-align:center"><div class="big">'+(p.days_left>=0?p.days_left:'—')+'</div>ngày đến ngày thi</div></div>'+
 '<h3>Huy hiệu</h3>'+p.badges.map(function(b){
  return '<span class="badge '+(b.got?'ok':'')+'" title="'+esc(b.desc)+'">'+(b.got?'★ ':'☆ ')+esc(b.name)+'</span>'}).join('')+'</div>'+
 '<div class="card"><h2>Điểm mạnh / yếu theo môn</h2>'+bars(p.by_subject)+
 '<h3>Theo mức độ</h3>'+bars(p.by_level)+'</div>'+
 '<div class="card"><h2>Theo chuyên đề (yếu nhất trên cùng)</h2>'+bars(p.by_topic)+'</div>'+
 '<div class="card"><h2>Kế hoạch ôn theo ngày</h2>'+
 (plan?'<table>'+plan+'</table>':'<p class="mut">Đặt ngày thi trong hồ sơ bên dưới để app xếp kế hoạch.</p>')+'</div>'+
 '<div class="card"><h2>Lịch sử bài làm</h2>'+(hist?'<table><tr><th>Thời gian</th><th>Loại</th><th>Môn</th><th>Điểm</th><th>Đúng</th></tr>'+hist+'</table>':'<p class="mut">Chưa có bài nào.</p>')+'</div>'+
 '<div class="card"><h2>Hồ sơ học sinh</h2>'+
 '<label>Tên</label><input id="stName" value="'+esc(st.name)+'">'+
 '<div class="row"><div><label>Ngày thi</label><input id="stExam" type="date" value="'+esc(st.exam_date||'')+'"></div>'+
 '<div><label>Mục tiêu điểm/môn</label><input id="stTarget" type="number" step="0.25" value="'+(st.target_score||'')+'"></div>'+
 '<div><label>Mục tiêu phút/ngày</label><input id="stGoal" type="number" value="'+(st.daily_goal_min||60)+'"></div>'+
 '<div><label>Giờ nhắc học trong app</label><input id="stRemind" type="time" value="'+esc(st.reminder_at||'')+'"></div></div>'+
 '<p><button class="btn" onclick="saveStudentProfile()">Lưu hồ sơ</button></p>'+
 '<h3>Sao lưu / khôi phục tiến độ</h3><div class="row">'+
 '<button class="btn ghost" onclick="exportBackup()">Xuất file sao lưu JSON</button>'+
 '<label class="fix" style="margin:0"><span class="btn ghost" style="display:inline-block">Nhập file sao lưu (quản trị)</span>'+
 '<input type="file" accept=".json" class="hidden" onchange="importBackup(this)"></label></div></div>';
}
function saveStudentProfile(){
 post('/api/student',{id:studentId,name:document.getElementById('stName').value,
 exam_date:document.getElementById('stExam').value,target_score:parseFloat(document.getElementById('stTarget').value)||0,
 daily_goal_min:parseInt(document.getElementById('stGoal').value)||60,reminder_at:document.getElementById('stRemind').value})
 .then(function(){return loadBoot()}).then(function(){loadProgress('progress');alert('Đã lưu hồ sơ')})
 .catch(function(e){alert(e.message)});
}
function renderWrong(p){
 var items=p.wrong_book.map(function(x){var q=x.question,e=x.entry;
  var stage=(e.review_stage||0)+1;
  var next=e.next_review?new Date(e.next_review).toLocaleDateString('vi-VN'):'hôm nay';
  return '<div class="card"><span class="badge bad">Sai '+e.wrong_count+' lần</span><span class="badge">'+subjectName(q.subject)+'</span>'+
  '<span class="badge">'+esc(q.topic_name)+'</span><span class="badge warn">'+levelName(q.level)+'</span>'+
  '<span class="badge">'+typeName(q.type)+'</span>'+
  (x.due?'<span class="badge warn">Đến hạn ôn hôm nay · vòng ôn '+stage+'/4</span>'
        :'<span class="badge ok">Ôn lại ngày '+next+' · vòng ôn '+stage+'/4</span>')+
  passageHTML(q)+
  '<p style="white-space:pre-wrap"><b>'+esc(q.question)+'</b></p>'+
  (q.items&&q.items.length?'<p class="mut">'+q.items.map(function(it,j){return (j+1)+'. '+esc(it)}).join('<br>')+'</p>':'')+
  (q.options&&q.options.length?'<p class="mut">'+q.options.map(esc).join('<br>')+'</p>':'')+
  '<p>Đáp án: <b>'+esc(formatAnswer(q,x.answer))+'</b><br>'+esc(x.explanation)+'</p>'+
  '<div class="row"><input placeholder="Ghi chú của em…" value="'+esc(e.note||'')+'" id="note-'+q.id+'">'+
  '<button class="btn ghost fix" onclick="saveNote(\''+q.id+'\')">Lưu ghi chú</button>'+
  '<button class="btn ghost fix" onclick="removeWrong(\''+q.id+'\')">Đã thuộc, bỏ khỏi sổ</button></div></div>'}).join('');
 var marked=p.marked.map(function(q){
  return '<span class="badge warn">'+subjectName(q.subject)+' · '+esc(q.topic_name)+'</span>'}).join('');
 document.getElementById('tab-wrong').innerHTML='<div class="card"><h2>Sổ tay câu sai ('+p.wrong_book.length+' câu)</h2>'+
 '<p class="mut">Ôn tập ngắt quãng: câu sai được hẹn ôn lại sau 1 → 3 → 7 → 7 ngày. Trả lời đúng khi đến hạn sẽ lên vòng ôn tiếp theo, đúng ở vòng cuối thì ra khỏi sổ; trả lời sai sẽ hẹn lại ngày mai.</p>'+
 '<div class="notice blue"><b>Ôn câu sai đến hạn hôm nay: '+(p.wrong_due_count||0)+' câu</b></div>'+
 '<div class="row"><button class="btn" onclick="onDueWrong()">Ôn câu sai đến hạn hôm nay ('+(p.wrong_due_count||0)+')</button>'+
 '<button class="btn ghost" onclick="redoWrong()">Làm lại toàn bộ sổ tay</button>'+
 '<button class="btn ghost" onclick="redoMarked()">Luyện câu khó đã đánh dấu ('+p.marked.length+')</button></div>'+
 (marked?'<p>'+marked+'</p>':'')+'</div>'+(items||'<div class="card">Sổ tay đang sạch. Giỏi lắm!</div>');
}
function saveNote(id){post('/api/wrong/note',{student_id:studentId,question_id:id,note:document.getElementById('note-'+id).value})
 .then(function(){alert('Đã lưu ghi chú')}).catch(function(e){alert(e.message)})}
function removeWrong(id){post('/api/wrong/remove',{student_id:studentId,question_id:id})
 .then(function(){loadProgress('wrong')}).catch(function(e){alert(e.message)})}
function exportBackup(){
 api('/api/backup/export?student_id='+encodeURIComponent(studentId)).then(function(b){
  var blob=new Blob([JSON.stringify(b,null,2)],{type:'application/json'});
  var a=document.createElement('a');a.href=URL.createObjectURL(blob);
  a.download='QuangDevOnThi10-sao-luu-tien-do.json';a.click();
 }).catch(function(e){alert(e.message)});
}
function importBackup(input){
 if(!token){alert('Cần đăng nhập quản trị để nhập sao lưu');showTab('admin');return}
 var f=input.files[0];if(!f)return;
 f.text().then(function(t){
  var data=JSON.parse(t);
  var mode=confirm('Bấm OK để GỘP với dữ liệu hiện tại, Cancel để THAY THẾ toàn bộ tiến độ.')?'merge':'replace';
  return post('/api/backup/import',{mode:mode,data:data});
 }).then(function(r){alert('Đã khôi phục: '+r.students+' học sinh, '+r.attempts+' bài');return loadBoot()})
 .then(function(){showTab('progress')}).catch(function(e){alert(e.message)});
}

/* ---------- Trợ lý AI ---------- */
function renderAI(){
 document.getElementById('tab-ai').innerHTML=
 '<div class="card"><h2>Thơm AI — trợ lý ôn thi</h2>'+
 '<p><b>Giải thích offline:</b> bấm nút “Thơm AI giải thích” ở bất kỳ câu hỏi nào khi luyện/thi — app dùng lời giải và lý thuyết chuyên đề có sẵn, không cần mạng.</p>'+
 '<h3>AI qua mạng (tuỳ chọn) — chọn một trong hai chế độ</h3>'+
 '<label>Chế độ AI</label><select id="aiMode">'+
 '<option value="proxy"'+(boot.ai_mode==='proxy'?' selected':'')+'>🏫 Máy chủ QuangDev (mã lớp — học sinh không cần API key)</option>'+
 '<option value="own"'+(boot.ai_mode!=='proxy'?' selected':'')+'>🔑 Key riêng của tôi (tự nhập Gemini API key)</option></select>'+
 '<h4>🏫 Máy chủ QuangDev</h4>'+
 '<p class="mut">Nhập địa chỉ máy chủ AI trung gian của giáo viên/trung tâm + mã truy cập lớp được cấp. API key nằm trên máy chủ, app chỉ giữ mã lớp (lưu <b>mã hoá trên máy này</b>, không hiện lại). Chưa có máy chủ thì dùng chế độ key riêng hoặc chấm offline.</p>'+
 '<p>Trạng thái mã lớp: <b>'+(boot.proxy_code_set?'Đã nhập mã lớp':'Chưa nhập mã lớp')+'</b></p>'+
 '<label>Địa chỉ máy chủ AI</label><input id="proxyUrl" placeholder="https://ai.example.vn hoặc http://192.168.1.10:8899" value="'+esc(boot.proxy_url||'')+'">'+
 '<label>Mã truy cập lớp (để trống = giữ nguyên)</label><input id="proxyCode" type="password" placeholder="QD-XXXX-XXXX" autocomplete="off">'+
 '<p><button class="btn ghost" onclick="pingProxy()">Kiểm tra kết nối máy chủ</button></p><p id="pingMsg" class="mut"></p>'+
 '<h4>🔑 Key riêng</h4>'+
 '<p class="mut">Tự nhập API key Gemini của bạn. Key lưu <b>mã hoá AES-GCM trên máy này</b>, không hiện lại, không gửi đi nơi khác ngoài Google Gemini. Cần đăng nhập quản trị.</p>'+
 '<p>Trạng thái key: <b>'+(boot.gemini_set?'Đã nhập key':'Chưa nhập key')+'</b> · model: '+esc(boot.gemini_model)+'</p>'+
 '<label>API key Gemini (để trống = giữ nguyên)</label><input id="gemKey" type="password" placeholder="Dán API key tại đây" autocomplete="off">'+
 '<label>Model (mặc định gemini-3.8-flash, chọn gợi ý hoặc gõ tay)</label><input id="gemModel" list="gemModels" value="'+esc(boot.gemini_model)+'"><datalist id="gemModels">'+(boot.gemini_models||[]).map(function(m){return '<option value="'+esc(m)+'">'}).join('')+'</datalist>'+
 '<p><button class="btn" onclick="saveGeminiKey()">Lưu cấu hình AI (mã hoá)</button></p></div>'+
 '<div class="card"><h2>Sinh câu hỏi bằng Gemini</h2>'+
 '<label>Chuyên đề</label><select id="aiTopic">'+topicOptions('')+'</select>'+
 '<div class="row"><div><label>Mức độ</label><select id="aiLevel">'+
 '<option value="nhan-biet">Nhận biết</option><option value="thong-hieu" selected>Thông hiểu</option>'+
 '<option value="van-dung">Vận dụng</option><option value="van-dung-cao">Vận dụng cao</option></select></div>'+
 '<div><label>Số câu</label><select id="aiCount"><option>3</option><option selected>5</option><option>10</option></select></div></div>'+
 '<p><button class="btn" onclick="genAI()">Sinh câu hỏi (xem trước)</button></p><div id="aiPreview"></div></div>';
}
var aiQuestions=[];
function saveGeminiKey(){
 if(!token){alert('Đăng nhập quản trị trước nhé');showTab('admin');return}
 post('/api/ai/key',{key:document.getElementById('gemKey').value,model:document.getElementById('gemModel').value,mode:document.getElementById('aiMode').value,proxy_url:document.getElementById('proxyUrl').value,proxy_code:document.getElementById('proxyCode').value})
 .then(function(){return loadBoot()}).then(function(){renderAI();alert('Đã lưu')}).catch(function(e){alert(e.message)});
}
function pingProxy(){
 if(!token){alert('Đăng nhập quản trị trước nhé');showTab('admin');return}
 var m=document.getElementById('pingMsg');m.textContent='Đang kiểm tra kết nối máy chủ AI…';
 post('/api/ai/proxy-ping',{proxy_url:document.getElementById('proxyUrl').value,proxy_code:document.getElementById('proxyCode').value})
 .then(function(r){m.textContent='✅ '+r.note}).catch(function(e){m.textContent='❌ '+e.message});
}
function genAI(){
 if(!token){alert('Đăng nhập quản trị trước nhé');showTab('admin');return}
 var box=document.getElementById('aiPreview');box.innerHTML='<p class="mut">Đang gọi Gemini…</p>';
 post('/api/ai/generate',{topic:document.getElementById('aiTopic').value,
 level:document.getElementById('aiLevel').value,count:parseInt(document.getElementById('aiCount').value)})
 .then(function(r){aiQuestions=r.questions;
  box.innerHTML='<p class="mut">'+esc(r.note)+'</p>'+aiQuestions.map(function(q,i){
   return '<div class="card"><label style="font-size:15px;color:var(--ink)"><input type="checkbox" id="aiq-'+i+'" checked style="width:auto"> <b>Câu '+(i+1)+':</b> '+esc(q.question)+'</label>'+
   '<p class="mut">'+q.options.map(esc).join('<br>')+'</p><p>Đáp án: <b>'+esc(q.answer)+'</b> — '+esc(q.explanation)+'</p></div>'}).join('')+
  '<button class="btn ok" onclick="saveAI()">Lưu câu đã tick vào ngân hàng cá nhân</button>';
 }).catch(function(e){box.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function saveAI(){
 var picked=aiQuestions.filter(function(q,i){return document.getElementById('aiq-'+i).checked});
 post('/api/ai/save',{questions:picked}).then(function(r){
  alert('Đã lưu '+r.saved+' câu (ngân hàng cá nhân: '+r.personal_total+' câu)');return loadBoot();
 }).catch(function(e){alert(e.message)});
}

/* ---------- Bản quyền ---------- */
function renderLicense(){
 api('/api/license').then(function(r){
  var lic=r.license,info=r.purchase_info;
  var plans=r.plans.map(function(p){
   return '<tr><td>'+esc(p.name)+'</td><td><b>'+fmtMoney(p.price_vnd)+'</b></td></tr>'}).join('');
  document.getElementById('tab-license').innerHTML=
  '<div class="card"><h2>Bản quyền QuangDev Ôn Thi 10</h2>'+
  '<p>Trạng thái: <span class="badge '+(lic.can_manage?'ok':'bad')+'">'+esc(lic.plan_name||lic.state)+'</span> '+esc(lic.message)+'</p>'+
  '<p>Mã máy này (gửi cho người bán để tạo key gắn một máy): <b style="font-size:17px">'+esc(r.machine_id)+'</b></p>'+
  '<p class="mut">Khóa ký: <b>'+esc(lic.key_label)+'</b>'+(lic.key_label==='DEV'?' — bản DEV, bắt buộc đổi khóa chính thức trước khi bán.':'')+
  ' Dùng thử 30 ngày + ân hạn 5 ngày; hết hạn khóa tính năng quản lý, vẫn xem kiến thức và làm bài cơ bản.</p>'+
  '<h3>Gói giá gợi ý (chờ chốt giá chính thức)</h3><table>'+plans+'</table>'+
  '<p class="mut">Liên hệ mua: '+esc(info.seller||'')+' · Zalo '+esc(info.zalo||'')+' · '+esc(info.email||'')+'<br>'+esc(info.bank||'')+'</p></div>'+
  '<div class="card"><h2>Kích hoạt key</h2>'+
  '<label>Dán chuỗi key, nội dung file key, hoặc quét QR rồi dán kết quả</label>'+
  '<textarea id="licKey" rows="4" placeholder="QDOT1.…"></textarea>'+
  '<label>Hoặc chọn file key .json</label><input type="file" accept=".json,.txt" onchange="licFile(this)">'+
  '<p><button class="btn" onclick="activateLic()">Kích hoạt</button></p></div>';
 }).catch(function(e){alert(e.message)});
}
function licFile(input){var f=input.files[0];if(f)f.text().then(function(t){document.getElementById('licKey').value=t})}
function activateLic(){
 post('/api/license/activate',{key:document.getElementById('licKey').value})
 .then(function(r){alert('Kích hoạt xong: '+r.license.message);return loadBoot()})
 .then(function(){renderLicense()}).catch(function(e){alert(e.message)});
}

/* ---------- Quản trị ---------- */
function adminToggle(){showTab('admin')}
function renderAdmin(){
 var el=document.getElementById('tab-admin');
 if(!token){
  el.innerHTML='<div class="card"><h2>Đăng nhập quản trị</h2>'+
  '<p class="mut">Học sinh không cần mật khẩu. Quản trị dùng để tạo key bản quyền, quản lý khách/doanh thu, nhập API key Gemini, đổi mật khẩu.</p>'+
  '<label>Mật khẩu quản trị</label><input id="adminPass" type="password" onkeydown="if(event.key===\'Enter\')adminLogin()">'+
  '<p><button class="btn" onclick="adminLogin()">Đăng nhập</button></p></div>';
  return;
 }
 var plans=boot.plans.map(function(p,i){
  return '<tr><td>'+esc(p.name)+'</td><td><input id="plan-'+p.id+'" type="number" value="'+p.price_vnd+'"></td></tr>'}).join('');
 el.innerHTML=
 '<div class="card"><h2>Quản trị</h2><div class="row">'+
 '<button class="btn ghost" onclick="adminLogout()">Đăng xuất quản trị</button>'+
 '<button class="btn danger" onclick="shutdownApp()">Thoát hẳn app</button></div>'+
 '<h3>Đổi mật khẩu quản trị</h3><div class="row"><input id="oldPass" type="password" placeholder="Mật khẩu cũ">'+
 '<input id="newPass" type="password" placeholder="Mật khẩu mới (ít nhất 8 ký tự)">'+
 '<button class="btn fix" onclick="changePass()">Đổi mật khẩu</button></div></div>'+
 '<div class="card"><h2>Tạo key bản quyền cho khách</h2>'+
 '<p class="mut">Key gắn một máy theo mã máy khách gửi. Tạo xong gửi khách chuỗi key / file / ảnh QR. Khóa ký hiện tại: <b>'+esc(boot.license.key_label)+'</b>'+(boot.license.key_label==='DEV'?' (DEV — đổi khóa chính thức trước khi bán)':'')+'</p>'+
 '<div class="row"><div><label>Tên khách</label><input id="ckName"></div>'+
 '<div><label>Số điện thoại</label><input id="ckPhone"></div></div>'+
 '<div class="row"><div><label>Mã máy của khách</label><input id="ckMachine" placeholder="QDOT-XXXX-XXXX-XXXX-XXXX"></div>'+
 '<div><label>Gói</label><select id="ckPlan">'+boot.plans.map(function(p){return '<option value="'+p.id+'">'+esc(p.name)+' — '+fmtMoney(p.price_vnd)+'</option>'}).join('')+'</select></div></div>'+
 '<label>Mật khẩu quản trị (mở khóa ký)</label><input id="ckPass" type="password">'+
 '<p><button class="btn" onclick="createKey()">Tạo key</button></p><div id="ckResult"></div></div>'+
 '<div class="card"><h2>Khách hàng & doanh thu</h2><div id="custBox" class="mut">Đang tải…</div></div>'+
 '<div class="card"><h2>Gói giá & thông tin mua hàng</h2><table>'+plans+'</table>'+
 '<div class="row"><div><label>Người bán</label><input id="piSeller" value="'+esc(boot.purchase_info.seller||'')+'"></div>'+
 '<div><label>Zalo</label><input id="piZalo" value="'+esc(boot.purchase_info.zalo||'')+'"></div>'+
 '<div><label>Email</label><input id="piEmail" value="'+esc(boot.purchase_info.email||'')+'"></div>'+
 '<div><label>Ngân hàng</label><input id="piBank" value="'+esc(boot.purchase_info.bank||'')+'"></div></div>'+
 '<p><button class="btn" onclick="savePlans()">Lưu gói giá</button></p></div>'+
 '<div class="card"><h2>Học sinh</h2>'+boot.students.map(function(s){
  return '<div class="row"><div>'+esc(s.name)+' <span class="mut">'+esc(s.exam_date||'')+'</span></div>'+
  '<button class="btn danger fix" onclick="deleteStudent(\''+s.id+'\')">Xoá hồ sơ</button></div>'}).join('')+'</div>';
 loadCustomers();
}
function adminLogin(){
 post('/api/admin/login',{password:document.getElementById('adminPass').value})
 .then(function(r){token=r.token;localStorage.setItem('qdot-token',token);
  document.getElementById('adminBtn').textContent='Quản trị ✓';renderAdmin();
  if(r.is_default_password)alert('Đang dùng mật khẩu mặc định bản DEV — nên đổi ngay bên dưới.')})
 .catch(function(e){alert(e.message)});
}
function adminLogout(){token='';localStorage.removeItem('qdot-token');
 document.getElementById('adminBtn').textContent='Quản trị';renderAdmin()}
function changePass(){
 post('/api/admin/password',{old:document.getElementById('oldPass').value,new:document.getElementById('newPass').value})
 .then(function(){alert('Đã đổi mật khẩu quản trị');return loadBoot()}).catch(function(e){alert(e.message)});
}
function createKey(){
 post('/api/license/create',{password:document.getElementById('ckPass').value,
 customer:document.getElementById('ckName').value,phone:document.getElementById('ckPhone').value,
 machine_id:document.getElementById('ckMachine').value,plan:document.getElementById('ckPlan').value})
 .then(function(r){
  document.getElementById('ckResult').innerHTML='<div class="notice blue"><b>Key cho '+esc(r.license.customer)+'</b> ('+esc(r.license.id)+')'+
  '<pre>'+esc(r.key)+'</pre>'+
  (r.qr_png_base64?'<img src="data:image/png;base64,'+r.qr_png_base64+'" style="width:220px" alt="QR key"><br>':'')+
  '<button class="btn ghost" onclick="downloadKey()">Tải file key</button></div>';
  window._keyFile=r;loadCustomers();
 }).catch(function(e){alert(e.message)});
}
function downloadKey(){var r=window._keyFile;if(!r)return;
 var blob=new Blob([r.file_content],{type:'application/json'});
 var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.file_name;a.click()}
function loadCustomers(){
 api('/api/customers').then(function(r){
  var rows=(r.customers||[]).map(function(c){
   return '<tr><td>'+esc(c.date)+'</td><td>'+esc(c.name)+'</td><td>'+esc(c.phone||'')+'</td><td>'+esc(c.plan)+'</td><td>'+fmtMoney(c.amount_vnd)+'</td><td>'+esc(c.machine_id||'')+'</td>'+
   '<td><button class="btn danger" onclick="deleteCustomer(\''+c.id+'\')">Xoá</button></td></tr>'}).join('');
  var months=Object.keys(r.revenue_by_month||{}).sort().map(function(m){
   return '<span class="badge">'+m+': '+fmtMoney(r.revenue_by_month[m])+'</span>'}).join('');
  document.getElementById('custBox').innerHTML='<p>Tổng doanh thu: <b>'+fmtMoney(r.revenue_total)+'</b> '+months+'</p>'+
  (rows?'<table><tr><th>Ngày</th><th>Khách</th><th>SĐT</th><th>Gói</th><th>Tiền</th><th>Mã máy</th><th></th></tr>'+rows+'</table>':'<p class="mut">Chưa có khách nào. Tạo key ở trên sẽ tự ghi vào đây.</p>');
 }).catch(function(e){var b=document.getElementById('custBox');if(b)b.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function deleteCustomer(id){if(!confirm('Xoá khách này?'))return;
 api('/api/customers?id='+encodeURIComponent(id),{method:'DELETE'}).then(loadCustomers).catch(function(e){alert(e.message)})}
function savePlans(){
 var plans=boot.plans.map(function(p){return {id:p.id,name:p.name,months:p.months,
  price_vnd:parseInt(document.getElementById('plan-'+p.id).value)||p.price_vnd}});
 post('/api/license/plans',{plans:plans,purchase_info:{seller:document.getElementById('piSeller').value,
 zalo:document.getElementById('piZalo').value,email:document.getElementById('piEmail').value,bank:document.getElementById('piBank').value}})
 .then(function(){alert('Đã lưu gói giá');return loadBoot()}).catch(function(e){alert(e.message)});
}
function deleteStudent(id){if(!confirm('Xoá hồ sơ học sinh và toàn bộ tiến độ của em này?'))return;
 post('/api/student/delete',{id:id}).then(function(){if(studentId===id){studentId='';localStorage.removeItem('qdot-student')}
 return loadBoot()}).then(renderAdmin).catch(function(e){alert(e.message)})}
function shutdownApp(){
 if(!token){alert('Đăng nhập quản trị rồi bấm Thoát hẳn nhé');showTab('admin');return}
 if(!confirm('Thoát hẳn QuangDev Ôn Thi 10?'))return;
 post('/api/shutdown',{}).then(function(){
  document.body.innerHTML='<div style="padding:40px;text-align:center"><h2>Đã thoát QuangDev Ôn Thi 10</h2><p>Đóng tab này được rồi. Mở lại bằng shortcut trên Desktop.</p></div>';
 }).catch(function(e){alert(e.message)});
}

/* ---------- v0.3: Flashcard ---------- */
var flash={cards:[],topics:[],counts:null,idx:0,flipped:false,deck:'anh',topic:'',due:false};
function deckName(d){return {toan:'Công thức Toán',anh:'Từ vựng Tiếng Anh',van:'Dẫn chứng Ngữ văn'}[d]||d}
function renderFlash(){
 document.getElementById('tab-flash').innerHTML=
 '<div class="card"><h2>Flashcard — lật thẻ, ôn ngắt quãng 1/3/7 ngày</h2>'+
 '<p class="mut">Thẻ công thức Toán, từ vựng Tiếng Anh theo chủ đề lớp 9 và dẫn chứng Ngữ văn (tác giả/tác phẩm/nhân vật/chi tiết). '+
 'Tự nhớ đáp án rồi bấm vào thẻ để lật. Đánh dấu <b>Thuộc</b> để giãn mốc ôn 1 → 3 → 7 ngày, <b>Chưa thuộc</b> hẹn ôn lại ngày mai.</p>'+
 '<div class="row"><div><label>Bộ thẻ</label><select id="fDeck" onchange="flash.deck=this.value;flash.topic=\'\';loadFlash()">'+
 ['toan','anh','van'].map(function(d){return '<option value="'+d+'"'+(flash.deck===d?' selected':'')+'>'+deckName(d)+'</option>'}).join('')+'</select></div>'+
 '<div><label>Chuyên đề / chủ đề</label><select id="fTopic" onchange="flash.topic=this.value;loadFlash()"><option value="">Tất cả</option></select></div>'+
 '<div><label>Chế độ</label><select id="fDue" onchange="flash.due=this.value===\'1\';loadFlash()">'+
 '<option value="">Tất cả thẻ</option><option value="1"'+(flash.due?' selected':'')+'>Đến hạn ôn hôm nay</option></select></div></div>'+
 '<p><button class="btn ghost" onclick="loadFlash(true)">🔀 Xáo trộn thẻ</button> <span id="fCounts" class="mut"></span></p>'+
 '<div id="fCard"></div></div>';
 loadFlash();
}
function loadFlash(shuffle){
 var url='/api/flashcards?student_id='+encodeURIComponent(studentId)+'&deck='+flash.deck+
  '&topic='+encodeURIComponent(flash.topic)+(flash.due?'&due=1':'')+(shuffle?'&shuffle=1':'');
 api(url).then(function(r){
  flash.cards=r.cards;flash.topics=r.topics;flash.counts=r.counts;flash.idx=0;flash.flipped=false;
  var sel=document.getElementById('fTopic');
  if(sel)sel.innerHTML='<option value="">Tất cả</option>'+r.topics.map(function(t){
   return '<option value="'+esc(t)+'"'+(flash.topic===t?' selected':'')+'>'+esc(t)+'</option>'}).join('');
  var c=r.counts;
  document.getElementById('fCounts').textContent='Tổng '+c.total+' thẻ (Toán '+(c.by_deck.toan||0)+
   ' · Anh '+(c.by_deck.anh||0)+' · Văn '+(c.by_deck.van||0)+') · đến hạn hôm nay: '+c.due+' · đã thuộc hẳn: '+c.known;
  drawFlash();
 }).catch(function(e){alert(e.message)});
}
function drawFlash(){
 var box=document.getElementById('fCard');if(!box)return;
 if(!flash.cards.length){box.innerHTML='<div class="notice blue">Không có thẻ nào ở chế độ này. '+
  (flash.due?'Hôm nay đã ôn hết thẻ đến hạn — giỏi lắm!':'Thử chọn bộ thẻ/chuyên đề khác.')+'</div>';return}
 var c=flash.cards[flash.idx],st=c.state||{};
 var stateTxt=st.known?'Đã thuộc hẳn ★':(st.reviews?('Vòng ôn '+(st.stage+1)+'/4 · '+
  (c.due?'đến hạn ôn hôm nay':'ôn lại '+(st.next_review?new Date(st.next_review).toLocaleDateString('vi-VN'):''))):'Thẻ mới');
 box.innerHTML='<p class="mut">Thẻ '+(flash.idx+1)+'/'+flash.cards.length+' · '+deckName(c.deck)+' · '+esc(c.topic)+' · '+stateTxt+'</p>'+
 '<div class="card" style="text-align:center;cursor:pointer;min-height:170px;background:'+(flash.flipped?'#dcfce7':'#e8eefc')+'" onclick="flash.flipped=!flash.flipped;drawFlash()">'+
 '<div class="mut">'+(flash.flipped?'Mặt sau — đáp án (bấm để lật lại)':'Mặt trước — tự nhớ rồi bấm để lật thẻ')+'</div>'+
 '<div style="font-size:22px;font-weight:700;margin:18px 6px;white-space:pre-wrap">'+esc(flash.flipped?c.back:c.front)+'</div>'+
 (flash.flipped&&c.extra?'<div class="mut" style="white-space:pre-wrap">'+esc(c.extra)+'</div>':'')+'</div>'+
 '<div class="row"><button class="btn ghost" onclick="flashNav(-1)">← Thẻ trước</button>'+
 (c.deck==='anh'?'<button class="btn ghost" onclick="speakEN(flash.cards[flash.idx].front,0.9)">🔊 Đọc từ</button>':'')+
 '<button class="btn danger" onclick="markFlash(false)">✗ Chưa thuộc (ôn lại mai)</button>'+
 '<button class="btn ok" onclick="markFlash(true)">✓ Thuộc rồi</button>'+
 '<button class="btn ghost" onclick="flashNav(1)">Thẻ tiếp →</button></div>';
}
function flashNav(d){if(!flash.cards.length)return;
 flash.idx=(flash.idx+d+flash.cards.length)%flash.cards.length;flash.flipped=false;drawFlash()}
function markFlash(known){
 if(needStudent())return;
 var c=flash.cards[flash.idx];
 post('/api/flashcards/mark',{student_id:studentId,card_id:c.id,known:known}).then(function(r){
  c.state=r.state;c.due=false;flash.counts=r.counts;
  if(flash.idx<flash.cards.length-1){flash.idx++;flash.flipped=false;drawFlash()}
  else loadFlash();
 }).catch(function(e){alert(e.message)});
}

/* ---------- v0.3: Nghe tiếng Anh (TTS của máy) ---------- */
var listen={items:[],cur:null,mode:'dictation',rate:0.9};
function speakEN(text,rate){
 if(!('speechSynthesis' in window)){alert('Trình duyệt này không có giọng đọc (TTS). Thử Chrome/Edge và cài giọng tiếng Anh trên máy.');return}
 speechSynthesis.cancel();
 var u=new SpeechSynthesisUtterance(text.replace(/\s*\([^)]*\)\s*$/,''));
 u.lang='en-US';u.rate=rate||listen.rate;
 var allVoices=speechSynthesis.getVoices();var voices=allVoices.filter(function(v){return /^en/i.test(v.lang)});
 if(voices.length)u.voice=voices[0];
 else if(allVoices.length)alert('Máy/trình duyệt chưa có giọng tiếng Anh — bài nghe vẫn đọc bằng giọng mặc định, nên cài thêm giọng English trong cài đặt Windows/trình duyệt.');
 speechSynthesis.speak(u);
}
function renderListen(){
 document.getElementById('tab-listen').innerHTML=
 '<div class="card"><h2>Nghe tiếng Anh — chép chính tả & điền từ còn thiếu</h2>'+
 '<div class="notice blue">Bài nghe được đọc bằng <b>giọng đọc (TTS) của máy/trình duyệt</b> — '+
 'cần có <b>giọng tiếng Anh</b> trên máy (Windows: Settings → Time & language → Speech; trình duyệt Chrome/Edge thường có sẵn). '+
 'Không cần mạng. Chỉnh tốc độ đọc cho vừa tai rồi bấm Nghe.</div>'+
 '<div class="row"><div><label>Bài nghe</label><select id="lItem" onchange="pickListen(this.value)"></select></div>'+
 '<div><label>Dạng bài</label><select id="lMode" onchange="listen.mode=this.value;drawListen()">'+
 '<option value="dictation">Chép chính tả (nghe và gõ lại cả câu/đoạn)</option>'+
 '<option value="cloze">Điền từ còn thiếu</option></select></div>'+
 '<div><label>Tốc độ đọc: <span id="lRateVal">0.9×</span></label>'+
 '<input type="range" min="0.5" max="1.3" step="0.1" value="0.9" oninput="listen.rate=parseFloat(this.value);document.getElementById(\'lRateVal\').textContent=this.value+\'×\'"></div></div>'+
 '<div id="lBody"></div></div>';
 api('/api/listening').then(function(r){
  listen.items=r.items;
  document.getElementById('lItem').innerHTML=r.items.map(function(it){
   return '<option value="'+it.id+'">'+esc(it.title)+' — '+esc(it.level)+' ('+it.word_count+' từ)</option>'}).join('');
  listen.cur=r.items[0];drawListen();
 }).catch(function(e){alert(e.message)});
}
function pickListen(id){listen.items.forEach(function(it){if(it.id===id)listen.cur=it});drawListen()}
function nextListen(){
 var i=listen.items.indexOf(listen.cur);
 listen.cur=listen.items[(i+1)%listen.items.length];
 document.getElementById('lItem').value=listen.cur.id;drawListen();
}
function drawListen(){
 var it=listen.cur,box=document.getElementById('lBody');if(!it||!box)return;
 var task=listen.mode==='cloze'
  ?'<p class="passage">'+esc(it.cloze)+'</p><label>Từ còn thiếu là:</label><input id="lGiven" placeholder="Gõ từ em nghe được…">'
  :'<label>Nghe rồi chép lại cả câu/đoạn:</label><textarea id="lGiven" rows="4" placeholder="Gõ những gì em nghe được…"></textarea>';
 box.innerHTML='<p><button class="btn" onclick="playListen()">🔊 Nghe bài</button> '+
 '<button class="btn ghost" onclick="playListen()">↻ Nghe lại</button> '+
 '<button class="btn ghost" onclick="speechSynthesis&&speechSynthesis.cancel()">⏹ Dừng đọc</button></p>'+
 task+'<p><button class="btn ok" onclick="checkListen()">Kiểm tra ngay</button> '+
 '<button class="btn ghost" onclick="nextListen()">Bài tiếp →</button></p><div id="lResult"></div>';
}
function playListen(){
 /* TTS của trình duyệt cần văn bản ở phía máy học sinh nên server gửi
    text cho nút Nghe (giao diện không hiển thị); đáp án chỉ hiện khi chấm. */
 api('/api/listening/text?id='+encodeURIComponent(listen.cur.id)).then(function(r){
  speakEN(r.text,listen.rate);
 }).catch(function(e){alert(e.message)});
}
function checkListen(){
 var given=document.getElementById('lGiven').value;
 post('/api/listening/check',{student_id:studentId,item_id:listen.cur.id,mode:listen.mode,given:given})
 .then(function(r){
  document.getElementById('lResult').innerHTML='<div class="notice '+(r.correct?'blue':'')+'"><b>'+
   (r.correct?'Đúng hết! 🎉':(r.ratio>0?'Đúng '+Math.round(r.ratio*100)+'% — nghe lại và sửa nhé.':'Chưa đúng — nghe lại chậm hơn nhé.'))+
   '</b><br>Câu/đoạn đúng: <b>'+esc(r.text)+'</b>'+
   (listen.mode==='cloze'?'<br>Từ còn thiếu: <b>'+esc(r.answer)+'</b>':'')+'</div>';
 }).catch(function(e){alert(e.message)});
}

/* ---------- v0.3: Sổ tay công thức + phiếu bài tập in/PDF ---------- */
function renderPrint(){
 document.getElementById('tab-print').innerHTML=
 '<div class="card"><h2>Sổ tay công thức (in / lưu PDF)</h2>'+
 '<p class="mut">Trang in công thức theo chuyên đề kèm ví dụ, lỗi hay mắc và mẹo. Mở trang in rồi chọn máy in “Save as PDF” để lưu PDF.</p>'+
 '<div class="row"><div><label>Môn</label><select id="prSubject" onchange="document.getElementById(\'prTopic\').innerHTML=topicOptions(this.value)">'+
 '<option value="">Cả 3 môn</option><option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select></div>'+
 '<div><label>Chuyên đề</label><select id="prTopic">'+topicOptions('')+'</select></div></div>'+
 '<p><button class="btn" onclick="openPrintFormulas()">🖨 Mở trang in sổ tay công thức</button></p></div>'+
 '<div class="card"><h2>Phiếu bài tập (in / lưu PDF, đáp án trang cuối)</h2>'+
 '<p class="mut">Chọn môn/chuyên đề/số câu/mức độ, app tạo phiếu bài tập để in trên giấy hoặc lưu PDF. '+
 'Đáp án + lời giải nằm riêng ở trang cuối — chỉ in phần đề cho học sinh làm. Mỗi phiếu có mã seed: nhập lại seed để in đúng phiếu cũ.</p>'+
 '<div class="row"><div><label>Môn</label><select id="wsSubject" onchange="document.getElementById(\'wsTopic\').innerHTML=topicOptions(this.value)">'+
 '<option value="">Cả 3 môn</option><option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select></div>'+
 '<div><label>Chuyên đề</label><select id="wsTopic">'+topicOptions('')+'</select></div></div>'+
 '<div class="row"><div><label>Mức độ</label><select id="wsLevel"><option value="">Trộn mức độ</option>'+
 '<option value="nhan-biet">Nhận biết</option><option value="thong-hieu">Thông hiểu</option>'+
 '<option value="van-dung">Vận dụng</option><option value="van-dung-cao">Vận dụng cao</option></select></div>'+
 '<div><label>Số câu</label><select id="wsCount"><option>5</option><option selected>10</option><option>15</option><option>20</option><option>30</option></select></div>'+
 '<div><label>Mã phiếu seed (để trống = phiếu mới)</label><input id="wsSeed" type="number" placeholder="Ví dụ: 12345"></div></div>'+
 '<p><button class="btn" onclick="openPrintWorksheet()">🖨 Tạo phiếu bài tập</button></p></div>';
}
function openPrintFormulas(){
 var s=document.getElementById('prSubject').value,t=document.getElementById('prTopic').value;
 window.open('/print/formulas?subject='+encodeURIComponent(s)+'&topic='+encodeURIComponent(t),'_blank');
}
function openPrintWorksheet(){
 var url='/print/worksheet?subject='+encodeURIComponent(document.getElementById('wsSubject').value)+
 '&topic='+encodeURIComponent(document.getElementById('wsTopic').value)+
 '&level='+encodeURIComponent(document.getElementById('wsLevel').value)+
 '&count='+document.getElementById('wsCount').value;
 var seed=document.getElementById('wsSeed').value.trim();
 if(seed)url+='&seed='+encodeURIComponent(seed);
 window.open(url,'_blank');
}

/* ---------- v0.3: Kho đề mẫu tỉnh/năm ---------- */
function renderBank(){
 var el=document.getElementById('tab-bank');
 el.innerHTML='<div class="card"><h2>Kho đề mẫu theo cấu trúc tỉnh/năm</h2><p class="mut">Đang tải…</p></div>';
 api('/api/exam-bank').then(function(r){
  var groups={};
  r.sets.forEach(function(x){var k=x.set.structure+' · năm học '+x.set.year;
   (groups[k]=groups[k]||[]).push(x)});
  var html='<div class="card"><h2>Kho đề mẫu theo cấu trúc tỉnh/năm</h2>'+
  '<div class="notice"><b>'+esc(r.note)+'</b> Mỗi bộ đề sinh từ ngân hàng theo ma trận chuyên đề/mức độ cố định '+
  'và seed lưu sẵn nên làm lại vẫn đúng đề đó. Bấm “Làm đề” để thi bấm giờ, “In đề” để in/lưu PDF (đáp án trang cuối).</div></div>';
  Object.keys(groups).forEach(function(k){
   html+='<div class="card"><h2>'+esc(k)+'</h2>'+groups[k].map(function(x){var s=x.set;
    var matrix=x.matrix.topics.map(function(t){return esc(t.topic_name)+': '+t.short_count}).join(' · ');
    var quota=Object.keys(x.matrix.level_quota).map(function(lv){
     return levelName(lv)+' '+x.matrix.level_quota[lv]}).join(' · ');
    return '<div class="itemrow"><div class="grow"><b>'+esc(s.name)+'</b><br>'+
    '<span class="mut">'+(s.short_count+s.essay_count)+' câu ('+s.short_count+' câu ngắn'+
    (s.essay_count?' + '+s.essay_count+' tự luận':'')+') · '+s.minutes+' phút · seed '+s.seed+'</span><br>'+
    '<span class="mut">Ma trận chuyên đề: '+matrix+'</span><br>'+
    '<span class="mut">Ma trận mức độ (câu ngắn): '+quota+'</span></div>'+
    '<button class="btn fix" onclick="startExamSet(\''+s.id+'\')">Làm đề</button>'+
    '<button class="btn ghost fix" onclick="window.open(\'/print/exam-set?id='+s.id+'\',\'_blank\')">🖨 In đề</button></div>'}).join('')+'</div>';
  });
  el.innerHTML=html;
 }).catch(function(e){alert(e.message)});
}
function startExamSet(id){if(needStudent())return;startSession({kind:'de-mau',exam_set_id:id})}

/* ---------- v0.8: Đề chuyên nâng cao ---------- */
var specState={subject:'',difficulty:'',q:'',exam:null,answers:{},started:0,timer:null,review:null};
function renderSpecialist(){
 var el=document.getElementById('tab-specialist');
 var url='/api/specialist?student_id='+encodeURIComponent(studentId||'')+
  '&subject='+encodeURIComponent(specState.subject)+
  '&difficulty='+encodeURIComponent(specState.difficulty)+
  '&q='+encodeURIComponent(specState.q);
 el.innerHTML='<div class="card"><h2>🎓 Đề chuyên nâng cao</h2><p class="mut">Đang tải 180 đề…</p></div>';
 api(url).then(function(r){
  var counts=r.counts||{};
  var html='<div class="card"><h2>🎓 Đề chuyên nâng cao — dành cho học sinh thi chuyên</h2>'+
  '<div class="notice"><b>'+esc(r.note||'')+'</b> Mỗi môn <b>60 đề</b> (Toán '+(counts.toan||0)+
  ' · Ngữ văn '+(counts.van||0)+' · Tiếng Anh '+(counts.anh||0)+'), bài khó, có đáp án và giải thích chi tiết dễ hiểu '+
  'chỉ hiện sau khi nộp bài. Câu tự luận: xem đáp án mẫu + tiêu chí rồi tự chấm điểm trung thực.</div>'+
  '<div class="row"><div><label>Môn</label><select id="specSubject" onchange="specFilter()">'+
  '<option value="">Tất cả 3 môn</option>'+
  ['toan','van','anh'].map(function(s){return '<option value="'+s+'"'+(specState.subject===s?' selected':'')+'>'+subjectName(s)+' ('+(counts[s]||0)+' đề)</option>'}).join('')+
  '</select></div><div><label>Mức độ</label><select id="specDiff" onchange="specFilter()">'+
  '<option value="">Mọi mức độ</option>'+
  ['Khó','Rất khó','Chuyên sâu'].map(function(d){return '<option'+(specState.difficulty===d?' selected':'')+'>'+d+'</option>'}).join('')+
  '</select></div><div><label>Tìm theo chủ đề / tên đề</label>'+
  '<input id="specQ" placeholder="Ví dụ: bất đẳng thức, nghị luận, reading…" value="'+esc(specState.q)+'" oninput="specSearch(this.value)"></div></div>'+
  '<p class="mut">Đang hiện <b>'+r.exams.length+' đề</b>. Điểm cao nhất và số lần làm hiện theo hồ sơ học sinh đang chọn.</p></div>';
  html+='<div class="grid">'+r.exams.map(function(e){
   return '<div class="card"><span class="badge">'+subjectName(e.subject)+'</span>'+
   '<span class="badge warn">'+esc(e.difficulty)+'</span>'+
   (e.attempts?'<span class="badge ok">Đã làm '+e.attempts+' lần · cao nhất '+e.best_score+'/10</span>':'')+
   '<h3>'+esc(e.title)+'</h3><p class="mut">Chủ đề: '+esc(e.topic)+'<br>'+e.questions+' câu · '+
   e.time_minutes+' phút · thang '+e.total_score+' điểm<br>'+esc(e.structure)+'</p>'+
   '<div class="row"><button class="btn fix" onclick="startSpecialist(\''+e.id+'\')">Làm đề</button>'+
   '<button class="btn ghost fix" onclick="window.open(\'/print/specialist?id='+e.id+'\',\'_blank\')">🖨 In đề</button>'+
   '<button class="btn ghost fix" onclick="window.open(\'/print/specialist?id='+e.id+'&answers=1\',\'_blank\')">Đáp án PDF</button></div></div>';
  }).join('')+'</div>';
  el.innerHTML=html;
 }).catch(function(e){el.innerHTML='<div class="card"><h2>🎓 Đề chuyên nâng cao</h2><p>'+esc(e.message)+'</p></div>'});
}
function specFilter(){specState.subject=document.getElementById('specSubject').value;
 specState.difficulty=document.getElementById('specDiff').value;renderSpecialist()}
var specSearchTimer=null;
function specSearch(v){clearTimeout(specSearchTimer);
 specSearchTimer=setTimeout(function(){specState.q=v;renderSpecialist();
  var i=document.getElementById('specQ');if(i){i.focus();i.setSelectionRange(i.value.length,i.value.length)}},350)}
function startSpecialist(id){
 if(needStudent())return;
 api('/api/specialist/exam?id='+encodeURIComponent(id)).then(function(e){
  specState.exam=e;specState.answers={};specState.review=null;specState.started=Date.now();
  var el=document.getElementById('tab-specialist');
  var html='<div class="card"><span class="badge">'+subjectName(e.subject)+'</span>'+
  '<span class="badge warn">'+esc(e.difficulty)+'</span>'+
  '<h2>'+esc(e.title)+'</h2><p class="mut">Chủ đề: '+esc(e.topic)+' · '+e.time_minutes+
  ' phút · thang '+e.total_score+' điểm · '+esc(e.structure)+'</p>'+
  '<div class="row"><div class="timer" id="specTimer">⏱ '+e.time_minutes+':00</div>'+
  '<button class="btn ghost fix" onclick="renderSpecialist()">← Danh sách đề</button></div>'+
  '<p class="mut">Đáp án và giải thích chỉ hiện sau khi nộp. Câu tự luận viết bài làm vào ô trống, nộp xong đối chiếu đáp án mẫu và tự chấm theo tiêu chí.</p></div>';
  html+=e.questions.map(function(q,i){
   var h='<div class="card"><h3>Câu '+(i+1)+'. '+esc(q.title)+' <span class="badge">'+q.points+' điểm</span>'+
   (q.auto?'<span class="badge ok">Chấm tự động</span>':'<span class="badge warn">Tự luận — tự chấm sau khi nộp</span>')+'</h3>'+
   '<pre>'+esc(q.prompt)+'</pre>';
   if(q.type==='trac-nghiem'&&q.options&&q.options.length){
    h+=q.options.map(function(opt,j){var letter='ABCD'.charAt(j);
     return '<button class="opt" id="spec-opt-'+q.id+'-'+j+'" onclick="specPick(\''+q.id+'\',\''+letter+'\','+j+')">'+
     letter+'. '+esc(String(opt).replace(/^[A-D][.)]\s*/,''))+'</button>'}).join('');
   }else{
    var rows=q.auto?2:10;
    h+='<textarea id="spec-ans-'+q.id+'" rows="'+rows+'" placeholder="'+
     (q.auto?'Nhập đáp án của em…':'Viết bài làm của em tại đây…')+
     '" oninput="specState.answers[\''+q.id+'\']=this.value"></textarea>';
   }
   return h+'</div>';
  }).join('');
  html+='<div class="card"><button class="btn ok" onclick="submitSpecialist(false)">Nộp bài — xem đáp án & giải thích</button> '+
  '<button class="btn ghost" onclick="if(confirm(\'Thoát đề này? Bài chưa nộp sẽ không lưu.\'))renderSpecialist()">Thoát</button></div>';
  el.innerHTML=html;window.scrollTo(0,0);
  clearInterval(specState.timer);
  var remain=e.time_minutes*60;
  specState.timer=setInterval(function(){remain--;
   var t=document.getElementById('specTimer');if(!t){clearInterval(specState.timer);return}
   t.textContent='⏱ '+Math.floor(Math.max(0,remain)/60)+':'+String(Math.max(0,remain)%60).padStart(2,'0');
   if(remain<=300)t.classList.add('low');
   if(remain<=0){clearInterval(specState.timer);alert('Hết giờ! Bài được nộp tự động.');submitSpecialist(false)}
  },1000);
 }).catch(function(err){alert(err.message)});
}
function specPick(qid,letter,idx){specState.answers[qid]=letter;
 var e=specState.exam;for(var i=0;i<e.questions.length;i++){var q=e.questions[i];
  if(q.id===qid){(q.options||[]).forEach(function(_,j){
   var b=document.getElementById('spec-opt-'+qid+'-'+j);
   if(b)b.classList.toggle('sel',j===idx)})}}}
function submitSpecialist(save){
 var e=specState.exam;if(!e)return;
 clearInterval(specState.timer);
 var selfScores={};
 if(save&&specState.review){
  specState.review.review.forEach(function(row){
   if(!row.auto){var inp=document.getElementById('spec-self-'+row.id);
    selfScores[row.id]=inp?parseFloat(inp.value)||0:0}});
 }
 post('/api/specialist/submit',{student_id:studentId,exam_id:e.id,
  answers:specState.answers,self_scores:selfScores,
  duration_sec:Math.round((Date.now()-specState.started)/1000),save:!!save})
 .then(function(r){specState.review=r;renderSpecialistReview(r,save)})
 .catch(function(err){alert(err.message)});
}
function renderSpecialistReview(r,saved){
 var e=specState.exam,el=document.getElementById('tab-specialist');
 var html='<div class="card"><h2>Kết quả: '+esc(r.title)+'</h2>'+
 '<div class="big">'+r.score10+'/10</div>'+
 '<p>Chấm tự động: <b>'+r.auto_score+'/'+r.max_auto+'</b>'+
 (r.max_self?' · Tự luận tự chấm: <b>'+r.self_score+'/'+r.max_self+'</b>':'')+
 ' · Tổng <b>'+r.total+'/'+r.total_score+'</b></p>'+
 (saved?'<div class="notice blue">Đã lưu vào tiến độ của học sinh.</div>':
  (r.max_self?'<div class="notice">Đọc đáp án mẫu + tiêu chí từng câu tự luận, tự cho điểm trung thực vào ô điểm rồi bấm <b>Lưu kết quả</b>.</div>':
   '<div class="notice">Bấm <b>Lưu kết quả</b> để ghi vào tiến độ.</div>'))+
 '<div class="row"><button class="btn ok fix" onclick="submitSpecialist(true)">Lưu kết quả</button>'+
 '<button class="btn ghost fix" onclick="startSpecialist(\''+e.id+'\')">Làm lại đề</button>'+
 '<button class="btn ghost fix" onclick="renderSpecialist()">Danh sách đề chuyên</button>'+
 '<button class="btn ghost fix" onclick="window.open(\'/print/specialist?id='+e.id+'&answers=1\',\'_blank\')">🖨 In đáp án + giải thích</button></div></div>';
 html+=r.review.map(function(row,i){
  var badge=row.auto?(row.correct?'<span class="badge ok">Đúng · '+row.earned+'/'+row.points+'</span>':
   '<span class="badge bad">Chưa đúng · '+row.earned+'/'+row.points+'</span>'):
   '<span class="badge warn">Tự luận · tối đa '+row.points+' điểm</span>';
  var h='<div class="card"><h3>Câu '+(i+1)+'. '+esc(row.title)+' '+badge+'</h3>'+
  '<pre>'+esc(row.prompt)+'</pre>';
  if(row.options&&row.options.length)h+=row.options.map(function(opt,j){
   return '<div class="opt'+('ABCD'.charAt(j)===String(row.answer).trim().toUpperCase()?' right':'')+'">'+
   'ABCD'.charAt(j)+'. '+esc(String(opt).replace(/^[A-D][.)]\s*/,''))+'</div>'}).join('');
  h+='<p><b>Bài làm của em:</b></p><pre>'+esc(row.given||'(bỏ trống)')+'</pre>'+
  '<div class="rubric"><b>Đáp án:</b><pre>'+esc(row.answer)+'</pre></div>'+
  '<p><b>Giải thích chi tiết:</b></p><pre>'+esc(row.explanation)+'</pre>';
  if(row.rubric&&row.rubric.length)h+='<div class="rubric"><b>Tiêu chí chấm:</b><ul>'+
   row.rubric.map(function(x){return '<li>'+esc(x)+'</li>'}).join('')+'</ul></div>';
  if(!row.auto)h+='<label>Tự chấm câu này (0 – '+row.points+' điểm)</label>'+
   '<input id="spec-self-'+row.id+'" type="number" step="0.25" min="0" max="'+row.points+
   '" value="'+(row.earned||0)+'">';
  return h+'</div>';
 }).join('');
 html+='<div class="card"><button class="btn ok" onclick="submitSpecialist(true)">Lưu kết quả</button> '+
 '<button class="btn ghost" onclick="renderSpecialist()">Danh sách đề chuyên</button></div>';
 el.innerHTML=html;window.scrollTo(0,0);
}

/* ---------- v0.4: Lộ trình cá nhân hoá ---------- */
function planItemBtn(it){
 if(it.kind==='review-due')return '<button class="btn ghost fix" onclick="onDueWrong()">Ôn ngay</button>';
 if(it.kind==='flashcard')return '<button class="btn ghost fix" onclick="showTab(\'flash\')">Mở flashcard</button>';
 if(it.kind==='exam')return '<button class="btn ghost fix" onclick="startExam(\''+it.subject+'\')">Thi thử</button>';
 if(it.kind==='mixed')return '<button class="btn ghost fix" onclick="quickTest(\''+it.subject+'\')">Test nhanh</button>';
 if(it.topic_id)return '<button class="btn ghost fix" onclick="practiceTopic(\''+it.subject+'\',\''+it.topic_id+'\')">Luyện ngay</button>';
 return '';
}
function renderRoadmap(){
 var el=document.getElementById('tab-roadmap');
 if(needStudent())return;
 el.innerHTML='<div class="card"><h2>Lộ trình cá nhân hoá</h2><p class="mut">Đang phân tích lịch sử học…</p></div>';
 api('/api/roadmap?student_id='+encodeURIComponent(studentId)).then(function(rm){
  window._roadmap=rm;
  var targets=rm.targets.map(function(g){
   var cur=g.current>=0?g.current+'/10':'chưa có dữ liệu';
   var gap=g.current>=0?(g.gap>0?'còn thiếu '+g.gap:'đã đạt mục tiêu'):'';
   var pct=g.current>=0?Math.min(100,g.current/g.target*100):0;
   return '<div class="row"><div><b>'+esc(g.name)+'</b> — hiện tại '+cur+' · mục tiêu '+g.target+
    (gap?' · <b>'+gap+'</b>':'')+' <span class="mut">('+g.correct+'/'+g.total+' câu đúng, '+g.weak_topics+' chuyên đề yếu)</span></div></div>'+
    '<div class="bar'+(g.gap>1.5?' weak':'')+'"><i style="width:'+pct+'%"></i></div>'}).join('');
  var week=rm.week_plan.map(function(d){
   return '<tr><td style="white-space:nowrap"><b>'+esc(d.weekday)+'</b><br>'+esc(d.date)+'<br><span class="mut">~'+d.minutes+' phút</span></td><td>'+
   d.items.map(function(it){
     return '<div class="itemrow"><div class="grow">'+esc(it.title)+
      (it.reason?'<br><span class="mut">'+esc(it.reason)+'</span>':'')+
      ' <span class="badge">'+it.minutes+' phút</span></div>'+planItemBtn(it)+'</div>'}).join('')+'</td></tr>'}).join('');
  var tmap={};rm.targets.forEach(function(g){tmap[g.subject]=g.target});
  el.innerHTML=
  '<div class="card"><h2>Lộ trình của '+esc(rm.student_name)+'</h2>'+
  '<div class="row"><div class="card" style="text-align:center"><div class="big">'+(rm.days_left>=0?rm.days_left:'—')+'</div>ngày đến ngày thi'+(rm.exam_date?' ('+esc(rm.exam_date)+')':'')+'</div>'+
  '<div class="card" style="text-align:center"><div class="big">'+esc(rm.phase)+'</div>'+esc(rm.phase_note)+'</div>'+
  '<div class="card" style="text-align:center"><div class="big">'+rm.avg_score+'</div>điểm TB · xu hướng 7 ngày '+(rm.trend_7d>0?'+':'')+rm.trend_7d+'</div>'+
  '<div class="card" style="text-align:center"><div class="big">'+rm.study_min_today+'/'+rm.daily_goal_min+'</div>phút hôm nay · tuần này '+rm.study_min_week+' phút</div></div>'+
  (rm.reminders.length?'<div class="notice"><b>Nhắc học:</b><ul style="margin:4px 0">'+rm.reminders.map(function(x){return '<li>'+esc(x)+'</li>'}).join('')+'</ul></div>':'')+
  '<p class="mut">'+esc(rm.note)+' Câu sai đến hạn: <b>'+rm.wrong_due+'/'+rm.wrong_total+'</b> · Flashcard thuộc <b>'+rm.flash_known+'/'+rm.flash_total+'</b>, đến hạn <b>'+rm.flash_due+'</b>.</p></div>'+
  '<div class="card"><h2>Mục tiêu điểm từng môn</h2>'+targets+
  '<h3>Chỉnh mục tiêu</h3><div class="row">'+
  '<div><label>Ngày thi</label><input id="rmExam" type="date" value="'+esc(rm.exam_date||'')+'"></div>'+
  '<div><label>Mục tiêu Toán</label><input id="rmToan" type="number" step="0.25" min="0" max="10" value="'+tmap.toan+'"></div>'+
  '<div><label>Mục tiêu Văn</label><input id="rmVan" type="number" step="0.25" min="0" max="10" value="'+tmap.van+'"></div>'+
  '<div><label>Mục tiêu Anh</label><input id="rmAnh" type="number" step="0.25" min="0" max="10" value="'+tmap.anh+'"></div>'+
  '<div><label>Phút học/ngày</label><input id="rmGoal" type="number" value="'+rm.daily_goal_min+'"></div>'+
  '<div><label>Giờ nhắc học</label><input id="rmRemind" type="time" value="'+esc((curStudent()||{}).reminder_at||'19:30')+'"></div></div>'+
  '<p><button class="btn" onclick="saveRoadmapGoals()">Lưu mục tiêu & tính lại lộ trình</button></p></div>'+
  '<div class="card"><h2>Điểm yếu theo môn / mức độ</h2>'+bars(rm.by_subject)+'<h3>Theo mức độ</h3>'+bars(rm.by_level)+'</div>'+
  '<div class="card"><h2>Chuyên đề yếu nhất (ưu tiên ôn trước)</h2>'+bars(rm.weak_topics.length?rm.weak_topics:rm.by_topic.slice(0,8))+
  (rm.untried_topics.length?'<p class="mut">Chưa luyện: '+rm.untried_topics.map(esc).join(' · ')+'</p>':'')+'</div>'+
  '<div class="card"><h2>Kế hoạch 7 ngày tới (tự điều chỉnh)</h2><table>'+week+'</table></div>';
 }).catch(function(e){el.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function saveRoadmapGoals(){
 post('/api/roadmap/goals',{student_id:studentId,exam_date:document.getElementById('rmExam').value,
  target_scores:{toan:parseFloat(document.getElementById('rmToan').value)||0,
   van:parseFloat(document.getElementById('rmVan').value)||0,
   anh:parseFloat(document.getElementById('rmAnh').value)||0},
  daily_goal_min:parseInt(document.getElementById('rmGoal').value)||60,
  reminder_at:document.getElementById('rmRemind').value})
 .then(function(){return loadBoot()}).then(function(){renderRoadmap();alert('Đã lưu mục tiêu, lộ trình đã tính lại')})
 .catch(function(e){alert(e.message)});
}

/* ---------- v0.4: Báo cáo phụ huynh Telegram/email ---------- */
function renderParent(){
 var el=document.getElementById('tab-parent');
 if(!token){
  el.innerHTML='<div class="card"><h2>Báo cáo phụ huynh</h2>'+
  '<p class="mut">Phụ huynh tự cấu hình kênh nhận báo cáo tuần (Telegram và/hoặc email). '+
  'Bot token/mật khẩu SMTP lưu <b>mã hoá AES-GCM trên máy này</b>, không hiện lại, không nằm trong file sao lưu, '+
  'và app chỉ gửi tới đúng kênh phụ huynh tự nhập. Cần đăng nhập quản trị để cấu hình.</p>'+
  '<p><button class="btn" onclick="showTab(\'admin\')">Đăng nhập quản trị</button></p></div>';
  return;
 }
 el.innerHTML='<div class="card"><h2>Báo cáo phụ huynh</h2><p class="mut">Đang tải cấu hình…</p></div>';
 api('/api/report/config').then(function(r){
  var c=r.config;
  var stuOpts=boot.students.map(function(s){
   return '<option value="'+s.id+'"'+(s.id===(c.student_id||studentId)?' selected':'')+'>'+esc(s.name)+'</option>'}).join('');
  var wd=['Chủ nhật','Thứ hai','Thứ ba','Thứ tư','Thứ năm','Thứ sáu','Thứ bảy'].map(function(n,i){
   return '<option value="'+i+'"'+(i===c.weekday?' selected':'')+'>'+n+'</option>'}).join('');
  var log=(r.log||[]).slice().reverse().map(function(x){
   return '<tr><td>'+new Date(x.at).toLocaleString('vi-VN')+'</td><td>'+esc(x.channel)+'</td><td>'+
    esc(x.kind)+'</td><td>'+(x.ok?'<span class="badge ok">Thành công</span>':'<span class="badge bad">Lỗi</span>')+
    '</td><td>'+esc(x.message)+'</td></tr>'}).join('');
  el.innerHTML=
  '<div class="card"><h2>Báo cáo phụ huynh (Telegram / email)</h2>'+
  '<p class="mut">Báo cáo gồm điểm tuần qua, thời gian học, chuyên đề yếu, câu sai đến hạn, flashcard và đếm ngược ngày thi. '+
  'Token/mật khẩu lưu mã hoá AES-GCM local, không hiện lại; để trống khi lưu = giữ nguyên. '+
  'Báo cáo tự động gửi khi app đang chạy; máy tắt lúc đến giờ sẽ gửi bù khi mở lại trong 72 giờ.</p>'+
  '<label>Học sinh được báo cáo</label><select id="rpStudent">'+stuOpts+'</select>'+
  '<h3>Telegram</h3><label><input type="checkbox" id="rpTgOn" style="width:auto" '+(c.telegram_enabled?'checked':'')+'> Bật gửi Telegram</label>'+
  '<div class="row"><div><label>Bot token (từ @BotFather; '+(c.telegram_token_set?'đã lưu — để trống giữ nguyên':'chưa lưu')+')</label>'+
  '<input id="rpTgToken" type="password" autocomplete="off" placeholder="Dán bot token"></div>'+
  '<div><label>Chat ID phụ huynh</label><input id="rpTgChat" value="'+esc(c.telegram_chat_id||'')+'" placeholder="Ví dụ: 123456789"></div></div>'+
  '<p class="mut">Cách lấy: tạo bot với @BotFather, phụ huynh bấm Start với bot, lấy chat id qua @userinfobot hoặc getUpdates.</p>'+
  '<h3>Email (SMTP)</h3><label><input type="checkbox" id="rpMailOn" style="width:auto" '+(c.email_enabled?'checked':'')+'> Bật gửi email</label>'+
  '<div class="row"><div><label>Máy chủ SMTP</label><input id="rpHost" value="'+esc(c.smtp_host||'')+'" placeholder="smtp.gmail.com"></div>'+
  '<div><label>Cổng</label><input id="rpPort" type="number" value="'+(c.smtp_port||587)+'"></div>'+
  '<div><label>Bảo mật</label><select id="rpSec">'+
   '<option value="starttls"'+(c.smtp_security==='starttls'||!c.smtp_security?' selected':'')+'>STARTTLS (587)</option>'+
   '<option value="tls"'+(c.smtp_security==='tls'?' selected':'')+'>TLS ngay (465)</option>'+
   '<option value="none"'+(c.smtp_security==='none'?' selected':'')+'>Không mã hoá (máy chủ nội bộ)</option></select></div></div>'+
  '<div class="row"><div><label>Tài khoản SMTP</label><input id="rpUser" value="'+esc(c.smtp_user||'')+'" placeholder="email gửi"></div>'+
  '<div><label>Mật khẩu ứng dụng ('+(c.smtp_pass_set?'đã lưu — để trống giữ nguyên':'chưa lưu')+')</label>'+
  '<input id="rpPass" type="password" autocomplete="off" placeholder="Mật khẩu ứng dụng, không phải mật khẩu chính"></div></div>'+
  '<div class="row"><div><label>Email gửi (from)</label><input id="rpFrom" value="'+esc(c.smtp_from||'')+'"></div>'+
  '<div><label>Email phụ huynh nhận (nhiều địa chỉ cách nhau dấu phẩy)</label><input id="rpTo" value="'+esc(c.smtp_to||'')+'"></div></div>'+
  '<h3>Lịch gửi tự động hằng tuần</h3><label><input type="checkbox" id="rpSched" style="width:auto" '+(c.schedule_enabled?'checked':'')+'> Bật gửi tự động</label>'+
  '<div class="row"><div><label>Ngày trong tuần</label><select id="rpWeekday">'+wd+'</select></div>'+
  '<div><label>Giờ gửi</label><input id="rpTime" type="time" value="'+esc(c.send_time||'19:00')+'"></div></div>'+
  '<p><button class="btn" onclick="saveReportConfig()">Lưu cấu hình (mã hoá bí mật)</button> '+
  '<button class="btn ghost" onclick="sendReport(\'test\',\'telegram\')">Gửi thử Telegram</button> '+
  '<button class="btn ghost" onclick="sendReport(\'test\',\'email\')">Gửi thử email</button> '+
  '<button class="btn ok" onclick="sendReport(\'manual\',\'\')">Gửi báo cáo ngay</button> '+
  '<button class="btn ghost" onclick="previewReport()">Xem trước báo cáo</button></p>'+
  '<div id="rpResult"></div></div>'+
  '<div class="card"><h2>Nhật ký gửi</h2>'+(log?'<table><tr><th>Thời gian</th><th>Kênh</th><th>Loại</th><th>Kết quả</th><th>Chi tiết/lỗi</th></tr>'+log+'</table>':'<p class="mut">Chưa gửi lần nào.</p>')+'</div>';
 }).catch(function(e){el.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function saveReportConfig(){
 post('/api/report/config',{student_id:document.getElementById('rpStudent').value,
  telegram_enabled:document.getElementById('rpTgOn').checked,
  telegram_chat_id:document.getElementById('rpTgChat').value,
  telegram_token:document.getElementById('rpTgToken').value,
  email_enabled:document.getElementById('rpMailOn').checked,
  smtp_host:document.getElementById('rpHost').value,
  smtp_port:parseInt(document.getElementById('rpPort').value)||587,
  smtp_user:document.getElementById('rpUser').value,
  smtp_pass:document.getElementById('rpPass').value,
  smtp_from:document.getElementById('rpFrom').value,
  smtp_to:document.getElementById('rpTo').value,
  smtp_security:document.getElementById('rpSec').value,
  schedule_enabled:document.getElementById('rpSched').checked,
  weekday:parseInt(document.getElementById('rpWeekday').value),
  send_time:document.getElementById('rpTime').value})
 .then(function(){alert('Đã lưu cấu hình báo cáo (token/mật khẩu đã mã hoá)');renderParent()})
 .catch(function(e){alert(e.message)});
}
function sendReport(kind,channel){
 var box=document.getElementById('rpResult');
 box.innerHTML='<p class="mut">Đang gửi…</p>';
 post('/api/report/send',{kind:kind,channel:channel}).then(function(r){
  box.innerHTML=r.results.map(function(x){
   return '<div class="notice '+(x.ok?'blue':'')+'"><b>'+esc(x.channel)+':</b> '+esc(x.message)+'</div>'}).join('')+
   '<pre>'+esc(r.text)+'</pre>';
  setTimeout(renderParent,4000);
 }).catch(function(e){box.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function previewReport(){
 api('/api/report/preview?student_id='+encodeURIComponent(document.getElementById('rpStudent').value))
 .then(function(r){document.getElementById('rpResult').innerHTML='<pre>'+esc(r.text)+'</pre>'})
 .catch(function(e){alert(e.message)});
}

/* ---------- v0.4: Lớp học giáo viên + bài giao ---------- */
var curClassId='';
function renderClass(){
 var el=document.getElementById('tab-class');
 el.innerHTML=
 '<div class="card"><h2>Học sinh: vào lớp / làm bài giao</h2>'+
 '<div class="row"><div><label>Mã lớp giáo viên cấp</label><input id="joinCode" placeholder="LOP-XXXXXX"></div>'+
 '<div><label>Tên của em</label><input id="joinName" value="'+esc((curStudent()||{}).name||'')+'"></div>'+
 '<button class="btn fix" onclick="joinClass()">Vào lớp</button></div><div id="joinResult"></div>'+
 '<h3>Làm bài bằng mã bài</h3><div class="row"><div><label>Mã bài (BAI-XXXXXX hoặc mã điện thoại QDOT1.…)</label>'+
 '<input id="assignCode" placeholder="Dán mã bài giáo viên cấp"></div>'+
 '<button class="btn fix" onclick="startAssignmentByCode()">Bắt đầu làm bài</button></div>'+
 '<p class="mut">Bài giao chấm thang 10 như thi thử (không xem đáp án giữa chừng), nộp xong giáo viên thấy điểm trong lớp.</p></div>'+
 '<div id="teacherBox"></div>';
 renderTeacher();
}
function joinClass(){
 post('/api/class/join',{class_code:document.getElementById('joinCode').value,
  name:document.getElementById('joinName').value,student_id:studentId})
 .then(function(r){
  studentId=r.student.id;localStorage.setItem('qdot-student',studentId);
  var list=r.assignments.map(function(a){
   return '<div class="itemrow"><div class="grow"><b>'+esc(a.title)+'</b> <span class="badge">'+esc(a.code)+'</span>'+
   '<br><span class="mut">'+esc(a.subject_name)+(a.topic_name?' — '+esc(a.topic_name):'')+' · '+a.count+' câu'+
   (a.minutes?' · '+a.minutes+' phút':'')+(a.due_date?' · hạn nộp '+esc(a.due_date):'')+'</span>'+
   (a.done?' <span class="badge ok">Đã nộp: '+a.score10+'/10</span>':' <span class="badge warn">Chưa nộp</span>')+'</div>'+
   '<button class="btn fix" onclick="startAssignment(\''+a.id+'\')">'+(a.done?'Làm lại':'Làm bài')+'</button></div>'}).join('');
  document.getElementById('joinResult').innerHTML='<div class="notice blue">Đã vào lớp <b>'+esc(r.class.name)+
   '</b> với hồ sơ <b>'+esc(r.student.name)+'</b>.</div>'+(list||'<p class="mut">Lớp chưa có bài giao nào.</p>');
  loadBoot();
 }).catch(function(e){alert(e.message)});
}
function startAssignment(id){
 post('/api/assignment/start',{assignment_id:id,student_id:studentId}).then(startAssignmentSession)
 .catch(function(e){alert(e.message)});
}
function startAssignmentByCode(){
 var code=document.getElementById('assignCode').value.trim();
 if(!code){alert('Nhập mã bài trước nhé');return}
 post('/api/assignment/start',{code:code,student_id:studentId,
  name:document.getElementById('joinName').value,
  class_code:document.getElementById('joinCode').value}).then(startAssignmentSession)
 .catch(function(e){alert(e.message)});
}
function startAssignmentSession(s){
 if(s.student_id){studentId=s.student_id;localStorage.setItem('qdot-student',studentId)}
 session={kind:s.kind,subject:s.subject,topic:s.topic,title:s.title,minutes:s.minutes,
  questions:s.questions,answers:{},self:{},checked:{},cur:0,startedAt:new Date(),deadline:null,
  assignment_id:s.assignment_id,assignment_code:s.assignment_code,class_id:s.class_id};
 if(s.minutes>0)session.deadline=Date.now()+s.minutes*60000;
 TABS.forEach(function(t){document.getElementById('tab-'+t[0]).classList.add('hidden')});
 renderRunner();startTimer();
}
function renderTeacher(){
 var box=document.getElementById('teacherBox');if(!box)return;
 if(!token){
  box.innerHTML='<div class="card"><h2>Giáo viên: quản lý lớp</h2>'+
  '<p class="mut">Tạo lớp, nhập danh sách học sinh, giao bài, xem điểm từng em và xuất CSV/Excel. Cần đăng nhập quản trị.</p>'+
  '<p><button class="btn" onclick="showTab(\'admin\')">Đăng nhập quản trị</button></p></div>';
  return;
 }
 box.innerHTML='<div class="card"><h2>Giáo viên: quản lý lớp</h2><p class="mut">Đang tải…</p></div>';
 api('/api/classes').then(function(r){
  var opts=r.classes.map(function(c){
   return '<option value="'+c.id+'"'+(c.id===curClassId?' selected':'')+'>'+esc(c.name)+' ('+esc(c.code)+' · '+c.members+' HS · '+c.assignments+' bài)</option>'}).join('');
  if(!curClassId&&r.classes.length)curClassId=r.classes[0].id;
  box.innerHTML=
  '<div class="card"><h2>Giáo viên: quản lý lớp</h2>'+
  '<div class="row"><div><label>Tên lớp mới</label><input id="newClassName" placeholder="Ví dụ: 9A1"></div>'+
  '<div><label>Giáo viên</label><input id="newClassTeacher" placeholder="Tên giáo viên"></div>'+
  '<button class="btn fix" onclick="createClass()">Tạo lớp</button></div>'+
  (r.classes.length?'<label>Chọn lớp</label><select id="classSel" onchange="curClassId=this.value;loadClassDetail()">'+opts+'</select>':'<p class="mut">Chưa có lớp nào.</p>')+
  '<div id="classDetail"></div></div>';
  if(curClassId)loadClassDetail();
 }).catch(function(e){box.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function createClass(){
 post('/api/classes',{name:document.getElementById('newClassName').value,
  teacher:document.getElementById('newClassTeacher').value})
 .then(function(cl){curClassId=cl.id;alert('Đã tạo lớp '+cl.name+' — mã lớp cho học sinh: '+cl.code);renderTeacher()})
 .catch(function(e){alert(e.message)});
}
function loadClassDetail(){
 var box=document.getElementById('classDetail');if(!box||!curClassId)return;
 box.innerHTML='<p class="mut">Đang tải lớp…</p>';
 api('/api/classes/detail?class_id='+encodeURIComponent(curClassId)).then(function(d){
  window._classDetail=d;
  var assigns=d.assignments.map(function(a){
   return '<div class="itemrow"><div class="grow"><b>'+esc(a.title)+'</b> <span class="badge">Mã bài '+esc(a.code)+'</span>'+
   '<br><span class="mut">'+esc(a.subject_name)+(a.topic_name?' — '+esc(a.topic_name):'')+' · '+a.count+' câu'+
   (a.minutes?' · '+a.minutes+' phút':'')+(a.due_date?' · hạn '+esc(a.due_date):'')+
   ' · đã nộp '+a.submitted_count+'/'+d.members.length+'</span>'+
   '<br><span class="mut">Mã bài điện thoại (dán vào app Android):</span> <input readonly value="'+esc(a.phone_code)+'" onclick="this.select()">'+
   '</div><button class="btn danger fix" onclick="deleteAssignment(\''+a.id+'\')">Xoá bài</button></div>'}).join('');
  var head='<tr><th>Học sinh</th><th>Bài đã làm</th><th>Điểm TB</th><th>Bài giao</th>'+
   d.assignments.map(function(a){return '<th>'+esc(a.title)+'</th>'}).join('')+'<th></th></tr>';
  var rows=d.members.map(function(m){
   var cells=d.assignments.map(function(a){
    var s=m.scores[a.id]||{};
    return '<td>'+(s.done?'<b>'+s.score10+'</b>'+(s.late?' <span class="badge bad">muộn</span>':'')+
     '<br><span class="mut">'+s.correct+'/'+s.total+' · '+s.tries+' lần</span>':'<span class="badge warn">Chưa nộp</span>')+'</td>'}).join('');
   return '<tr><td><b>'+esc(m.name)+'</b>'+(m.code?'<br><span class="mut">'+esc(m.code)+'</span>':'')+'</td>'+
   '<td>'+m.attempts+'</td><td>'+m.avg_score+'</td><td>'+m.assignments_done+'/'+m.assignments_total+'</td>'+cells+
   '<td><button class="btn danger" onclick="removeMember(\''+m.id+'\')">Xoá</button></td></tr>'}).join('');
  box.innerHTML=
  '<div class="notice blue">Lớp <b>'+esc(d.class.name)+'</b> · mã lớp cho học sinh: <b style="font-size:17px">'+esc(d.class.code)+'</b>'+
  (d.class.teacher?' · giáo viên '+esc(d.class.teacher):'')+'</div>'+
  '<h3>Học sinh ('+d.members.length+')</h3>'+
  '<div class="row"><div><label>Thêm tay: tên học sinh</label><input id="memberName" placeholder="Họ tên"></div>'+
  '<div><label>Mã học sinh (tuỳ chọn)</label><input id="memberCode" placeholder="HS01"></div>'+
  '<button class="btn fix" onclick="addMember()">Thêm</button></div>'+
  '<label>Nhập danh sách CSV (mỗi dòng: Tên,Mã học sinh — dán từ Excel hoặc chọn file)</label>'+
  '<textarea id="memberCSV" rows="4" placeholder="Nguyễn Văn An,HS01&#10;Trần Thị Bình,HS02"></textarea>'+
  '<div class="row"><button class="btn ghost" onclick="importMembers()">Nhập CSV đã dán</button>'+
  '<label class="fix" style="margin:0"><span class="btn ghost" style="display:inline-block">Chọn file CSV</span>'+
  '<input type="file" accept=".csv,.txt" class="hidden" onchange="importMembersFile(this)"></label></div>'+
  '<h3>Giao bài mới</h3>'+
  '<div class="row"><div><label>Tiêu đề</label><input id="asTitle" placeholder="Ví dụ: Bài tập cuối tuần"></div>'+
  '<div><label>Môn</label><select id="asSubject" onchange="document.getElementById(\'asTopic\').innerHTML=topicOptions(this.value)">'+
  '<option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select></div></div>'+
  '<label>Chuyên đề</label><select id="asTopic">'+topicOptions('toan')+'</select>'+
  '<div class="row"><div><label>Mức độ</label><select id="asLevel"><option value="">Trộn mức độ</option>'+
  '<option value="nhan-biet">Nhận biết</option><option value="thong-hieu">Thông hiểu</option>'+
  '<option value="van-dung">Vận dụng</option><option value="van-dung-cao">Vận dụng cao</option></select></div>'+
  '<div><label>Số câu</label><input id="asCount" type="number" value="10" min="1" max="50"></div>'+
  '<div><label>Thời gian (phút, 0 = không bấm giờ)</label><input id="asMinutes" type="number" value="0" min="0"></div>'+
  '<div><label>Hạn nộp</label><input id="asDue" type="date"></div></div>'+
  '<p><button class="btn" onclick="createAssignment()">Giao bài + tạo mã bài</button></p>'+
  '<h3>Bài đã giao ('+d.assignments.length+')</h3>'+(assigns||'<p class="mut">Chưa giao bài nào.</p>')+
  '<h3>Tiến độ & điểm từng em</h3>'+(rows?'<div style="overflow-x:auto"><table>'+head+rows+'</table></div>':'<p class="mut">Chưa có học sinh.</p>')+
  '<p><button class="btn" onclick="exportScores(\'csv\')">Xuất điểm CSV (mở Excel)</button> '+
  '<button class="btn ghost" onclick="exportScores(\'xlsx\')">Xuất điểm Excel .xlsx</button> '+
  '<button class="btn danger" onclick="deleteClass()">Xoá lớp</button></p>';
 }).catch(function(e){box.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function addMember(){
 post('/api/classes/members',{class_id:curClassId,name:document.getElementById('memberName').value,
  code:document.getElementById('memberCode').value})
 .then(function(r){alert(r.note);loadClassDetail();loadBoot()}).catch(function(e){alert(e.message)});
}
function removeMember(id){
 if(!confirm('Xoá học sinh khỏi lớp? Hồ sơ/tiến độ vẫn giữ.'))return;
 post('/api/classes/members',{class_id:curClassId,member_id:id,delete:true})
 .then(loadClassDetail).catch(function(e){alert(e.message)});
}
function importMembers(){
 post('/api/classes/import',{class_id:curClassId,csv:document.getElementById('memberCSV').value})
 .then(function(r){alert('Đã nhập CSV: thêm '+r.added+' học sinh, bỏ qua '+r.skipped+' (đã có trong lớp)');loadClassDetail();loadBoot()})
 .catch(function(e){alert(e.message)});
}
function importMembersFile(input){
 var f=input.files[0];if(!f)return;
 f.text().then(function(t){document.getElementById('memberCSV').value=t;importMembers()});
}
function createAssignment(){
 post('/api/assignments',{class_id:curClassId,title:document.getElementById('asTitle').value,
  subject:document.getElementById('asSubject').value,topic:document.getElementById('asTopic').value,
  level:document.getElementById('asLevel').value,count:parseInt(document.getElementById('asCount').value)||10,
  minutes:parseInt(document.getElementById('asMinutes').value)||0,
  due_date:document.getElementById('asDue').value})
 .then(function(a){alert('Đã giao bài "'+a.title+'" — mã bài: '+a.code+'\nHọc sinh nhập mã này trên máy/LAN, hoặc dán mã bài điện thoại vào app Android.');loadClassDetail()})
 .catch(function(e){alert(e.message)});
}
function deleteAssignment(id){
 if(!confirm('Xoá bài giao này? Điểm đã nộp vẫn nằm trong lịch sử học sinh.'))return;
 post('/api/assignments',{id:id,delete:true}).then(loadClassDetail).catch(function(e){alert(e.message)});
}
function deleteClass(){
 if(!confirm('Xoá lớp và các bài giao của lớp? Hồ sơ/tiến độ học sinh vẫn giữ.'))return;
 post('/api/classes/delete',{id:curClassId}).then(function(){curClassId='';renderTeacher()})
 .catch(function(e){alert(e.message)});
}
function exportScores(format){
 fetch('/api/classes/export?class_id='+encodeURIComponent(curClassId)+'&format='+format,
  {headers:{'X-Token':token}}).then(function(r){
   if(!r.ok)return r.json().then(function(j){throw new Error(j.error||'Lỗi xuất điểm')});
   return r.blob();
  }).then(function(blob){
   var a=document.createElement('a');a.href=URL.createObjectURL(blob);
   a.download='QuangDevOnThi10-diem-lop.'+format;a.click();
  }).catch(function(e){alert(e.message)});
}


/* ---------- v0.5 Phòng thi trực tuyến + Thi đấu 1-1 ---------- */
var arenaPoll=null,hostRoom=null,hostToken='',myDuel=null,hotSeat=null,arenaAns={};
function arenaTopicOptions(subject){
 return '<option value="">Tất cả chuyên đề</option>'+boot.topics.filter(function(t){return !subject||t.subject===subject})
 .map(function(t){return '<option value="'+t.id+'">'+esc(subjectName(t.subject))+' · '+esc(t.name)+'</option>'}).join('');
}
function arenaSubjectOptions(sel){
 return ['toan','van','anh'].map(function(s){return '<option value="'+s+'"'+(s===sel?' selected':'')+'>'+subjectName(s)+'</option>'}).join('');
}
function renderArena(){
 var st=curStudent();
 document.getElementById('tab-arena').innerHTML=
 '<div class="card"><h2>🏫 Phòng thi trực tuyến cùng mạng (giáo viên/chủ phòng)</h2>'+
 '<p class="mut">Tạo phòng mã 6 ký tự (cần đăng nhập quản trị), học sinh vào bằng mã + tên từ trình duyệt điện thoại/máy tính <b>cùng Wi-Fi</b> qua trang nhẹ <b>/phong</b> (quét QR), chủ phòng bấm bắt đầu đồng loạt, đồng hồ theo máy chủ, xếp hạng trực tiếp, hết giờ phòng tự đóng. Mã phòng chờ hết hạn sau 2 giờ.</p>'+
 '<div class="row"><div><label>Tên phòng</label><input id="rmTitle" placeholder="Ví dụ: Kiểm tra 15 phút Toán 9A1"></div>'+
 '<div><label>Môn</label><select id="rmSubject" onchange="document.getElementById(\'rmTopic\').innerHTML=arenaTopicOptions(this.value)">'+arenaSubjectOptions('toan')+'</select></div>'+
 '<div><label>Chuyên đề (khi tự chọn)</label><select id="rmTopic">'+arenaTopicOptions('toan')+'</select></div></div>'+
 '<div class="row"><div><label>Cấu trúc</label><select id="rmStructure"><option value="tuy-chon">Tự chọn số câu/chuyên đề</option>'+
 boot.exam_structures.map(function(x){return '<option value="'+x.id+'">Cấu trúc tham khảo '+esc(x.name)+'</option>'}).join('')+'</select></div>'+
 '<div><label>Số câu (tự chọn, 5–60)</label><input id="rmCount" type="number" value="20" min="5" max="60"></div>'+
 '<div><label>Thời gian (phút)</label><input id="rmMinutes" type="number" value="15" min="1" max="180"></div>'+
 '<div><label>Tối đa học sinh</label><input id="rmMax" type="number" value="40" min="2" max="60"></div></div>'+
 '<p style="margin-top:12px"><button class="btn ok" onclick="createRoom()">Tạo phòng thi</button></p><div id="hostBox"></div></div>'+
 '<div class="card"><h2>🎟 Vào phòng / nhận thách đấu bằng mã</h2>'+
 '<div class="row"><div><label>Mã 6 ký tự</label><input id="joinCode" maxlength="6" style="text-transform:uppercase" placeholder="Ví dụ: K7QX2M"></div>'+
 '<div class="fix" style="align-self:flex-end"><button class="btn" onclick="openJoin(\'code\')">Vào phòng thi</button> '+
 '<button class="btn ghost" onclick="openJoin(\'duel\')">Nhận thách đấu</button></div></div>'+
 '<p class="mut">Mở trang nhẹ /phong để nhập tên và làm bài — dùng được trên điện thoại cùng Wi-Fi, không cần hồ sơ.</p></div>'+
 '<div class="card"><h2>⚔️ Thi đấu 1-1 theo chuyên đề</h2>'+
 '<p class="mut">Hai người cùng bộ câu ngắn, từng câu bấm giờ đồng bộ máy chủ: đúng 100 điểm + thưởng tốc độ tối đa 100. Thắng +50 điểm thưởng, hòa +25, thua +10; huy hiệu theo trận thắng/điểm tích lũy.</p>'+
 '<div class="row"><div><label>Tên người thách đấu</label><input id="duName" value="'+esc(st?st.name:'')+'" placeholder="Tên của em"></div>'+
 '<div><label>Lớp (xếp hạng theo lớp)</label><input id="duClass" placeholder="Ví dụ: 9A1"></div>'+
 '<div><label>Môn</label><select id="duSubject" onchange="document.getElementById(\'duTopic\').innerHTML=arenaTopicOptions(this.value);document.getElementById(\'hsTopic\').innerHTML=arenaTopicOptions(this.value)">'+arenaSubjectOptions('toan')+'</select></div>'+
 '<div><label>Chuyên đề</label><select id="duTopic">'+arenaTopicOptions('toan')+'</select></div>'+
 '<div><label>Số câu (5–20)</label><input id="duCount" type="number" value="10" min="5" max="20"></div>'+
 '<div><label>Giây/câu</label><input id="duPerQ" type="number" value="30" min="10" max="120"></div></div>'+
 '<p style="margin-top:12px"><button class="btn ok" onclick="createDuel()">Tạo mã thách đấu (qua mạng)</button></p><div id="duelBox"></div>'+
 '<h3>Chơi cùng máy hai lượt luân phiên (không cần mạng)</h3>'+
 '<div class="row"><div><label>Người chơi 1</label><input id="hsName1" value="'+esc(st?st.name:'')+'"></div>'+
 '<div><label>Người chơi 2</label><input id="hsName2" placeholder="Tên bạn đấu"></div>'+
 '<div><label>Chuyên đề</label><select id="hsTopic">'+arenaTopicOptions('toan')+'</select></div></div>'+
 '<p style="margin-top:12px"><button class="btn" onclick="createHotSeat()">Bắt đầu đấu cùng máy</button></p><div id="hotBox"></div></div>'+
 '<div class="card"><h2>🏅 Bảng xếp hạng điểm thưởng (lớp/local)</h2><div id="arenaBoard">Đang tải…</div></div>'+
 '<div class="card"><h2>🧾 Nhật ký phòng/trận</h2><div id="arenaLog"><p class="mut">Cần đăng nhập quản trị để xem nhật ký phòng.</p></div></div>';
 loadArenaBoard('');loadArenaLog();
 if(hostRoom)renderHostRoom();
}
function openJoin(kind){
 var code=document.getElementById('joinCode').value.trim().toUpperCase();
 if(!code){alert('Nhập mã 6 ký tự');return}
 window.open('/phong?'+kind+'='+encodeURIComponent(code),'_blank');
}
function createRoom(){
 post('/api/rooms/create',{title:document.getElementById('rmTitle').value,
  subject:document.getElementById('rmSubject').value,topic:document.getElementById('rmTopic').value,
  structure:document.getElementById('rmStructure').value,
  count:parseInt(document.getElementById('rmCount').value)||20,
  minutes:parseInt(document.getElementById('rmMinutes').value)||15,
  max_people:parseInt(document.getElementById('rmMax').value)||40})
 .then(function(r){hostRoom=r.room;hostToken=r.host_token;renderHostRoom();startHostPoll()})
 .catch(function(e){alert(e.message)});
}
function startHostPoll(){
 if(arenaPoll)clearInterval(arenaPoll);
 arenaPoll=setInterval(function(){
  if(!hostRoom)return;
  api('/api/rooms/state?code='+hostRoom.code+'&host_token='+hostToken)
  .then(function(r){hostRoom=r.room;renderHostRoom()}).catch(function(){});
 },2000);
}
function rankingTable(rk){
 if(!rk||!rk.length)return '<p class="mut">Chưa có học sinh nào vào phòng.</p>';
 return '<table><tr><th>#</th><th>Học sinh</th><th>Trạng thái</th><th>Điểm</th><th>Đúng</th><th>Thời gian</th><th>Thưởng</th></tr>'+
 rk.map(function(p){return '<tr><td>'+p.rank+'</td><td>'+esc(p.name)+(p.class?' <span class="mut">('+esc(p.class)+')</span>':'')+'</td>'+
 '<td>'+(p.submitted?'<span class="badge ok">Đã nộp</span>':'<span class="badge warn">Chờ/đang làm</span>')+'</td>'+
 '<td>'+(p.submitted?'<b>'+p.score10+'</b>':'—')+'</td><td>'+(p.submitted?p.correct+'/'+p.total:'—')+'</td>'+
 '<td>'+(p.submitted?Math.floor(p.duration_sec/60)+':'+('0'+(p.duration_sec%60)).slice(-2):'—')+'</td>'+
 '<td>'+(p.reward?'+'+p.reward:'—')+'</td></tr>'}).join('')+'</table>';
}
function renderHostRoom(){
 var box=document.getElementById('hostBox');if(!box||!hostRoom)return;
 var rm=hostRoom,joinURL=location.origin+'/phong?code='+rm.code;
 var statusTxt=rm.status==='cho'?'Đang chờ học sinh vào':(rm.status==='dang-thi'?'Đang thi — còn '+Math.floor(rm.remaining_sec/60)+':'+('0'+(rm.remaining_sec%60)).slice(-2):'Đã kết thúc');
 box.innerHTML='<div class="notice blue"><div class="row"><div><b>'+esc(rm.title)+'</b> · '+esc(rm.subject_name)+' · '+
 rm.question_count+' câu · '+rm.minutes+' phút<br><span class="big">'+esc(rm.code)+'</span><br>'+
 '<span class="mut">Học sinh cùng Wi-Fi quét QR hoặc mở: '+esc(joinURL)+'<br>Trạng thái: <b>'+statusTxt+'</b> · '+rm.people+'/'+rm.max_people+' em · đã nộp '+rm.submitted_count+'</span></div>'+
 '<div class="fix"><img src="/api/rooms/qr?code='+rm.code+'" style="width:150px" alt="QR vào phòng"></div></div>'+
 '<p>'+(rm.status==='cho'?'<button class="btn ok" onclick="hostAction(\'start\')">▶ Bắt đầu đồng loạt</button> ':'')+
 (rm.status!=='ket-thuc'?'<button class="btn danger" onclick="hostAction(\'close\')">Đóng phòng</button>':'')+'</p></div>'+
 '<h3>Bảng xếp hạng trực tiếp</h3>'+rankingTable(rm.ranking);
}
function hostAction(action){
 if(action==='close'&&!confirm('Đóng phòng ngay? Em chưa nộp tính 0 điểm.'))return;
 post('/api/rooms/'+action,{code:hostRoom.code,host_token:hostToken})
 .then(function(r){hostRoom=r.room;renderHostRoom();loadArenaLog()}).catch(function(e){alert(e.message)});
}
/* câu hỏi thi đấu trong giao diện chính (câu ngắn chấm tự động) */
function aqBody(q){
 var ans=arenaAns[q.id],h=passageHTML(q)+'<p style="font-size:16px;white-space:pre-wrap">'+esc(q.question)+'</p>';
 if(isMCType(q.type)){
  h+=q.options.map(function(o,i){return '<button class="opt'+(String(ans)===String(i)?' sel':'')+'" onclick="aqSet(\''+i+'\')">'+esc(o)+'</button>'}).join('');
 }else if(q.type==='dung-sai'){
  var ds=String(ans||'').split('');
  h+=(q.items||[]).map(function(it,i){return '<div class="itemrow"><div class="grow"><b>'+(i+1)+'.</b> '+esc(it)+'</div>'+
   '<button class="btn dsbtn '+(ds[i]==='D'?'':'ghost')+'" onclick="aqDS('+i+',\'D\')">Đúng</button>'+
   '<button class="btn dsbtn '+(ds[i]==='S'?'danger':'ghost')+'" onclick="aqDS('+i+',\'S\')">Sai</button></div>'}).join('');
 }else if(q.type==='ghep-noi'||q.type==='sap-xep'){
  var els=q.type==='sap-xep'?((q.items&&q.items.length)?q.items:q.options):q.items;
  var pairs=String(ans||'').split(',');
  h+=els.map(function(it,i){
   var opts='<option value="-1">— Chọn —</option>'+(q.type==='sap-xep'?els:q.options).map(function(o,j){
    return '<option value="'+j+'"'+(String(pairs[i])===String(j)?' selected':'')+'>'+esc(o)+'</option>'}).join('');
   return '<div class="itemrow"><div class="grow"><b>'+(i+1)+'.</b> '+esc(it)+'</div><select onchange="aqPair('+i+',this.value)">'+opts+'</select></div>'}).join('');
 }else if(q.type==='dien-khuyet'){
  var vals=String(ans||'').split(';;');
  for(var i=0;i<(q.blanks||1);i++)h+='<div class="blankrow"><span class="badge fix">Chỗ trống '+(i+1)+'</span><input value="'+esc(vals[i]||'')+'" oninput="aqBlank('+i+',this.value)"></div>';
 }else{
  h+='<input placeholder="Nhập đáp án…" value="'+esc(ans||'')+'" oninput="arenaAns[\''+q.id+'\']=this.value">';
 }
 return h;
}
function aqCurQ(){return hotSeat?hotSeat.questions[hotSeat.cur]:myDuel.duel.question}
function aqSet(v){arenaAns[aqCurQ().id]=v;if(hotSeat)renderHotSeat();else renderDuelBox()}
function aqDS(i,v){var q=aqCurQ(),a=String(arenaAns[q.id]||'').split('');
 while(a.length<(q.items||[]).length)a.push('-');a[i]=v;arenaAns[q.id]=a.join('');aqSet(arenaAns[q.id])}
function aqPair(i,v){var q=aqCurQ(),a=String(arenaAns[q.id]||'').split(',');
 var n=q.type==='sap-xep'?((q.items&&q.items.length)?q.items:q.options).length:(q.items||[]).length;
 while(a.length<n)a.push('-1');a[i]=v;arenaAns[q.id]=a.join(',');aqSet(arenaAns[q.id])}
function aqBlank(i,v){var q=aqCurQ(),a=String(arenaAns[q.id]||'').split(';;');
 while(a.length<(q.blanks||1))a.push('');a[i]=v;arenaAns[q.id]=a.join(';;')}
function createDuel(){
 post('/api/duels/create',{name:document.getElementById('duName').value,
  class:document.getElementById('duClass').value,subject:document.getElementById('duSubject').value,
  topic:document.getElementById('duTopic').value,count:parseInt(document.getElementById('duCount').value)||10,
  per_question_sec:parseInt(document.getElementById('duPerQ').value)||30})
 .then(function(r){myDuel={code:r.code,player_id:r.player_id,token:r.token,duel:r.duel};arenaAns={};
  renderDuelBox();
  if(arenaPoll)clearInterval(arenaPoll);
  arenaPoll=setInterval(pollDuel,1500);})
 .catch(function(e){alert(e.message)});
}
function pollDuel(){
 if(!myDuel)return;
 api('/api/duels/state?code='+myDuel.code+'&player_id='+myDuel.player_id+'&token='+myDuel.token)
 .then(function(r){var old=myDuel.duel;myDuel.duel=r.duel;
  if(!old||old.status!==r.duel.status||old.round!==r.duel.round||r.duel.status!=='dang-dau')renderDuelBox();
  else{var t=document.getElementById('duelTimer');if(t)t.textContent=r.duel.remaining_sec+'s';
   var m=document.getElementById('duelMeta');if(m)m.innerHTML=duelMeta();}
 }).catch(function(){});
}
function duelMeta(){
 return myDuel.duel.players.map(function(p){return '<span class="badge '+(p.is_me?'ok':'')+'">'+esc(p.name)+(p.is_me?' (em)':'')+': <b>'+p.score+'</b> · đúng '+p.correct+'</span>'}).join(' ');
}
function renderDuelBox(){
 var box=document.getElementById('duelBox');if(!box||!myDuel)return;
 var d=myDuel.duel;
 if(d.status==='cho'){
  box.innerHTML='<div class="notice blue" style="text-align:center">Mã thách đấu<br><span class="big">'+esc(d.code)+'</span><br>'+
  '<span class="mut">Bạn đấu cùng Wi-Fi mở '+esc(location.origin+'/phong?duel='+d.code)+' hoặc nhập mã ở mục trên. Mã hết hạn sau 30 phút nếu chưa ai nhận.</span></div>';
  return;
 }
 if(d.status==='dang-dau'){
  var q=d.question;
  box.innerHTML='<div class="row"><div><h3>Câu '+(d.round+1)+'/'+d.question_count+'</h3><span id="duelMeta">'+duelMeta()+'</span></div>'+
  '<div class="fix timer" id="duelTimer">'+d.remaining_sec+'s</div></div>'+
  '<span class="badge">'+esc(q.topic_name)+'</span><span class="badge warn">'+levelName(q.level)+'</span>'+aqBody(q)+
  (d.i_answered?'<div class="notice blue">Đã gửi đáp án, chờ đối thủ/hết giờ câu…</div>'
   :'<p style="margin-top:12px"><button class="btn ok" onclick="answerDuel()">Gửi đáp án</button></p>');
  return;
 }
 var me=d.players.filter(function(p){return p.is_me})[0]||{};
 box.innerHTML='<div class="notice blue" style="text-align:center"><h3>'+(d.winner?(d.winner===me.name?'🏆 Em thắng!':'Thua rồi — cố lên!'):'🤝 Hòa!')+'</h3>'+
 '<p>'+duelMeta()+'</p>'+(me.reward?'<span class="badge ok">+'+me.reward+' điểm thưởng</span>':'')+'</div>'+
 (d.history||[]).map(function(x,i){return '<p><b>Câu '+(i+1)+':</b> '+esc(d.players[0].name)+' '+x.p0.points+' điểm · '+
  esc(d.players[1].name)+' '+x.p1.points+' điểm · đáp án <b>'+esc(formatAnswer(x.question,x.answer))+'</b></p>'}).join('');
 loadArenaBoard('');
}
function answerDuel(){
 var d=myDuel.duel;
 post('/api/duels/answer',{code:myDuel.code,player_id:myDuel.player_id,token:myDuel.token,
  round:d.round,given:arenaAns[d.question.id]||''})
 .then(function(r){myDuel.duel=r.duel;renderDuelBox()}).catch(function(e){alert(e.message);pollDuel()});
}
/* hot-seat: người 1 làm hết bộ câu (bấm giờ từng câu), rồi người 2 cùng bộ câu */
function createHotSeat(){
 post('/api/duels/hotseat',{name1:document.getElementById('hsName1').value,
  name2:document.getElementById('hsName2').value,class:document.getElementById('duClass').value,
  subject:document.getElementById('duSubject').value,topic:document.getElementById('hsTopic').value,
  count:parseInt(document.getElementById('duCount').value)||10,
  per_question_sec:parseInt(document.getElementById('duPerQ').value)||30})
 .then(function(r){hotSeat={id:r.id,token:r.token,names:r.names,questions:r.questions,
  perQ:r.per_question_sec,turn:0,cur:0,answers:[[],[]],startedAt:Date.now()};arenaAns={};renderHotSeat()})
 .catch(function(e){alert(e.message)});
}
function renderHotSeat(){
 var box=document.getElementById('hotBox');if(!box||!hotSeat)return;
 var q=hotSeat.questions[hotSeat.cur];
 box.innerHTML='<div class="notice blue"><b>Lượt của '+esc(hotSeat.names[hotSeat.turn])+'</b> · câu '+(hotSeat.cur+1)+'/'+hotSeat.questions.length+
 ' · tối đa '+hotSeat.perQ+' giây/câu (đồng hồ trình duyệt đo)'+(hotSeat.turn===0?' · người chơi 2 quay mặt đi nhé!':'')+'</div>'+
 '<span class="badge">'+esc(q.topic_name)+'</span><span class="badge warn">'+levelName(q.level)+'</span>'+aqBody(q)+
 '<p style="margin-top:12px"><button class="btn ok" onclick="hotNext()">'+
 (hotSeat.cur>=hotSeat.questions.length-1?(hotSeat.turn===0?'Xong lượt 1 — chuyển máy':'Nộp cả hai lượt, chấm điểm'):'Câu tiếp →')+'</button></p>';
}
function hotNext(){
 var q=hotSeat.questions[hotSeat.cur];
 var used=Math.min(hotSeat.perQ,Math.round((Date.now()-hotSeat.startedAt)/1000));
 hotSeat.answers[hotSeat.turn][hotSeat.cur]={given:arenaAns[q.id]||'',used_sec:used};
 if(hotSeat.cur<hotSeat.questions.length-1){hotSeat.cur++;hotSeat.startedAt=Date.now();renderHotSeat();return}
 if(hotSeat.turn===0){
  hotSeat.turn=1;hotSeat.cur=0;arenaAns={};hotSeat.startedAt=Date.now();
  alert('Chuyển máy cho '+hotSeat.names[1]+' — cùng bộ câu, bấm OK để bắt đầu lượt 2.');
  renderHotSeat();return;
 }
 var hs=hotSeat;hotSeat=null;
 post('/api/duels/hotseat/submit',{id:hs.id,token:hs.token,answers:hs.answers})
 .then(function(r){
  document.getElementById('hotBox').innerHTML='<div class="notice blue" style="text-align:center"><h3>'+
  (r.winner?'🏆 '+esc(r.winner)+' thắng!':'🤝 Hòa!')+'</h3><p>'+esc(r.names[0])+': <b>'+r.scores[0]+'</b> điểm (đúng '+r.corrects[0]+', +'+r.rewards[0]+' thưởng) · '+
  esc(r.names[1])+': <b>'+r.scores[1]+'</b> điểm (đúng '+r.corrects[1]+', +'+r.rewards[1]+' thưởng)</p></div>'+
  r.detail.map(function(x,i){return '<p><b>Câu '+(i+1)+':</b> '+esc(r.names[0])+' '+x.p0.points+' · '+esc(r.names[1])+' '+x.p1.points+
   ' · đáp án <b>'+esc(formatAnswer(x.question,x.answer))+'</b></p>'}).join('');
  loadArenaBoard('');
 }).catch(function(e){alert(e.message)});
}
function loadArenaBoard(cls){
 api('/api/arena/leaderboard'+(cls?'?class='+encodeURIComponent(cls):'')).then(function(r){
  var el=document.getElementById('arenaBoard');if(!el)return;
  var filter='<div class="row"><div><label>Lọc theo lớp</label><select onchange="loadArenaBoard(this.value)">'+
   '<option value="">Tất cả</option>'+r.classes.map(function(c){return '<option value="'+esc(c)+'"'+(c===cls?' selected':'')+'>'+esc(c)+'</option>'}).join('')+'</select></div></div>';
  el.innerHTML=filter+(r.leaderboard.length?'<table><tr><th>#</th><th>Học sinh</th><th>Lớp</th><th>Điểm thưởng</th><th>Thắng/Trận</th><th>Huy hiệu</th></tr>'+
   r.leaderboard.map(function(p,i){return '<tr><td>'+(i+1)+'</td><td>'+esc(p.name)+'</td><td>'+esc(p.class||'—')+'</td><td><b>'+p.points+'</b></td><td>'+p.wins+'/'+p.games+'</td><td>'+p.badges.map(function(b){return '<span class="badge">'+esc(b)+'</span>'}).join('')+'</td></tr>'}).join('')+'</table>'
   :'<p class="mut">Chưa có điểm thưởng — thi phòng hoặc đấu 1-1 để tích lũy.</p>');
 }).catch(function(){});
}
function loadArenaLog(){
 if(!token)return;
 api('/api/rooms/list').then(function(r){
  var el=document.getElementById('arenaLog');if(!el)return;
  var log=(r.log||[]).slice().reverse();
  el.innerHTML=log.length?'<table><tr><th>Thời gian</th><th>Mã</th><th>Loại</th><th>Sự kiện</th><th>Chi tiết</th></tr>'+
   log.slice(0,30).map(function(x){return '<tr><td>'+esc(new Date(x.at).toLocaleString('vi-VN'))+'</td><td>'+esc(x.code)+'</td><td>'+esc(x.kind)+'</td><td>'+esc(x.event)+'</td><td>'+esc(x.detail||'')+'</td></tr>'}).join('')+'</table>'
   :'<p class="mut">Chưa có phòng/trận nào.</p>';
 }).catch(function(){});
}


/* ---------- v0.6: Chấm bài văn theo tiêu chí (Gemini / offline) ---------- */
var essayData=null, essayHistory=[];
function renderEssay(){
 var el=document.getElementById('tab-essay');
 el.innerHTML='<div class="card"><h2>✍️ Chấm bài văn theo tiêu chí</h2>'+
 '<div class="notice blue">Dán/viết bài nghị luận hoặc đoạn văn, chọn đề rồi chấm theo 5 tiêu chí: '+
 '<b>nội dung, cấu trúc, dẫn chứng, diễn đạt, chính tả</b> (thang 10).<br>'+
 '• <b>Gemini AI</b>: cần API key tự nhập (mục Trợ lý AI, lưu mã hoá trên máy) + mạng — chấm sâu từng tiêu chí, gợi ý sửa từng đoạn, bài mẫu cải thiện.<br>'+
 '• <b>Offline</b>: không cần key/mạng — chấm theo rubric tự chấm bên dưới + kiểm tra độ dài/cấu trúc/dẫn chứng/chính tả cơ bản. Điểm tham khảo để tự sửa bài.</div>'+
 '<div id="essayForm"><p class="mut">Đang tải đề mẫu…</p></div><div id="essayResult"></div></div>'+
 '<div class="card"><h2>Lịch sử bài văn đã chấm</h2><div id="essayHist"><p class="mut">Đang tải…</p></div></div>';
 api('/api/essay/prompts').then(function(r){
  essayData=r;
  var opts=r.prompts.map(function(p){return '<option value="'+p.id+'">'+esc(r.kinds[p.kind])+' — '+esc(p.title)+' ('+esc(p.words)+')</option>'}).join('');
  var rubric=r.criteria.map(function(c){
   return '<div style="margin:8px 0"><b>'+esc(c.name)+'</b> <span class="badge">tối đa '+c.max+' điểm</span> <span class="mut">'+esc(c.desc)+'</span>'+
    c.rubric.map(function(item,i){return '<label style="display:block;font-weight:400;color:var(--ink)"><input type="checkbox" class="essayRubric" data-crit="'+c.id+'" data-idx="'+i+'" style="width:auto"> '+esc(item)+'</label>'}).join('')+'</div>'}).join('');
  document.getElementById('essayForm').innerHTML=
   '<p>Trạng thái Gemini: <b>'+(r.gemini_set?'Đã có API key ✓':'Chưa có API key — chấm offline được ngay, hoặc nhập key ở mục Trợ lý AI')+'</b></p>'+
   '<label>Đề mẫu</label><select id="essayPrompt" onchange="essayPickPrompt()">'+opts+'<option value="">— Tự nhập đề khác —</option></select>'+
   '<label>Đề bài</label><textarea id="essayPromptText" rows="2"></textarea>'+
   '<label>Dạng bài</label><select id="essayKind">'+
   '<option value="nghi-luan-xa-hoi">Nghị luận xã hội</option><option value="nghi-luan-van-hoc">Nghị luận văn học</option><option value="doan-van">Đoạn văn (khoảng 200 chữ)</option></select>'+
   '<label>Bài làm của em (<span id="essayWords">0</span> chữ)</label>'+
   '<textarea id="essayText" rows="14" placeholder="Dán hoặc viết bài văn tại đây… Chia đoạn bằng dòng trống/Enter." oninput="document.getElementById(\'essayWords\').textContent=this.value.trim()?this.value.trim().split(/\\s+/).length:0"></textarea>'+
   '<h3>Rubric tự chấm (tick trung thực — dùng cho chấm offline)</h3>'+rubric+
   '<p><button class="btn" onclick="gradeEssay(\'gemini\')">🤖 Chấm bằng Gemini AI</button> '+
   '<button class="btn ok" onclick="gradeEssay(\'offline\')">📋 Chấm offline theo rubric</button></p>'+
   '<p class="mut">Bài + điểm được lưu vào tiến độ của học sinh đang chọn. Lỗi key/mạng sẽ báo rõ, không tự đổi sang offline.</p>';
  essayPickPrompt();
 }).catch(function(e){document.getElementById('essayForm').innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
 loadEssayHistory();
}
function essayPickPrompt(){
 if(!essayData)return;
 var id=document.getElementById('essayPrompt').value;
 for(var i=0;i<essayData.prompts.length;i++){var p=essayData.prompts[i];
  if(p.id===id){document.getElementById('essayPromptText').value=p.text;
   document.getElementById('essayKind').value=p.kind;return}}
}
function gradeEssay(mode){
 if(!studentId){alert('Chọn hồ sơ học sinh ở góc trên trước nhé');return}
 var rubric={};
 document.querySelectorAll('.essayRubric').forEach(function(cb){
  if(!rubric[cb.dataset.crit])rubric[cb.dataset.crit]=[];
  rubric[cb.dataset.crit][parseInt(cb.dataset.idx)]=cb.checked});
 var box=document.getElementById('essayResult');
 box.innerHTML='<p class="mut">'+(mode==='gemini'?'Đang gửi bài cho Gemini chấm (cần mạng)…':'Đang chấm offline…')+'</p>';
 post('/api/essay/grade',{student_id:studentId,kind:document.getElementById('essayKind').value,
  prompt_id:document.getElementById('essayPrompt').value,
  prompt:document.getElementById('essayPromptText').value,
  essay:document.getElementById('essayText').value,mode:mode,self_rubric:rubric})
 .then(function(r){box.innerHTML=essayGradeHTML(r.grade);loadEssayHistory();box.scrollIntoView({behavior:'smooth'})})
 .catch(function(e){box.innerHTML='<div class="notice"><b>Chưa chấm được:</b> '+esc(e.message)+
  (mode==='gemini'?' <button class="btn ghost" onclick="showTab(\'ai\')">Mở mục Trợ lý AI nhập key</button>':'')+'</div>'});
}
function essayGradeHTML(g){
 var rows=g.criteria.map(function(c){
  var pct=c.max?Math.round(c.score/c.max*100):0;
  return '<tr><td><b>'+esc(c.name)+'</b><br><span class="mut">'+esc(c.comment)+'</span></td>'+
   '<td style="white-space:nowrap"><b>'+c.score+'</b>/'+c.max+
   '<div style="background:var(--sky);height:8px;border-radius:4px;width:110px"><div style="background:var(--blue);height:8px;border-radius:4px;width:'+pct+'%"></div></div></td></tr>'}).join('');
 var h='<div class="notice blue" style="text-align:center"><span class="big">'+g.total10+'/10</span><br>'+
  (g.source==='gemini'?'🤖 Gemini chấm theo tiêu chí':'📋 Chấm offline theo rubric')+
  ' · '+g.word_count+' chữ · '+g.paragraph_count+' đoạn · '+g.sentence_count+' câu</div>'+
  '<table><tr><th>Tiêu chí & nhận xét</th><th>Điểm</th></tr>'+rows+'</table>'+
  '<p><b>Nhận xét chung:</b> '+esc(g.comment)+'</p>';
 if(g.strengths&&g.strengths.length)h+='<p><b>Điểm mạnh:</b></p><ul>'+g.strengths.map(function(x){return '<li>'+esc(x)+'</li>'}).join('')+'</ul>';
 if(g.improvements&&g.improvements.length)h+='<p><b>Cần sửa:</b></p><ul>'+g.improvements.map(function(x){return '<li>'+esc(x)+'</li>'}).join('')+'</ul>';
 if(g.checks&&g.checks.length)h+='<p><b>Kiểm tra cơ bản:</b></p><ul>'+g.checks.map(function(x){return '<li>'+esc(x)+'</li>'}).join('')+'</ul>';
 if(g.paragraph_tips&&g.paragraph_tips.length)h+='<p><b>Gợi ý sửa từng đoạn:</b></p><ul>'+
  g.paragraph_tips.map(function(t){return '<li><b>Đoạn '+t.paragraph+':</b> '+esc(t.tip)+'</li>'}).join('')+'</ul>';
 if(g.improved_essay)h+='<h3>Bài mẫu cải thiện</h3><div class="passage" style="white-space:pre-wrap">'+esc(g.improved_essay)+'</div>';
 if(g.note)h+='<p class="mut">'+esc(g.note)+'</p>';
 return h;
}
function loadEssayHistory(){
 var box=document.getElementById('essayHist');if(!box)return;
 if(!studentId){box.innerHTML='<p class="mut">Chọn hồ sơ học sinh để xem lịch sử bài văn.</p>';return}
 api('/api/essay/history?student_id='+encodeURIComponent(studentId)).then(function(r){
  essayHistory=r.history||[];
  box.innerHTML=essayHistory.length?essayHistory.map(function(rec,i){
   return '<p><b>'+rec.grade.total10+'/10</b> '+(rec.grade.source==='gemini'?'🤖 Gemini':'📋 Offline')+
    ' · '+esc(new Date(rec.created_at).toLocaleString('vi-VN'))+'<br><span class="mut">'+esc(rec.prompt)+'</span><br>'+
    '<button class="btn ghost" onclick="viewEssayHistory('+i+')">Xem lại bài + nhận xét</button> '+
    '<button class="btn danger" onclick="deleteEssayHistory(\''+rec.id+'\')">Xoá</button></p>'}).join('')
   :'<p class="mut">Chưa có bài văn nào được chấm.</p>';
 }).catch(function(e){box.innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function viewEssayHistory(i){
 var rec=essayHistory[i];if(!rec)return;
 document.getElementById('essayResult').innerHTML='<h3>Bài đã chấm: '+esc(rec.prompt)+'</h3>'+
  '<div class="passage" style="white-space:pre-wrap">'+esc(rec.essay)+'</div>'+essayGradeHTML(rec.grade);
 document.getElementById('essayResult').scrollIntoView({behavior:'smooth'});
}
function deleteEssayHistory(id){
 if(!confirm('Xoá bài văn này khỏi lịch sử?'))return;
 post('/api/essay/delete',{student_id:studentId,id:id}).then(loadEssayHistory).catch(function(e){alert(e.message)});
}

/* ---------- v0.6: Luyện nói tiếng Anh (TTS + nhận dạng giọng nói) ---------- */
var speakData=null,speakRec=null,speakListening=false;
function renderSpeak(){
 var el=document.getElementById('tab-speak');
 var supported=!!(window.SpeechRecognition||window.webkitSpeechRecognition);
 el.innerHTML='<div class="card"><h2>🎤 Luyện nói tiếng Anh</h2>'+
 '<div class="notice blue">Nghe câu mẫu bằng giọng đọc (TTS), bấm <b>Ghi âm</b> rồi đọc theo — app so khớp từng từ, chấm % và chỉ từ cần luyện lại.<br>'+
 '• Quyền <b>micro chỉ xin khi bấm Ghi âm</b>. App <b>không lưu bản ghi</b> và không gửi bản ghi đi đâu; giọng nói chỉ đi tới <b>dịch vụ nhận dạng của trình duyệt</b> (Chrome/Edge thường cần mạng), máy chủ chỉ nhận văn bản để chấm.<br>'+
 '• Nhận dạng giọng nói thường chỉ chạy trên <b>Chrome/Edge</b> và có thể bị chặn khi mở qua địa chỉ mạng nội bộ (http://IP:8796) — hãy mở trên máy tính tại <b>http://127.0.0.1:8796</b>. Không hỗ trợ thì vẫn nghe TTS đọc theo và tự gõ lại câu đã đọc để chấm.</div>'+
 (supported?'':'<div class="notice">Trình duyệt này chưa hỗ trợ nhận dạng giọng nói (Web Speech Recognition). Hãy dùng Chrome/Edge trên máy tính, hoặc luyện đọc theo TTS rồi gõ lại câu em vừa đọc vào ô bên dưới để chấm.</div>')+
 '<div id="speakForm"><p class="mut">Đang tải câu mẫu…</p></div><div id="speakResult"></div></div>'+
 '<div class="card"><h2>Lịch sử luyện nói gần đây</h2><div id="speakHist"></div></div>';
 api('/api/speaking/items?student_id='+encodeURIComponent(studentId||'')).then(function(r){
  speakData=r;
  document.getElementById('speakForm').innerHTML=
   '<div class="row"><div><label>Chủ đề</label><select id="speakTopic" onchange="speakFillItems()"><option value="">Tất cả chủ đề</option>'+
   r.topics.map(function(t){return '<option>'+esc(t)+'</option>'}).join('')+'</select></div>'+
   '<div><label>Câu/đoạn mẫu</label><select id="speakItem" onchange="speakShowItem()"></select></div></div>'+
   '<div id="speakText"></div>'+
   '<label>Hoặc tự nhập câu tiếng Anh của em</label><input id="speakCustom" placeholder="Ví dụ: I want to speak English fluently.">'+
   '<p><button class="btn ghost" onclick="speakPlay(0.75)">🔊 Nghe chậm</button> '+
   '<button class="btn ghost" onclick="speakPlay(1)">🔊 Nghe tốc độ thường</button> '+
   '<button class="btn danger" id="speakRecBtn" onclick="speakRecord()">🎤 Ghi âm & đọc theo</button></p>'+
   '<label>Máy nghe được (sửa lại nếu nhận dạng sai, hoặc tự gõ câu đã đọc)</label>'+
   '<textarea id="speakHeard" rows="2" placeholder="Văn bản nhận dạng sẽ hiện tại đây…"></textarea>'+
   '<p><button class="btn ok" onclick="speakScore()">✔ Chấm phát âm</button></p>';
  speakFillItems();speakShowHistory();
 }).catch(function(e){document.getElementById('speakForm').innerHTML='<div class="notice">'+esc(e.message)+'</div>'});
}
function speakFillItems(){
 var topic=document.getElementById('speakTopic').value;
 var items=speakData.items.filter(function(it){return !topic||it.topic===topic});
 document.getElementById('speakItem').innerHTML=items.map(function(it){
  return '<option value="'+it.id+'">'+esc(it.topic)+' — '+esc(it.title)+'</option>'}).join('');
 speakShowItem();
}
function speakCurrentItem(){
 var id=document.getElementById('speakItem').value;
 for(var i=0;i<speakData.items.length;i++)if(speakData.items[i].id===id)return speakData.items[i];
 return null;
}
function speakTargetText(){
 var custom=document.getElementById('speakCustom').value.trim();
 if(custom)return custom;
 var it=speakCurrentItem();return it?it.text:'';
}
function speakShowItem(){
 var it=speakCurrentItem();if(!it)return;
 document.getElementById('speakText').innerHTML='<div class="passage"><b style="font-size:18px">'+esc(it.text)+'</b>'+
  '<br><span class="mut">'+esc(it.vi)+'</span></div>';
 document.getElementById('speakHeard').value='';
 document.getElementById('speakResult').innerHTML='';
}
function speakPlay(rate){speakEN(speakTargetText(),rate)}
function speakRecord(){
 var SR=window.SpeechRecognition||window.webkitSpeechRecognition;
 if(!SR){alert('Trình duyệt chưa hỗ trợ nhận dạng giọng nói. Dùng Chrome/Edge tại http://127.0.0.1:8796, hoặc nghe TTS đọc theo rồi gõ lại câu đã đọc để chấm.');return}
 if(speakListening&&speakRec){speakRec.stop();return}
 speakRec=new SR();speakRec.lang='en-US';speakRec.interimResults=true;speakRec.continuous=false;
 var btn=document.getElementById('speakRecBtn'),heard=document.getElementById('speakHeard');
 speakRec.onstart=function(){speakListening=true;btn.textContent='⏹ Đang nghe… bấm để dừng';heard.value=''};
 speakRec.onresult=function(ev){
  var txt='';for(var i=0;i<ev.results.length;i++)txt+=ev.results[i][0].transcript;
  heard.value=txt;
  if(ev.results[ev.results.length-1].isFinal)speakScore();
 };
 speakRec.onerror=function(ev){
  var msg={'not-allowed':'Chưa được cấp quyền micro — bấm biểu tượng micro/khoá trên thanh địa chỉ để cho phép, rồi thử lại.',
   'no-speech':'Không nghe thấy tiếng nói — đọc to, rõ, gần micro hơn rồi thử lại.',
   'audio-capture':'Không tìm thấy micro — kiểm tra micro của máy/tai nghe.',
   'network':'Dịch vụ nhận dạng cần mạng mà mạng đang lỗi — kiểm tra Internet rồi thử lại.',
   'aborted':'Đã dừng ghi âm.'}[ev.error]||('Lỗi nhận dạng: '+ev.error);
  document.getElementById('speakResult').innerHTML='<div class="notice">'+esc(msg)+'</div>';
 };
 speakRec.onend=function(){speakListening=false;btn.textContent='🎤 Ghi âm & đọc theo'};
 try{speakRec.start()}catch(e){alert('Không bắt đầu ghi âm được: '+e.message)}
}
function speakScore(){
 var heard=document.getElementById('speakHeard').value.trim();
 if(!heard){alert('Chưa có văn bản nhận dạng — bấm Ghi âm đọc theo, hoặc gõ câu em đã đọc.');return}
 var custom=document.getElementById('speakCustom').value.trim();
 post('/api/speaking/score',{student_id:studentId,item_id:custom?'':document.getElementById('speakItem').value,
  target:custom,heard:heard}).then(function(r){
  var res=r.result;
  var words=res.words.map(function(w){
   return '<span style="display:inline-block;margin:2px;padding:3px 8px;border-radius:8px;'+
    (w.correct?'background:#dcfce7;color:#166534':'background:#fee2e2;color:#991b1b;font-weight:700')+'">'+esc(w.word)+'</span>'}).join('');
  var practice=res.practice_words.length?'<p><b>Từ cần luyện lại</b> (bấm để nghe): '+
   res.practice_words.map(function(w){return '<button class="btn ghost" onclick="speakEN(\''+esc(w)+'\',0.7)">🔊 '+esc(w)+'</button>'}).join(' ')+'</p>':'';
  document.getElementById('speakResult').innerHTML=
   '<div class="notice blue" style="text-align:center"><span class="big">'+res.percent+'%</span><br>'+
   'Đúng '+res.correct_words+'/'+res.total_words+' từ · '+esc(res.comment)+'</div>'+
   '<p>'+words+'</p>'+practice+
   (res.extra_words&&res.extra_words.length?'<p class="mut">Từ thừa máy nghe được: '+esc(res.extra_words.join(', '))+'</p>':'')+
   '<p class="mut">Máy nghe được: “'+esc(res.heard)+'”</p>';
  if(speakData){speakData.history.push({item_id:'',topic:'',percent:res.percent,heard:res.heard,at:new Date().toISOString()});speakShowHistory()}
 }).catch(function(e){alert(e.message)});
}
function speakShowHistory(){
 var box=document.getElementById('speakHist');if(!box||!speakData)return;
 var h=(speakData.history||[]).slice(-10).reverse();
 box.innerHTML=h.length?h.map(function(x){
  return '<p><b>'+x.percent+'%</b> · '+esc(x.topic||'Câu tự nhập')+' · '+esc(new Date(x.at).toLocaleString('vi-VN'))+
   '<br><span class="mut">“'+esc(x.heard)+'”</span></p>'}).join('')
  :'<p class="mut">Chưa có lượt luyện nói nào (chọn hồ sơ học sinh để lưu lịch sử).</p>';
}


/* ---------- Hướng dẫn sử dụng (v0.7.1) ---------- */
var guideDoc=null, guideOpenId='';
var GUIDE_MAP={home:'hồ sơ học sinh',knowledge:'kiến thức công thức',practice:'luyện theo chuyên đề',
 exam:'thi thử',flash:'flashcard',listen:'nghe tiếng anh',essay:'chấm bài văn',speak:'luyện nói',
 print:'in ấn phiếu',bank:'kho đề',specialist:'đề chuyên nâng cao',roadmap:'lộ trình',progress:'tiến độ',wrong:'sổ tay câu sai',
 class:'quản lý lớp',arena:'phòng thi trực tuyến',parent:'báo cáo phụ huynh',ai:'trợ lý ai',
 license:'bản quyền',admin:'xử lý lỗi',guide:''};
function noAccent(s){return String(s||'').toLowerCase().normalize('NFD')
 .replace(/[\u0300-\u036f]/g,'').replace(/đ/g,'d')}
function guideRead(){try{return JSON.parse(localStorage.getItem('qdot-guide-read')||'{}')}catch(e){return {}}}
function guideMarkRead(id){var r=guideRead();r[id]=1;localStorage.setItem('qdot-guide-read',JSON.stringify(r))}
function mdHTML(md){
 var out=[],inUL=false,inOL=false;
 function closeL(){if(inUL){out.push('</ul>');inUL=false}if(inOL){out.push('</ol>');inOL=false}}
 function inl(s){return esc(s).replace(/\*\*([^*]+)\*\*/g,'<b>$1</b>').replace(new RegExp('\\x60([^\\x60]+)\\x60','g'),'<code>$1</code>')}
 String(md||'').split('\n').forEach(function(raw){
  var t=raw.trim();
  if(!t){closeL();return}
  if(t.indexOf('### ')===0){closeL();out.push('<h4>'+inl(t.slice(4))+'</h4>');return}
  if(t.indexOf('## ')===0){closeL();out.push('<h3>'+inl(t.slice(3))+'</h3>');return}
  if(t.indexOf('# ')===0){closeL();out.push('<h3>'+inl(t.slice(2))+'</h3>');return}
  if(t.indexOf('- ')===0||t.indexOf('* ')===0){
   if(inOL){out.push('</ol>');inOL=false}
   if(!inUL){out.push('<ul>');inUL=true}
   out.push('<li>'+inl(t.slice(2))+'</li>');return}
  var m=t.match(/^\d+[.)]\s+(.*)$/);
  if(m){if(inUL){out.push('</ul>');inUL=false}
   if(!inOL){out.push('<ol>');inOL=true}
   out.push('<li>'+inl(m[1])+'</li>');return}
  if(t.indexOf('> ')===0){closeL();out.push('<blockquote>'+inl(t.slice(2))+'</blockquote>');return}
  if(t==='---'){closeL();out.push('<hr>');return}
  closeL();out.push('<p>'+inl(t)+'</p>');
 });
 closeL();return out.join('\n');
}
function loadGuide(){if(guideDoc)return Promise.resolve(guideDoc);
 return api('/api/guide').then(function(g){guideDoc=g;return g})}
function renderGuide(search){
 var el=document.getElementById('tab-guide');
 el.innerHTML='<div class="card"><h2>📖 Hướng dẫn sử dụng chi tiết</h2>'+
 '<p class="mut">Từng bước bấm gì, nhập gì, kết quả ra sao cho mọi tính năng. '+
 'Gõ tìm kiếm không dấu cũng được, ví dụ: <b>phong thi</b>, <b>flashcard</b>, <b>ma lop</b>.</p>'+
 '<input id="guideSearch" placeholder="🔎 Tìm trong hướng dẫn…" value="'+esc(search||'')+'" oninput="guideFilter()">'+
 '<p><button class="btn ghost" onclick="startTour()">▶ Xem lại tour giới thiệu</button> '+
 '<a class="btn ghost" style="text-decoration:none" href="/print/guide" target="_blank">🖨 In / xuất PDF toàn bộ</a> '+
 '<a class="btn ghost" style="text-decoration:none" href="/api/guide.md">⬇ Tải file Markdown</a></p>'+
 '<div id="guideProgress" class="mut"></div><div id="guideToc"></div></div>'+
 '<div id="guideContent"></div>';
 loadGuide().then(function(){guideFilter();
  if(guideOpenId)openGuide(guideOpenId,true);
 }).catch(function(e){el.innerHTML='<div class="card">Không tải được hướng dẫn: '+esc(e.message)+'</div>'});
}
function guideFilter(){
 if(!guideDoc)return;
 var q=noAccent(document.getElementById('guideSearch').value.trim());
 var read=guideRead(),done=0,html='',group='';
 guideDoc.sections.forEach(function(s,i){
  if(read[s.id])done++;
  var hay=noAccent(s.title+' '+s.group+' '+(s.keywords||'')+' '+s.body);
  if(q&&hay.indexOf(q)<0)return;
  if(s.group!==group){group=s.group;html+='<h3>'+esc(group)+'</h3>'}
  html+='<button class="toc-item" onclick="openGuide(\''+s.id+'\')">'+(i+1)+'. '+esc(s.icon||'📄')+' '+esc(s.title)+
   (read[s.id]?' <span class="read-mark">✓ đã đọc</span>':'')+'</button>';
 });
 document.getElementById('guideToc').innerHTML=html||'<p class="mut">Không tìm thấy mục nào. Thử gõ ngắn hơn, ví dụ: thi, ai, in, lop.</p>';
 document.getElementById('guideProgress').innerHTML='Đã đọc <b>'+done+'/'+guideDoc.sections.length+'</b> mục hướng dẫn.';
}
function openGuide(id,keepScroll){
 loadGuide().then(function(g){
  var idx=-1;g.sections.forEach(function(s,i){if(s.id===id)idx=i});
  if(idx<0)return;
  var s=g.sections[idx];guideOpenId=id;guideMarkRead(id);
  var prev=idx>0?g.sections[idx-1]:null,next=idx<g.sections.length-1?g.sections[idx+1]:null;
  document.getElementById('guideContent').innerHTML=
   '<div class="card guide-body" id="guideSection"><span class="badge">'+esc(s.group)+'</span>'+
   '<h2>'+(idx+1)+'. '+esc(s.icon||'')+' '+esc(s.title)+'</h2>'+mdHTML(s.body)+
   '<p><a class="btn ghost" style="text-decoration:none" href="/print/guide?muc='+encodeURIComponent(id)+'" target="_blank">🖨 In / xuất PDF mục này</a></p>'+
   '<div class="row">'+(prev?'<button class="btn ghost" onclick="openGuide(\''+prev.id+'\')">⬅ '+esc(prev.title)+'</button>':'<span></span>')+
   (next?'<button class="btn" onclick="openGuide(\''+next.id+'\')">'+esc(next.title)+' ➡</button>':'')+'</div></div>';
  guideFilter();
  if(!keepScroll)document.getElementById('guideSection').scrollIntoView({behavior:'smooth'});
 });
}
function helpHere(){
 var phrase=GUIDE_MAP[currentTab]||'';
 loadGuide().then(function(g){
  var q=noAccent(phrase),best=null;
  g.sections.forEach(function(s){
   if(!best&&noAccent(s.title).indexOf(q)>=0)best=s;});
  if(!best)g.sections.forEach(function(s){
   if(!best&&noAccent(s.title+' '+(s.keywords||'')).indexOf(q)>=0)best=s;});
  showTab('guide');
  setTimeout(function(){
   if(best)openGuide(best.id);
   else if(phrase){var inp=document.getElementById('guideSearch');if(inp){inp.value=phrase;guideFilter()}}
  },60);
 }).catch(function(){showTab('guide')});
}
/* Tour giới thiệu lần đầu mở app */
var TOUR=[
 ['🎓 Chào mừng đến QuangDev Ôn Thi 10','App ôn thi vào lớp 10 đủ 3 môn Toán, Ngữ văn, Tiếng Anh: 22 chuyên đề, 1.930 câu hỏi, học offline không cần mạng. Bấm Tiếp để xem nhanh các phần chính.'],
 ['👤 Bước 1: Tạo hồ sơ học sinh','Ở Trang chủ, nhập tên học sinh, ngày thi và mục tiêu điểm rồi bấm Tạo hồ sơ. Điểm, sổ câu sai và kế hoạch ôn sẽ lưu theo hồ sơ này.'],
 ['📚 Bước 2: Học kiến thức rồi luyện tập','Mục Kiến thức có lý thuyết, công thức, ví dụ và lỗi hay mắc từng chuyên đề. Mục Luyện tập chấm ngay từng câu kèm giải thích; câu sai tự vào Sổ tay để ôn lại sau 1, 3, 7 ngày.'],
 ['📝 Bước 3: Test nhanh và thi thử','Test nhanh 15 phút kiểm tra hằng ngày. Thi thử bấm giờ đúng thời gian thật theo cấu trúc Chung, Hà Nội, TP.HCM, Đà Nẵng.'],
 ['🃏 Bước 4: Flashcard, nghe, nói, chấm văn','Flashcard học thuộc công thức và từ vựng; Nghe Anh chép chính tả; Luyện nói chấm phát âm từng từ; Chấm văn AI chấm theo 5 tiêu chí.'],
 ['📖 Cần giúp đỡ bất cứ lúc nào','Bấm nút ❓ Trợ giúp ở góc trên để mở đúng mục hướng dẫn của màn hình đang xem, hoặc vào mục 📖 Hướng dẫn để tìm kiếm và đọc từng bước chi tiết.']];
var tourStep=0;
function maybeTour(){if(!localStorage.getItem('qdot-tour-done'))startTour()}
function startTour(){tourStep=0;showTour()}
function showTour(){
 closeTour();
 var st=TOUR[tourStep];
 var ov=document.createElement('div');ov.id='tourOverlay';
 ov.innerHTML='<div id="tourBox"><h2>'+esc(st[0])+'</h2><p>'+esc(st[1])+'</p>'+
 '<p class="mut">Bước '+(tourStep+1)+'/'+TOUR.length+'</p><div class="row">'+
 '<button class="btn ghost" onclick="endTour()">Bỏ qua</button>'+
 (tourStep>0?'<button class="btn ghost" onclick="tourStep--;showTour()">⬅ Trước</button>':'<span></span>')+
 (tourStep<TOUR.length-1?'<button class="btn" onclick="tourStep++;showTour()">Tiếp ➡</button>'
  :'<button class="btn" onclick="endTour();showTab(\'guide\')">📖 Mở hướng dẫn chi tiết</button>')+
 '</div></div>';
 document.body.appendChild(ov);
}
function closeTour(){var ov=document.getElementById('tourOverlay');if(ov)ov.remove()}
function endTour(){localStorage.setItem('qdot-tour-done','1');closeTour()}


/* ---------- v0.9: 10 nâng cấp ---------- */
function v09Out(id,obj){var el=document.getElementById(id);if(!el)return;
 el.innerHTML='<pre style="white-space:pre-wrap;word-break:break-word;background:#f6f8ff;border:1px solid var(--line);border-radius:10px;padding:10px;max-height:420px;overflow:auto">'+esc(typeof obj==='string'?obj:JSON.stringify(obj,null,2))+'</pre>'}
function v09Err(id,e){v09Out(id,'⚠️ '+e.message)}
function v09Sid(){return studentId||''}
function renderV09(){
 var el=document.getElementById('tab-v09');
 el.innerHTML=
 '<div class="card"><h2>🚀 Nâng cấp v0.9 — 10 tính năng mới</h2><p class="mut">Đề theo tỉnh, AI gia sư, chấm ảnh viết tay, lộ trình 30/60/90 ngày, câu sai đúng 3 lần liên tiếp, phòng thi chống gian lận, nghe/nói/hội thoại Anh, báo cáo nâng cao, giáo viên nhập đề, gói bản quyền + cập nhật đề hằng tháng. AI dùng key/proxy bạn tự nhập ở mục Trợ lý AI — app không nhúng key.</p><div id="v09Status"></div></div>'
 +'<div class="card"><h2>1️⃣ Đề thi thử theo tỉnh + điểm dự đoán</h2><div class="row"><select id="v09Prov"></select><select id="v09ProvSub"><option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select><input id="v09Seed" placeholder="Seed (để trống = ngẫu nhiên)" style="max-width:180px"><button class="btn" onclick="v09ProvinceExam()">Tạo đề theo tỉnh</button><button class="btn ghost" onclick="v09Predict()">📈 Điểm dự đoán</button></div><p class="mut">Cấu trúc mô phỏng tham khảo, không phải cấu trúc chính thức của Sở GD&amp;ĐT.</p><div id="v09ProvOut"></div></div>'
 +'<div class="card"><h2>2️⃣ AI gia sư từng câu</h2><div class="row"><input id="v09Qid" placeholder="Mã câu hỏi (xem trong Sổ câu sai/luyện tập)" style="min-width:220px"><input id="v09Given" placeholder="Bài làm của em" style="min-width:180px"></div><div class="row"><button class="btn ghost" onclick="v09Hint(1)">Gợi ý mức 1</button><button class="btn ghost" onclick="v09Hint(2)">Mức 2</button><button class="btn" onclick="v09Hint(3)">Mức 3 (lộ đáp án)</button><button class="btn ghost" onclick="v09Similar()">Bài tương tự</button></div><div id="v09TutorOut"></div></div>'
 +'<div class="card"><h2>3️⃣ Chấm bài viết tay bằng ảnh (Toán/Văn)</h2><div class="row"><select id="v09HwSub"><option value="toan">Toán</option><option value="van">Ngữ văn</option></select><input id="v09HwPrompt" placeholder="Đề bài" style="min-width:240px"><input type="file" id="v09HwFile" accept="image/jpeg,image/png,image/webp"><button class="btn" onclick="v09Handwriting()">Chấm ảnh</button></div><p class="mut">Ảnh chỉ xử lý trong bộ nhớ, không lưu. Có key Gemini riêng thì AI vision chấm; chưa có key sẽ hiện rubric tự chấm + hướng dẫn chụp.</p><div id="v09HwOut"></div></div>'
 +'<div class="card"><h2>4️⃣ Lộ trình 30/60/90 ngày</h2><div class="row"><select id="v09Days"><option>30</option><option selected>60</option><option>90</option></select><button class="btn" onclick="v09Roadmap()">Tạo lộ trình</button></div><div id="v09RoadOut"></div></div>'
 +'<div class="card"><h2>5️⃣ Ngân hàng câu sai — đúng 3 lần liên tiếp mới tốt nghiệp</h2><div class="row"><button class="btn" onclick="v09Wrong()">Xem hàng đợi ôn</button></div><div id="v09WrongOut"></div></div>'
 +'<div class="card"><h2>6️⃣ Phòng thi thật chống gian lận</h2><p class="mut">Trang phòng thi của học sinh tự ghi sự kiện chuyển tab/mất focus/thoát toàn màn hình/copy/dán/chuột phải; vượt ngưỡng sẽ tự nộp. Không khóa được hệ điều hành hay điện thoại thứ hai. Giáo viên nhập mã phòng để xem nhật ký/xếp hạng (cần đăng nhập quản trị hoặc token chủ phòng).</p><div class="row"><input id="v09RoomCode" placeholder="Mã phòng 6 ký tự" style="max-width:160px"><button class="btn ghost" onclick="v09Proctor(\'log\')">Nhật ký vi phạm</button><button class="btn ghost" onclick="v09Proctor(\'ranking\')">Xếp hạng lớp</button><button class="btn ghost" onclick="v09Proctor(\'status\')">Trạng thái</button></div><div id="v09ProctorOut"></div></div>'
 +'<div class="card"><h2>7️⃣ Nghe/nói/hội thoại tiếng Anh nâng cao</h2><div class="row"><select id="v09Speed"><option>0.6</option><option>0.8</option><option selected>1.0</option><option>1.25</option></select><button class="btn ghost" onclick="v09Listening()">Bài nghe + tốc độ</button></div><div class="row"><input id="v09SpeakTarget" placeholder="Câu mẫu tiếng Anh" style="min-width:240px"><input id="v09SpeakHeard" placeholder="Câu máy nghe được / em gõ lại" style="min-width:240px"><button class="btn ghost" onclick="v09Speaking()">Chấm phát âm từng từ</button></div><div class="row"><select id="v09ConvTopic"></select><input id="v09ConvMsg" placeholder="Trả lời bằng tiếng Anh…" style="min-width:260px"><button class="btn" onclick="v09Conversation()">Hội thoại AI</button></div><div id="v09EngOut"></div></div>'
 +'<div class="card"><h2>8️⃣ Báo cáo phụ huynh/giáo viên nâng cao</h2><div class="row"><button class="btn ghost" onclick="v09Report()">Báo cáo học sinh</button><select id="v09ReportCh"><option value="email">Email</option><option value="telegram">Telegram</option><option value="zalo">Zalo (link chia sẻ)</option><option value="all">Tất cả kênh đang bật</option></select><button class="btn" onclick="v09ReportSend()">Gửi báo cáo</button></div><p class="mut">Gửi email/Telegram cần cấu hình ở mục Phụ huynh + đăng nhập quản trị. Zalo tạo nội dung/link chia sẻ thủ công.</p><div id="v09ReportOut"></div></div>'
 +'<div class="card"><h2>9️⃣ Giáo viên nhập đề Word/Excel/PDF/CSV/text</h2><div class="row"><input type="file" id="v09TeachFile" accept=".docx,.xlsx,.pdf,.csv,.txt,.md"><label><input type="checkbox" id="v09TeachSave"> Lưu vào ngân hàng giáo viên</label><button class="btn" onclick="v09TeacherImport()">Nhập &amp; tách câu hỏi</button><button class="btn ghost" onclick="v09TeacherList()">Ngân hàng giáo viên</button></div><div class="row"><select id="v09MixSub"><option value="toan">Toán</option><option value="van">Ngữ văn</option><option value="anh">Tiếng Anh</option></select><input id="v09MixCount" type="number" value="20" min="1" max="100" style="max-width:90px"><button class="btn ghost" onclick="v09TeacherMix()">Trộn đề</button><a class="btn ghost" target="_blank" href="/print/v09/teacher-exam?subject=toan&count=20">🖨 In phiếu đề</a><a class="btn ghost" target="_blank" href="/print/v09/teacher-exam?subject=toan&count=20&answers=1">🖨 In đáp án riêng</a></div><p class="mut">Mẫu tách câu: “Câu 1. …” rồi lựa chọn A. B. C. D. và dòng “Đáp án: B”. Cần đăng nhập quản trị để lưu.</p><div id="v09TeachOut"></div></div>'
 +'<div class="card"><h2>🔟 Gói bản quyền + cập nhật đề hằng tháng</h2><div class="row"><button class="btn ghost" onclick="v09Plans()">Xem gói học sinh/giáo viên/trung tâm</button><button class="btn ghost" onclick="v09Packs()">Gói đề đã nhập</button></div><div class="row"><input type="file" id="v09PackFile" accept=".json"><button class="btn" onclick="v09PackImport()">Nhập gói đề tháng (JSON + checksum)</button></div><p class="mut">Giá là giá gợi ý chờ chốt. Bản DEV dùng khóa thử — bắt buộc đổi khóa chính thức + mật khẩu thật trước khi bán.</p><div id="v09PlanOut"></div></div>';
 api('/api/v09/status').then(function(r){v09Out('v09Status',r)}).catch(function(e){v09Err('v09Status',e)});
 api('/api/v09/provinces').then(function(r){var list=r.provinces||r.items||r||[];
  document.getElementById('v09Prov').innerHTML=list.map(function(p){return '<option value="'+esc(p.id)+'">'+esc(p.name)+'</option>'}).join('')}).catch(function(e){v09Err('v09ProvOut',e)});
 api('/api/v09/conversation/topics').then(function(r){var list=r.topics||r.items||r||[];
  document.getElementById('v09ConvTopic').innerHTML=list.map(function(t){return '<option value="'+esc(t.id)+'">'+esc(t.name||t.title||t.id)+'</option>'}).join('')}).catch(function(){});
}
function v09ProvinceExam(){var seed=document.getElementById('v09Seed').value.trim();
 post('/api/v09/province-exam',{province_id:document.getElementById('v09Prov').value,subject:document.getElementById('v09ProvSub').value,seed:seed?parseInt(seed,10):0,student_id:v09Sid()})
 .then(function(r){v09Out('v09ProvOut',r)}).catch(function(e){v09Err('v09ProvOut',e)})}
function v09Predict(){api('/api/v09/score-prediction?student_id='+encodeURIComponent(v09Sid()))
 .then(function(r){v09Out('v09ProvOut',r)}).catch(function(e){v09Err('v09ProvOut',e)})}
function v09Hint(lv){post('/api/v09/tutor/hint',{question_id:document.getElementById('v09Qid').value.trim(),student_answer:document.getElementById('v09Given').value,hint_level:lv,student_id:v09Sid()})
 .then(function(r){v09Out('v09TutorOut',r)}).catch(function(e){v09Err('v09TutorOut',e)})}
function v09Similar(){api('/api/v09/tutor/similar?question_id='+encodeURIComponent(document.getElementById('v09Qid').value.trim())+'&count=5')
 .then(function(r){v09Out('v09TutorOut',r)}).catch(function(e){v09Err('v09TutorOut',e)})}
function v09FileB64(input){return new Promise(function(res,rej){var f=input.files&&input.files[0];
 if(!f){rej(new Error('Chưa chọn file'));return}var rd=new FileReader();
 rd.onload=function(){res({name:f.name,type:f.type,b64:String(rd.result).split(',')[1]||''})};
 rd.onerror=function(){rej(new Error('Không đọc được file'))};rd.readAsDataURL(f)})}
function v09Handwriting(){v09FileB64(document.getElementById('v09HwFile')).then(function(f){
 return post('/api/v09/handwriting/grade',{subject:document.getElementById('v09HwSub').value,prompt:document.getElementById('v09HwPrompt').value,image_base64:f.b64,mime_type:f.type,student_id:v09Sid()})})
 .then(function(r){v09Out('v09HwOut',r)}).catch(function(e){v09Err('v09HwOut',e)})}
function v09Roadmap(){api('/api/v09/roadmap?student_id='+encodeURIComponent(v09Sid())+'&days='+document.getElementById('v09Days').value)
 .then(function(r){v09Out('v09RoadOut',r)}).catch(function(e){v09Err('v09RoadOut',e)})}
function v09Wrong(){api('/api/v09/wrong-advanced?student_id='+encodeURIComponent(v09Sid())).then(function(r){
 var items=r.items||r.queue||r.entries||[];
 var h=items.length?items.map(function(it){var q=it.question||it;var qid=it.question_id||q.id||'';
  return '<div class="card"><b>'+esc(qid)+'</b> '+esc(q.question||it.question_text||'')+'<br><span class="mut">Chuỗi đúng liên tiếp: '+(it.streak||0)+'/3 · sai '+(it.wrong_count||it.wrong_reviews||0)+' lần</span><div class="row"><input id="v09Ans-'+esc(qid)+'" placeholder="Đáp án của em"><button class="btn" onclick="v09WrongReview(\''+esc(qid)+'\')">Nộp ôn</button><button class="btn ghost" onclick="document.getElementById(\'v09Qid\').value=\''+esc(qid)+'\';window.scrollTo(0,0)">AI gia sư câu này</button></div></div>'}).join('')
  :'<p class="mut">Chưa có câu sai nào trong hàng đợi. Làm bài luyện/thi thử, câu sai sẽ tự vào đây.</p>';
 document.getElementById('v09WrongOut').innerHTML=h}).catch(function(e){v09Err('v09WrongOut',e)})}
function v09WrongReview(qid){var inp=document.getElementById('v09Ans-'+qid);
 post('/api/v09/wrong-advanced/review',{student_id:v09Sid(),question_id:qid,given:inp?inp.value:''})
 .then(function(r){alert(JSON.stringify(r));v09Wrong()}).catch(function(e){alert(e.message)})}
function v09Proctor(kind){var code=document.getElementById('v09RoomCode').value.trim().toUpperCase();
 api('/api/v09/proctor/'+kind+'?code='+encodeURIComponent(code))
 .then(function(r){v09Out('v09ProctorOut',r)}).catch(function(e){v09Err('v09ProctorOut',e)})}
function v09Listening(){api('/api/v09/listening').then(function(r){r.selected_speed=parseFloat(document.getElementById('v09Speed').value);v09Out('v09EngOut',r)}).catch(function(e){v09Err('v09EngOut',e)})}
function v09Speaking(){post('/api/v09/speaking/score',{target:document.getElementById('v09SpeakTarget').value,heard:document.getElementById('v09SpeakHeard').value,student_id:v09Sid()})
 .then(function(r){v09Out('v09EngOut',r)}).catch(function(e){v09Err('v09EngOut',e)})}
function v09Conversation(){post('/api/v09/conversation/turn',{student_id:v09Sid(),topic_id:document.getElementById('v09ConvTopic').value,message:document.getElementById('v09ConvMsg').value})
 .then(function(r){v09Out('v09EngOut',r)}).catch(function(e){v09Err('v09EngOut',e)})}
function v09Report(){api('/api/v09/report/student?student_id='+encodeURIComponent(v09Sid()))
 .then(function(r){v09Out('v09ReportOut',r)}).catch(function(e){v09Err('v09ReportOut',e)})}
function v09ReportSend(){post('/api/v09/report/send',{student_id:v09Sid(),channel:document.getElementById('v09ReportCh').value,days:7})
 .then(function(r){v09Out('v09ReportOut',r)}).catch(function(e){v09Err('v09ReportOut',e)})}
function v09TeacherImport(){var inp=document.getElementById('v09TeachFile');var f=inp.files&&inp.files[0];
 if(!f){v09Err('v09TeachOut',new Error('Chưa chọn file'));return}
 var fd=new FormData();fd.append('file',f);fd.append('save',document.getElementById('v09TeachSave').checked?'1':'0');
 var headers={};if(token)headers['X-Token']=token;
 fetch('/api/v09/teacher/import',{method:'POST',headers:headers,body:fd})
 .then(function(r){return r.json().then(function(j){if(!r.ok)throw new Error(j.error||('Lỗi '+r.status));return j})})
 .then(function(r){v09Out('v09TeachOut',r)}).catch(function(e){v09Err('v09TeachOut',e)})}
function v09TeacherList(){api('/api/v09/teacher/questions').then(function(r){v09Out('v09TeachOut',r)}).catch(function(e){v09Err('v09TeachOut',e)})}
function v09TeacherMix(){post('/api/v09/teacher/mix',{subject:document.getElementById('v09MixSub').value,count:parseInt(document.getElementById('v09MixCount').value,10)||20})
 .then(function(r){v09Out('v09TeachOut',r)}).catch(function(e){v09Err('v09TeachOut',e)})}
function v09Plans(){api('/api/v09/plans').then(function(r){v09Out('v09PlanOut',r)}).catch(function(e){v09Err('v09PlanOut',e)})}
function v09Packs(){api('/api/v09/question-packs').then(function(r){v09Out('v09PlanOut',r)}).catch(function(e){v09Err('v09PlanOut',e)})}
function v09PackImport(){var inp=document.getElementById('v09PackFile');var f=inp.files&&inp.files[0];
 if(!f){v09Err('v09PlanOut',new Error('Chưa chọn file JSON gói đề'));return}
 f.text().then(function(t){return post('/api/v09/question-packs/import',JSON.parse(t))})
 .then(function(r){v09Out('v09PlanOut',r)}).catch(function(e){v09Err('v09PlanOut',e)})}


buildTabs();
if(token)document.getElementById('adminBtn').textContent='Quản trị ✓';
loadBoot().then(function(){showTab('home');maybeTour()}).catch(function(e){alert(e.message)});
</script></body></html>`
