package main

// v0.5 — Trang nhẹ /phong cho học sinh vào phòng thi / trận thi đấu từ
// trình duyệt điện thoại/máy tính cùng Wi-Fi: nhập mã 6 ký tự + tên, chờ
// chủ phòng bắt đầu, làm bài với đồng hồ theo máy chủ (polling 2 giây,
// remaining_sec do máy chủ tính), nộp bài, xem xếp hạng trực tiếp.
// Không cần hồ sơ/mật khẩu; phiên lưu localStorage để lỡ tải lại trang
// vẫn vào đúng chỗ (token riêng từng người).

import (
	"io"
	"net/http"
)

func (a *App) roomPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, roomPageHTML)
}

const roomPageHTML = `<!DOCTYPE html>
<html lang="vi"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Phòng thi — QuangDev Ôn Thi 10</title>
<link rel="icon" href="/icon.png">
<style>
:root{--navy:#0b1f4b;--navy2:#14306e;--blue:#2563eb;--sky:#e8eefc;--ink:#16213c;--mut:#5b6b8c;--ok:#15803d;--bad:#dc2626;--warn:#d97706;--line:#d7e0f2}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#eef2fb;color:var(--ink)}
header{background:linear-gradient(135deg,var(--navy),var(--navy2));color:#fff;padding:12px 16px;display:flex;gap:12px;align-items:center}
header img{width:44px;height:44px;border-radius:50%;object-fit:cover;border:2px solid #fff}
header h1{font-size:18px;margin:0}header .sub{font-size:12px;opacity:.85}
main{max-width:820px;margin:0 auto;padding:14px}
.card{background:#fff;border:1px solid var(--line);border-radius:14px;padding:16px;margin-bottom:14px}
.card h2{margin:0 0 10px;font-size:17px;color:var(--navy)}
button.btn{background:var(--blue);color:#fff;border:0;padding:11px 18px;border-radius:10px;cursor:pointer;font-size:15px;font-weight:600}
button.btn.ghost{background:var(--sky);color:var(--navy)}button.btn.danger{background:var(--bad)}button.btn.ok{background:var(--ok)}
button.btn:disabled{opacity:.5}
input,select,textarea{padding:10px 12px;border:1px solid var(--line);border-radius:9px;font-size:15px;width:100%;background:#fff;color:var(--ink)}
label{font-size:13px;color:var(--mut);display:block;margin:10px 0 4px}
.row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}.row>*{flex:1}.row .fix{flex:0 0 auto}
.badge{display:inline-block;background:var(--sky);color:var(--navy);border-radius:12px;padding:2px 10px;font-size:12px;font-weight:600;margin:2px}
.badge.ok{background:#dcfce7;color:var(--ok)}.badge.bad{background:#fee2e2;color:var(--bad)}.badge.warn{background:#fef3c7;color:var(--warn)}
.mut{color:var(--mut);font-size:13px}.big{font-size:34px;font-weight:800;color:var(--navy);letter-spacing:3px}
.opt{display:block;width:100%;text-align:left;background:#f6f8ff;border:1.5px solid var(--line);border-radius:10px;padding:11px 13px;margin:7px 0;cursor:pointer;font-size:15px;color:var(--ink)}
.opt.sel{border-color:var(--blue);background:var(--sky);font-weight:600}
.qnav{display:flex;flex-wrap:wrap;gap:6px;margin:10px 0}
.qnav button{width:38px;height:38px;border-radius:9px;border:1.5px solid var(--line);background:#fff;cursor:pointer;font-weight:600}
.qnav button.done{background:var(--sky);border-color:var(--blue)}.qnav button.cur{outline:2px solid var(--navy)}
table{width:100%;border-collapse:collapse;font-size:14px}th,td{padding:8px;border-bottom:1px solid var(--line);text-align:left}
.passage{background:#fffbeb;border:1px solid #fde68a;border-left:4px solid var(--warn);border-radius:10px;padding:12px 14px;margin:10px 0;white-space:pre-wrap;line-height:1.55}
.itemrow{display:flex;gap:8px;align-items:center;background:#f6f8ff;border:1.5px solid var(--line);border-radius:10px;padding:9px 12px;margin:7px 0;flex-wrap:wrap}
.itemrow .grow{flex:1;min-width:180px}.itemrow select{width:auto;flex:1;min-width:160px}
.blankrow{display:flex;gap:8px;align-items:center;margin:7px 0}.blankrow input{flex:1}
.timer{font-size:24px;font-weight:800;color:var(--navy)}.timer.low{color:var(--bad)}
.notice{background:#fff7ed;border:1px solid #fed7aa;border-radius:12px;padding:12px 14px;margin-bottom:14px}
.notice.blue{background:var(--sky);border-color:var(--line)}
</style></head><body>
<header><img src="/icon.png" alt="Thơm AI">
<div><h1>Phòng thi trực tuyến</h1><div class="sub">QuangDev Ôn Thi 10 · cùng mạng Wi-Fi với máy chủ phòng</div></div></header>
<main><div id="app"></div></main>
<script>
function esc(s){return String(s==null?'':s).replace(/[&<>\"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function api(path,opt){opt=opt||{};opt.headers=Object.assign({'Content-Type':'application/json'},opt.headers||{});
 return fetch(path,opt).then(function(r){return r.json().then(function(j){if(!r.ok)throw new Error(j.error||('Lỗi '+r.status));return j})})}
function post(path,body){return api(path,{method:'POST',body:JSON.stringify(body||{})})}
function isMC(t){return ['trac-nghiem','doc-hieu','phat-am','trong-am'].indexOf(t)>=0}
function isEssay(t){return t==='tu-luan'||t==='viet-doan'}
function fmt(sec){sec=Math.max(0,sec|0);return Math.floor(sec/60)+':'+('0'+(sec%60)).slice(-2)}
var qs=new URLSearchParams(location.search);
var mode=qs.get('duel')?'duel':'room';
var code=(qs.get('duel')||qs.get('code')||'').toUpperCase();
var sess=null;try{sess=JSON.parse(localStorage.getItem('qdot-arena')||'null')}catch(e){}
if(sess&&sess.code!==code)sess=null;
var room=null,duel=null,answers={},selfScore={},cur=0,pollInt=null,localLeft=null,submitted=false;

/* ---- dựng ô trả lời cho một câu (dùng chung phòng thi + thi đấu) ---- */
function questionBody(q,ans,onchange){
 var h='';
 if(q.passage)h+='<div class="passage">'+esc(q.passage)+'</div>';
 h+='<p style="font-size:16px;white-space:pre-wrap">'+esc(q.question)+'</p>';
 if(isMC(q.type)){
  h+=q.options.map(function(o,i){return '<button class="opt'+(String(ans)===String(i)?' sel':'')+'" onclick="'+onchange+'(\''+i+'\')">'+esc(o)+'</button>'}).join('');
 }else if(q.type==='dung-sai'){
  var ds=String(ans||'').split('');
  h+=(q.items||[]).map(function(it,i){return '<div class="itemrow"><div class="grow"><b>'+(i+1)+'.</b> '+esc(it)+'</div>'+
   '<button class="btn '+(ds[i]==='D'?'':'ghost')+'" onclick="dsAns('+i+',\'D\')">Đúng</button>'+
   '<button class="btn '+(ds[i]==='S'?'danger':'ghost')+'" onclick="dsAns('+i+',\'S\')">Sai</button></div>'}).join('');
 }else if(q.type==='ghep-noi'){
  var pairs=String(ans||'').split(',');
  h+=(q.items||[]).map(function(it,i){
   var opts='<option value="-1">— Chọn vế phải —</option>'+q.options.map(function(o,j){
    return '<option value="'+j+'"'+(String(pairs[i])===String(j)?' selected':'')+'>'+esc(o)+'</option>'}).join('');
   return '<div class="itemrow"><div class="grow"><b>'+(i+1)+'.</b> '+esc(it)+'</div><select onchange="pairAns('+i+',this.value)">'+opts+'</select></div>'}).join('');
 }else if(q.type==='dien-khuyet'){
  var n=q.blanks||1,vals=String(ans||'').split(';;');
  for(var i=0;i<n;i++)h+='<div class="blankrow"><span class="badge">Chỗ trống '+(i+1)+'</span><input value="'+esc(vals[i]||'')+'" oninput="blankAns('+i+',this.value)" placeholder="Nhập đáp án…"></div>';
 }else if(q.type==='sap-xep'){
  var els=(q.items&&q.items.length)?q.items:q.options,order=String(ans||'').split(',');
  h+=els.map(function(el,pos){
   var opts='<option value="-1">— Chọn phần tử —</option>'+els.map(function(e2,j){
    return '<option value="'+j+'"'+(String(order[pos])===String(j)?' selected':'')+'>'+esc(e2)+'</option>'}).join('');
   return '<div class="itemrow"><span class="badge">Vị trí '+(pos+1)+'</span><select onchange="orderAns('+pos+',this.value)">'+opts+'</select></div>'}).join('');
 }else if(isEssay(q.type)){
  h+='<textarea rows="8" placeholder="Viết bài tại đây…" oninput="textAns(this.value)">'+esc(ans||'')+'</textarea>';
  if(q.rubric&&q.rubric.length)h+='<p class="mut">Tiêu chí: '+q.rubric.map(esc).join(' · ')+'</p>';
  h+='<label>Tự chấm theo tiêu chí: <span id="selfVal">'+Math.round((selfScore[q.id]||0)*100)+'%</span></label>'+
   '<input type="range" min="0" max="100" step="10" value="'+Math.round((selfScore[q.id]||0)*100)+'" oninput="selfAns(this.value)">';
 }else{
  h+='<input placeholder="Nhập đáp án…" value="'+esc(ans||'')+'" oninput="textAns(this.value)">';
 }
 return h;
}
function curQ(){return mode==='duel'?duel.question:room.questions[cur]}
function setAns(v){answers[curQ().id]=v}
function mcAns(v){setAns(v);render()}
function textAns(v){setAns(v)}
function selfAns(v){selfScore[curQ().id]=v/100;var e=document.getElementById('selfVal');if(e)e.textContent=v+'%'}
function dsAns(i,v){var q=curQ(),a=String(answers[q.id]||'').split('');
 while(a.length<(q.items||[]).length)a.push('-');a[i]=v;setAns(a.join(''));render()}
function pairAns(i,v){var q=curQ(),a=String(answers[q.id]||'').split(',');
 while(a.length<(q.items||[]).length)a.push('-1');a[i]=v;setAns(a.join(''));render()}
function orderAns(i,v){var q=curQ(),els=(q.items&&q.items.length)?q.items:q.options,a=String(answers[q.id]||'').split(',');
 while(a.length<els.length)a.push('-1');a[i]=v;setAns(a.join(''));render()}
function blankAns(i,v){var q=curQ(),a=String(answers[q.id]||'').split(';;');
 while(a.length<(q.blanks||1))a.push('');a[i]=v;setAns(a.join(';;'))}

/* ---- màn hình vào phòng/trận ---- */
function renderJoin(info){
 var title=mode==='duel'?'Nhận thách đấu 1-1':'Vào phòng thi';
 var sub=info?esc(info):'Nhập mã 6 ký tự giáo viên/bạn thách đấu đưa cho em.';
 document.getElementById('app').innerHTML='<div class="card"><h2>'+title+'</h2><p class="mut">'+sub+'</p>'+
 '<label>Mã '+(mode==='duel'?'thách đấu':'phòng')+' (6 ký tự)</label><input id="jCode" value="'+esc(code)+'" maxlength="6" style="text-transform:uppercase;font-size:20px;letter-spacing:3px;text-align:center">'+
 '<label>Tên của em</label><input id="jName" placeholder="Ví dụ: Nguyễn Văn A" value="'+esc(localStorage.getItem('qdot-arena-name')||'')+'">'+
 '<label>Lớp (không bắt buộc, để xếp hạng theo lớp)</label><input id="jClass" placeholder="Ví dụ: 9A1" value="'+esc(localStorage.getItem('qdot-arena-class')||'')+'">'+
 '<p style="margin-top:14px"><button class="btn ok" onclick="join()">Vào ngay</button></p>'+
 '<p class="mut">Điện thoại phải cùng Wi-Fi với máy tính chủ phòng. Chưa có mã? Hỏi giáo viên mã phòng, hoặc bạn bè mã thách đấu.</p></div>';
}
function join(){
 code=document.getElementById('jCode').value.trim().toUpperCase();
 var name=document.getElementById('jName').value.trim(),cls=document.getElementById('jClass').value.trim();
 if(!code||!name){alert('Nhập đủ mã và tên của em');return}
 localStorage.setItem('qdot-arena-name',name);localStorage.setItem('qdot-arena-class',cls);
 var path=mode==='duel'?'/api/duels/join':'/api/rooms/join';
 post(path,{code:code,name:name,class:cls}).then(function(r){
  sess={mode:mode,code:code,id:r.participant_id||r.player_id,token:r.token};
  localStorage.setItem('qdot-arena',JSON.stringify(sess));
  if(mode==='duel')duel=r.duel;else room=r.room;
  startPoll();render();
 }).catch(function(e){alert(e.message)});
}
function leave(){clearInterval(pollInt);localStorage.removeItem('qdot-arena');sess=null;room=null;duel=null;answers={};submitted=false;renderJoin()}

/* ---- polling trạng thái (đồng bộ giờ máy chủ) ---- */
function startPoll(){
 clearInterval(pollInt);
 pollInt=setInterval(function(){
  if(localLeft!=null&&localLeft>0){localLeft--;var t=document.getElementById('timer');
   if(t){t.textContent=fmt(localLeft);t.classList.toggle('low',localLeft<60)}}
 },1000);
 setInterval(poll,2000);
}
function poll(){
 if(!sess)return;
 var path=mode==='duel'
  ?'/api/duels/state?code='+sess.code+'&player_id='+sess.id+'&token='+sess.token
  :'/api/rooms/state?code='+sess.code+'&participant_id='+sess.id+'&token='+sess.token;
 api(path).then(function(r){
  if(mode==='duel'){var oldRound=duel?duel.round:-1;duel=r.duel;
   if(duel.status==='dang-dau'){localLeft=duel.remaining_sec;
    if(duel.round!==oldRound)render();else updateDuelMeta();}
   else render();
  }else{var oldStatus=room?room.status:'';room=r.room;
   if(room.status==='dang-thi')localLeft=room.remaining_sec;
   if(room.status!==oldStatus||room.status!=='dang-thi'||submitted)render();else updateRoomMeta();
   if(room.status==='dang-thi'&&!submitted&&room.remaining_sec<=0)submitRoom(true);
  }
 }).catch(function(e){/* mất mạng tạm thời: giữ màn hình, poll tiếp */});
}

/* ---- phòng thi ---- */
function rankingHTML(rk){
 if(!rk||!rk.length)return '<p class="mut">Chưa có ai trong phòng.</p>';
 return '<table><tr><th>#</th><th>Học sinh</th><th>Trạng thái</th><th>Điểm</th><th>Đúng</th><th>Thời gian</th></tr>'+
 rk.map(function(p){return '<tr><td>'+p.rank+'</td><td>'+esc(p.name)+(p.class?' <span class="mut">('+esc(p.class)+')</span>':'')+'</td>'+
  '<td>'+(p.submitted?'<span class="badge ok">Đã nộp</span>':'<span class="badge warn">Đang làm/chờ</span>')+'</td>'+
  '<td>'+(p.submitted?'<b>'+p.score10+'</b>':'—')+'</td><td>'+(p.submitted?p.correct+'/'+p.total:'—')+'</td>'+
  '<td>'+(p.submitted?fmt(p.duration_sec):'—')+'</td></tr>'}).join('')+'</table>';
}
function updateRoomMeta(){
 var e=document.getElementById('rankBox');if(e)e.innerHTML=rankingHTML(room.ranking);
 var c=document.getElementById('metaLine');
 if(c)c.textContent='Đã nộp '+room.submitted_count+'/'+room.people+' em · đồng hồ theo máy chủ';
}
function renderRoom(){
 var el=document.getElementById('app');
 if(room.status==='cho'){
  el.innerHTML='<div class="card" style="text-align:center"><h2>'+esc(room.title)+'</h2>'+
  '<div class="big">'+esc(room.code)+'</div><p>'+esc(room.subject_name)+' · '+room.question_count+' câu · '+room.minutes+' phút</p>'+
  '<div class="notice blue">Em đã vào phòng. Chờ giáo viên bấm <b>Bắt đầu</b> — cả phòng làm bài cùng lúc, đồng hồ chạy theo máy chủ.</div>'+
  '<p class="mut">Đang có '+room.people+'/'+room.max_people+' em trong phòng.</p><div id="rankBox">'+rankingHTML(room.ranking)+'</div>'+
  '<p><button class="btn ghost" onclick="leave()">Rời phòng</button></p></div>';
  return;
 }
 if(room.status==='dang-thi'&&!submitted&&room.me&&!room.me.submitted){
  var q=room.questions[cur];
  var done=room.questions.filter(function(x){return answers[x.id]!=null&&answers[x.id]!==''}).length;
  var nav=room.questions.map(function(x,i){
   return '<button class="'+(i===cur?'cur ':'')+(answers[x.id]!=null&&answers[x.id]!==''?'done':'')+'" onclick="gotoQ('+i+')">'+(i+1)+'</button>'}).join('');
  el.innerHTML='<div class="card"><div class="row"><div><h2>'+esc(room.title)+'</h2>'+
  '<span class="mut" id="metaLine">Đã làm '+done+'/'+room.questions.length+' câu · đã nộp '+room.submitted_count+'/'+room.people+' em</span></div>'+
  '<div class="fix timer" id="timer">'+fmt(localLeft==null?room.remaining_sec:localLeft)+'</div></div>'+
  '<div class="qnav">'+nav+'</div>'+
  '<span class="badge">'+esc(q.topic_name)+'</span><span class="badge warn">'+esc(q.level)+'</span><span class="badge ok">'+q.points+' điểm</span>'+
  '<h3>Câu '+(cur+1)+'/'+room.questions.length+'</h3>'+questionBody(q,answers[q.id],'mcAns')+
  '<div class="row" style="margin-top:12px"><button class="btn ghost" onclick="gotoQ('+(cur-1)+')" '+(cur===0?'disabled':'')+'>← Câu trước</button>'+
  '<button class="btn ghost" onclick="gotoQ('+(cur+1)+')" '+(cur>=room.questions.length-1?'disabled':'')+'>Câu tiếp →</button></div>'+
  '<p style="margin-top:16px"><button class="btn ok" onclick="submitRoom(false)">Nộp bài</button></p>'+
  '<p class="mut">Nộp xong không sửa được. Hết giờ hệ thống tự nộp bài đang làm.</p></div>'+
  '<div class="card"><h2>Bảng xếp hạng trực tiếp</h2><div id="rankBox">'+rankingHTML(room.ranking)+'</div></div>';
  return;
 }
 /* đã nộp hoặc phòng kết thúc */
 var me=room.me||{};
 var h='<div class="card" style="text-align:center"><h2>'+(room.status==='ket-thuc'?'Phòng đã kết thúc':'Đã nộp bài')+'</h2>';
 if(me.submitted)h+='<div class="big" style="letter-spacing:0">'+me.score10+' / 10</div><p>Đúng '+me.correct+'/'+me.total+' câu · làm trong '+fmt(me.duration_sec)+'</p>';
 else h+='<p>Em chưa nộp bài trong thời gian phòng mở.</p>';
 if(room.status==='ket-thuc'&&me.reward)h+='<p><span class="badge ok">+'+me.reward+' điểm thưởng</span></p>';
 if(room.status!=='ket-thuc')h+='<p class="mut">Chờ phòng kết thúc để xem đáp án + lời giải từng câu.</p>';
 h+='</div><div class="card"><h2>Bảng xếp hạng</h2><div id="rankBox">'+rankingHTML(room.ranking)+'</div>'+
 '<p><button class="btn ghost" onclick="leave()">Vào phòng khác</button></p></div>';
 if(room.status==='ket-thuc'&&me.review){
  h+=me.review.map(function(x,i){
   return '<div class="card"><span class="badge '+(x.correct?'ok':'bad')+'">'+(x.correct?'Đúng':'Chưa đúng')+' · '+x.points+'/'+x.max_points+' điểm</span>'+
   '<h3>Câu '+(i+1)+'</h3>'+(x.question.passage?'<div class="passage">'+esc(x.question.passage)+'</div>':'')+
   '<p style="white-space:pre-wrap">'+esc(x.question.question)+'</p>'+
   '<p>Bài làm: <b>'+esc(x.given||'(bỏ trống)')+'</b><br>Đáp án: <b>'+esc(x.answer)+'</b></p><p>'+esc(x.explanation)+'</p></div>'}).join('');
 }
 el.innerHTML=h;
}
function gotoQ(i){if(i<0||i>=room.questions.length)return;cur=i;render()}
function submitRoom(auto){
 if(submitted||!room||room.status!=='dang-thi')return;
 if(!auto&&!confirm('Nộp bài? Nộp xong không sửa được.'))return;
 submitted=true;
 var ans=room.questions.map(function(q){return {question_id:q.id,given:answers[q.id]||'',self_score:selfScore[q.id]||0}});
 post('/api/rooms/submit',{code:sess.code,participant_id:sess.id,token:sess.token,answers:ans})
 .then(function(r){room=r.room;render()})
 .catch(function(e){submitted=false;alert(e.message);poll()});
}

/* ---- thi đấu 1-1 ---- */
function updateDuelMeta(){
 var e=document.getElementById('duelMeta');
 if(e&&duel)e.innerHTML=duelMetaHTML();
}
function duelMetaHTML(){
 return duel.players.map(function(p,i){
  return '<span class="badge '+(p.is_me?'ok':'')+'">'+esc(p.name)+(p.is_me?' (em)':'')+': <b>'+p.score+'</b> điểm · đúng '+p.correct+'</span>'}).join(' ');
}
function renderDuel(){
 var el=document.getElementById('app');
 if(duel.status==='cho'){
  el.innerHTML='<div class="card" style="text-align:center"><h2>Đang chờ đối thủ</h2><div class="big">'+esc(duel.code)+'</div>'+
  '<p>'+esc(duel.subject_name)+' · '+duel.question_count+' câu · '+duel.per_question_sec+' giây/câu</p>'+
  '<div class="notice blue">Đưa mã thách đấu này cho bạn của em (cùng Wi-Fi, mở trang này nhập mã). Bạn vào là trận bắt đầu ngay, từng câu bấm giờ đồng bộ máy chủ.</div>'+
  '<p>'+duelMetaHTML()+'</p><p><button class="btn ghost" onclick="leave()">Hủy chờ</button></p></div>';
  return;
 }
 if(duel.status==='dang-dau'){
  var q=duel.question;
  var hist=(duel.history||[]).slice(-1)[0];
  el.innerHTML='<div class="card"><div class="row"><div><h2>Câu '+(duel.round+1)+'/'+duel.question_count+'</h2>'+
  '<span id="duelMeta">'+duelMetaHTML()+'</span></div>'+
  '<div class="fix timer" id="timer">'+fmt(localLeft==null?duel.remaining_sec:localLeft)+'</div></div>'+
  (hist?'<div class="notice blue">Câu trước: em '+(hist.p0&&duel.players[0].is_me?hist.p0.points:hist.p1.points)+' điểm · đáp án <b>'+esc(hist.answer)+'</b></div>':'')+
  '<span class="badge">'+esc(q.topic_name)+'</span><span class="badge warn">'+esc(q.level)+'</span>'+
  questionBody(q,answers[q.id],'mcAns')+
  (duel.i_answered?'<div class="notice blue">Đã gửi đáp án. Chờ đối thủ trả lời hoặc hết giờ câu…</div>'
   :'<p style="margin-top:14px"><button class="btn ok" onclick="answerDuel()">Gửi đáp án</button></p>'+
    '<p class="mut">Đúng = 100 điểm + thưởng tốc độ tối đa 100. Trả lời càng nhanh điểm càng cao.</p>')+
  '</div>';
  return;
 }
 var me=duel.players.filter(function(p){return p.is_me})[0]||{};
 var h='<div class="card" style="text-align:center"><h2>'+(duel.winner?(duel.winner===me.name?'🏆 Em thắng!':'Thua rồi — cố lên!'):'🤝 Hòa!')+'</h2>'+
 '<p>'+duelMetaHTML()+'</p>'+(me.reward?'<p><span class="badge ok">+'+me.reward+' điểm thưởng</span></p>':'')+
 '<p><button class="btn ghost" onclick="leave()">Đấu trận khác</button></p></div>';
 h+=(duel.history||[]).map(function(x,i){
  return '<div class="card"><h3>Câu '+(i+1)+'</h3><p style="white-space:pre-wrap">'+esc(x.question.question)+'</p>'+
  '<p>'+esc(duel.players[0].name)+': <b>'+x.p0.points+' điểm</b> · '+esc(duel.players[1].name)+': <b>'+x.p1.points+' điểm</b><br>'+
  'Đáp án: <b>'+esc(x.answer)+'</b></p><p>'+esc(x.explanation)+'</p></div>'}).join('');
 el.innerHTML=h;
}
function answerDuel(){
 var q=duel.question;
 post('/api/duels/answer',{code:sess.code,player_id:sess.id,token:sess.token,round:duel.round,given:answers[q.id]||''})
 .then(function(r){duel=r.duel;localLeft=duel.remaining_sec;render()})
 .catch(function(e){alert(e.message);poll()});
}
function render(){if(mode==='duel'){if(duel)renderDuel()}else if(room)renderRoom()}

/* ---- khởi động: có phiên cũ thì nối lại, không thì màn hình vào ---- */
if(sess&&sess.mode===mode&&code){
 poll();startPoll();
 document.getElementById('app').innerHTML='<div class="card"><p>Đang nối lại '+(mode==='duel'?'trận':'phòng')+' <b>'+esc(code)+'</b>…</p></div>';
 setTimeout(function(){if(!room&&!duel){leave()}},4000);
}else{
 renderJoin();
 if(code){
  var path=mode==='duel'?'/api/duels/state?code='+code:'/api/rooms/state?code='+code;
  api(path).then(function(r){
   var info=mode==='duel'
    ?('Trận '+r.duel.subject_name+' · '+r.duel.question_count+' câu · '+r.duel.per_question_sec+' giây/câu — nhập tên để nhận thách đấu.')
    :(r.room.title+' · '+r.room.subject_name+' · '+r.room.question_count+' câu · '+r.room.minutes+' phút · đang có '+r.room.people+' em.');
   renderJoin(info);
  }).catch(function(){renderJoin('Không thấy mã này trên máy chủ (có thể đã hết hạn) — kiểm tra lại mã hoặc địa chỉ máy chủ.')});
 }
}

function v09ProctorEvent(kind){try{if(!sess||!room||room.status!=='dang-thi'||submitted)return;
 post('/api/v09/proctor/event',{code:sess.code,participant_id:sess.id,token:sess.token,type:kind}).then(function(r){
  if(r&&(r.auto_submitted||r.action==='auto-submit'||r.action==='tu-nop')){alert('Vượt ngưỡng vi phạm phòng thi — bài sẽ tự nộp.');submitRoom(true)}
  else if(r&&r.warning&&r.message)alert(r.message)}).catch(function(){})}catch(e){}}
document.addEventListener('visibilitychange',function(){if(document.hidden)v09ProctorEvent('tab-switch')});
window.addEventListener('blur',function(){v09ProctorEvent('blur')});
document.addEventListener('fullscreenchange',function(){if(!document.fullscreenElement)v09ProctorEvent('fullscreen-exit')});
document.addEventListener('copy',function(){v09ProctorEvent('copy')});
document.addEventListener('paste',function(){v09ProctorEvent('paste')});
document.addEventListener('contextmenu',function(e){if(room&&room.status==='dang-thi'&&!submitted){e.preventDefault();v09ProctorEvent('context-menu')}});
</script></body></html>`
