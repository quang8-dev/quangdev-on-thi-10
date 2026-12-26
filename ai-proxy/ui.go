package main

// Trang quản trị máy chủ AI (một file, tiếng Việt). API key nhập tại
// đây chỉ gửi tới máy chủ này và lưu mã hoá, không hiện lại.
const adminHTML = `<!doctype html><html lang="vi"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>QuangDev AI Proxy — Quản trị</title>
<style>body{font-family:system-ui,sans-serif;background:#0b1e3a;color:#e8eefc;margin:0;padding:16px}
.card{background:#12294d;border:1px solid #274a7c;border-radius:12px;padding:16px;margin:12px auto;max-width:860px}
h1{font-size:22px}h2{font-size:17px;color:#ffd75e}label{display:block;margin:10px 0 4px}
input,select{width:100%;padding:10px;border-radius:8px;border:1px solid #274a7c;background:#0b1e3a;color:#fff;box-sizing:border-box}
button{background:#1d4ed8;color:#fff;border:0;border-radius:8px;padding:10px 16px;margin:8px 6px 0 0;cursor:pointer}
button.red{background:#b91c1c}button.ghost{background:#274a7c}
table{width:100%;border-collapse:collapse;font-size:14px}td,th{border-bottom:1px solid #274a7c;padding:6px;text-align:left}
.mut{color:#9db4d8}.warn{background:#7c2d12;border-radius:8px;padding:10px}
code{background:#0b1e3a;padding:2px 6px;border-radius:6px}</style></head><body>
<div class="card"><h1>🤖 QuangDev AI Proxy — máy chủ AI trung gian</h1>
<p class="mut">Học sinh dùng AI qua máy chủ này bằng mã lớp, không cần biết API key.
Key Gemini chỉ nằm mã hoá trên máy chủ này.</p>
<div id="login"><label>Mật khẩu quản trị</label>
<input id="pw" type="password" autocomplete="current-password">
<button onclick="login()">Đăng nhập quản trị</button><p id="loginMsg"></p></div></div>
<div id="main" style="display:none">
<div class="card" id="warnBox"></div>
<div class="card"><h2>Cấu hình Gemini</h2><p id="keyState"></p>
<label>Gemini API key của bạn (để trống = giữ nguyên)</label>
<input id="gkey" type="password" placeholder="Dán API key tại đây" autocomplete="off">
<label>Model</label><input id="model" list="models"><datalist id="models"></datalist>
<label>Giới hạn mặc định: lượt/ngày/mã</label><input id="dlimit" type="number">
<label>Giới hạn mặc định: token/ngày/mã</label><input id="dtokens" type="number">
<label>Giới hạn mặc định: thiết bị/mã</label><input id="ddev" type="number">
<label>Giá ước tính /1M token (để tính chi phí, 0 = chưa đặt)</label><input id="price" type="number" step="any">
<button onclick="saveCfg()">Lưu cấu hình</button>
<button class="red" onclick="delKey()">Xoá API key</button>
<label>Đổi mật khẩu quản trị (ít nhất 8 ký tự)</label>
<input id="newpw" type="password" autocomplete="new-password">
<button class="ghost" onclick="changePw()">Đổi mật khẩu</button></div>
<div class="card"><h2>Mã truy cập lớp/khách hàng</h2>
<label>Tên lớp/khách hàng</label><input id="clabel" placeholder="Ví dụ: Lớp 9A — ôn thi 10">
<label>Hết hạn (để trống = không hết hạn)</label><input id="cexp" type="date">
<label>Lượt/ngày (0 = mặc định)</label><input id="climit" type="number" value="0">
<label>Token/ngày (0 = mặc định)</label><input id="ctokens" type="number" value="0">
<label>Thiết bị tối đa (0 = mặc định)</label><input id="cdev" type="number" value="0">
<button onclick="createCode()">Tạo mã truy cập</button><p id="newCode"></p>
<div id="codes"></div></div>
<div class="card"><h2>Sử dụng & chi phí ước tính</h2><div id="usage"></div>
<button class="ghost" onclick="load()">Làm mới</button>
<button class="ghost" onclick="backup()">Sao lưu cấu hình mã hoá</button>
<label>Khôi phục sao lưu (dán nội dung file .qdbak)</label>
<input id="restoreData" placeholder="Dán JSON sao lưu">
<label>Mật khẩu quản trị lúc sao lưu</label><input id="restorePw" type="password">
<button class="ghost" onclick="restore()">Khôi phục</button></div>
</div>
<script>
var tok='';
function api(p,b){return fetch(p,{method:b?'POST':'GET',headers:{'Content-Type':'application/json','Authorization':'Bearer '+tok},body:b?JSON.stringify(b):undefined}).then(function(r){return r.json().then(function(j){if(!r.ok)throw new Error(j.error||r.status);return j})})}
function esc(s){return String(s==null?'':s).replace(/[&<>"]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]})}
function login(){api('/api/admin/login',{password:document.getElementById('pw').value}).then(function(r){tok=r.token;document.getElementById('login').style.display='none';document.getElementById('main').style.display='block';load()}).catch(function(e){document.getElementById('loginMsg').textContent=e.message})}
function load(){api('/api/admin/status').then(function(s){
 document.getElementById('warnBox').innerHTML=s.is_default_password?'<div class="warn">⚠️ Đang dùng mật khẩu quản trị mặc định — đổi ngay ở mục Cấu hình, nhất là khi mở máy chủ ra mạng.</div>':'<p class="mut">Máy chủ AI v'+esc(s.version)+' · model '+esc(s.model)+'</p>';
 document.getElementById('keyState').innerHTML='API key Gemini: <b>'+(s.key_set?'đã nhập ✓ (lưu mã hoá, không hiện lại)':'chưa nhập — học sinh chưa dùng AI qua máy chủ được')+'</b>';
 document.getElementById('model').value=s.model;
 document.getElementById('models').innerHTML=s.models.map(function(m){return '<option value="'+esc(m)+'">'}).join('');
 document.getElementById('dlimit').value=s.daily_limit;document.getElementById('dtokens').value=s.daily_tokens;
 document.getElementById('ddev').value=s.max_devices;document.getElementById('price').value=s.price_per_1m;
 document.getElementById('codes').innerHTML='<table><tr><th>Lớp/khách</th><th>Hôm nay</th><th>Thiết bị</th><th>Trạng thái</th><th></th></tr>'+
  s.codes.map(function(c){return '<tr><td>'+esc(c.label)+'<br><span class="mut">tạo '+esc(c.created_at)+(c.expires_at?' · hết hạn '+esc(c.expires_at):'')+'</span></td><td>'+c.used_today+' lượt<br>'+c.tokens_today+' token</td><td>'+c.devices+'</td><td>'+(c.revoked?'⛔ đã thu hồi':'✅ đang dùng')+'</td><td>'+
  (c.revoked?'<button class="ghost" onclick="codeAct(\'unrevoke\',\''+c.id+'\')">Mở lại</button>':'<button class="red" onclick="codeAct(\'revoke\',\''+c.id+'\')">Thu hồi</button>')+
  '<button class="ghost" onclick="codeAct(\'reset-devices\',\''+c.id+'\')">Xoá thiết bị</button>'+
  '<button class="red" onclick="if(confirm(\'Xoá hẳn mã này?\'))codeAct(\'delete\',\''+c.id+'\')">Xoá</button></td></tr>'}).join('')+'</table>';
 document.getElementById('usage').innerHTML='<p>Hôm nay: <b>'+s.today_requests+' lượt · '+s.today_tokens+' token</b> · chi phí ước tính: <b>'+s.today_cost_est.toFixed(4)+'</b><br>Tổng: '+s.total_tokens+' token · chi phí ước tính: '+s.total_cost_est.toFixed(4)+' (theo giá/1M token bạn tự đặt; token là ước tính)</p>'+
  '<table><tr><th>Giờ</th><th>Lớp</th><th>Loại</th><th>Token</th><th>Kết quả</th></tr>'+
  s.usage_recent.slice(-30).reverse().map(function(u){return '<tr><td>'+esc(u.at)+'</td><td>'+esc(u.label)+'</td><td>'+esc(u.kind)+'</td><td>'+u.tokens_est+'</td><td>'+(u.ok?'✅':'❌ '+esc(u.note))+'</td></tr>'}).join('')+'</table><p class="mut">Nhật ký không lưu nội dung bài làm.</p>';
}).catch(function(e){alert(e.message)})}
function cfgBody(){return{gemini_key:document.getElementById('gkey').value,model:document.getElementById('model').value,daily_limit:+document.getElementById('dlimit').value,daily_tokens:+document.getElementById('dtokens').value,max_devices:+document.getElementById('ddev').value,price_per_1m:+document.getElementById('price').value}}
function saveCfg(){api('/api/admin/config',cfgBody()).then(function(){document.getElementById('gkey').value='';alert('Đã lưu');load()}).catch(function(e){alert(e.message)})}
function delKey(){if(!confirm('Xoá API key khỏi máy chủ?'))return;var b=cfgBody();b.gemini_key='DELETE';api('/api/admin/config',b).then(load).catch(function(e){alert(e.message)})}
function changePw(){var b=cfgBody();b.new_password=document.getElementById('newpw').value;b.gemini_key='';api('/api/admin/config',b).then(function(){alert('Đã đổi mật khẩu quản trị');load()}).catch(function(e){alert(e.message)})}
function createCode(){api('/api/admin/codes',{action:'create',label:document.getElementById('clabel').value,expires_at:document.getElementById('cexp').value,daily_limit:+document.getElementById('climit').value,daily_tokens:+document.getElementById('ctokens').value,max_devices:+document.getElementById('cdev').value}).then(function(r){document.getElementById('newCode').innerHTML='Mã lớp <b>'+esc(r.label)+'</b>: <code>'+esc(r.code)+'</code><br>'+esc(r.note);load()}).catch(function(e){alert(e.message)})}
function codeAct(a,id){api('/api/admin/codes',{action:a,id:id}).then(load).catch(function(e){alert(e.message)})}
function backup(){api('/api/admin/backup',{}).then(function(r){var b=new Blob([JSON.stringify(r,null,2)],{type:'application/json'});var a=document.createElement('a');a.href=URL.createObjectURL(b);a.download='quangdev-ai-proxy-sao-luu.qdbak';a.click()}).catch(function(e){alert(e.message)})}
function restore(){var d;try{d=JSON.parse(document.getElementById('restoreData').value)}catch(e){alert('JSON sao lưu không hợp lệ');return}
 api('/api/admin/restore',{password:document.getElementById('restorePw').value,salt:d.salt,data:d.data}).then(function(r){alert(r.note);location.reload()}).catch(function(e){alert(e.message)})}
</script></body></html>`
