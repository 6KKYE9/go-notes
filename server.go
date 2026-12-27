package main

// server.go 提供 Web 界面（纯标准库 net/http，无需任何 CGO / 前端框架）：
//   - GET  /              返回笔记管理页面（列表 + 新增 + 搜索）
//   - POST /api/add       新增一条笔记（表单 text / tags）
//   - GET  /api/list      返回全部笔记 JSON
//   - GET  /api/search    按关键词搜索（q 参数）
//   - POST /api/done      标记完成（表单 id）
//
// 复用命令行的 load/save/cmdAdd/cmdDone/cmdSearch，零额外依赖。

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// noteJSON 是给前端用的笔记结构（与 Note 一致，显式列出便于消费）。
type noteJSON struct {
	ID        int      `json:"id"`
	Text      string   `json:"text"`
	Tags      []string `json:"tags"`
	Done      bool     `json:"done"`
	CreatedAt string   `json:"created_at"`
}

func toJSON(notes []Note) []noteJSON {
	out := make([]noteJSON, 0, len(notes))
	for _, n := range notes {
		tags := n.Tags
		if tags == nil {
			tags = []string{}
		}
		out = append(out, noteJSON{
			ID:        n.ID,
			Text:      n.Text,
			Tags:      tags,
			Done:      n.Done,
			CreatedAt: n.CreatedAt,
		})
	}
	return out
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func apiAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]string{"error": "仅支持 POST"})
		return
	}
	_ = r.ParseForm()
	text := strings.TrimSpace(r.FormValue("text"))
	tags := r.FormValue("tags")
	if text == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "text 不能为空"})
		return
	}
	var args []string
	if tags != "" {
		args = []string{text, "-tag", tags}
	} else {
		args = []string{text}
	}
	out, err := cmdAdd(args)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"ok": out})
}

func apiList(w http.ResponseWriter, r *http.Request) {
	opt := listOptions{tag: strings.TrimSpace(r.URL.Query().Get("tag"))}
	writeJSON(w, toJSON(filterNotes(listNotes(), opt)))
}

func apiSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, []noteJSON{})
		return
	}
	// 复用 cmdSearch 的匹配逻辑：直接在内存里按关键词过滤。
	mu.RLock()
	notes := load()
	mu.RUnlock()
	q = strings.ToLower(q)
	var hit []Note
	for _, n := range notes {
		if strings.Contains(strings.ToLower(n.Text), q) {
			hit = append(hit, n)
		}
	}
	writeJSON(w, toJSON(hit))
}

func apiDone(w http.ResponseWriter, r *http.Request) {
	statusPost(w, r, cmdDone)
}

func apiRm(w http.ResponseWriter, r *http.Request) {
	statusPost(w, r, cmdRm)
}

// statusPost 处理只依赖 id 的状态类 POST（done/rm），统一校验方法、id、错误。
func statusPost(w http.ResponseWriter, r *http.Request, fn func(int) (string, error)) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]string{"error": "仅支持 POST"})
		return
	}
	_ = r.ParseForm()
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "id 需要是数字"})
		return
	}
	out, err := fn(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"ok": out})
}

// indexPage 返回管理页面 HTML（内联 CSS/JS，单文件即可运行）。
func indexPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, indexHTML)
}

// StartServer 启动 Web 服务，监听 addr（如 ":8080"）。
func StartServer(addr string) error {
	http.HandleFunc("/", indexPage)
	http.HandleFunc("/api/add", apiAdd)
	http.HandleFunc("/api/list", apiList)
	http.HandleFunc("/api/search", apiSearch)
	http.HandleFunc("/api/done", apiDone)
	http.HandleFunc("/api/rm", apiRm)
	fmt.Printf("go-notes 网页界面已启动： http://localhost%s\n", addr)
	srv := &http.Server{Addr: addr, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

// indexHTML 是前端页面。纯原生 JS，调用 /api/* 渲染列表。
const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>go-notes 速记本</title>
<style>
  * { box-sizing: border-box; }
  body { font-family: -apple-system, "Microsoft YaHei", sans-serif; margin: 0;
         background: linear-gradient(135deg,#4b6cb7,#182848); color: #fff; min-height: 100vh; }
  .wrap { max-width: 760px; margin: 0 auto; padding: 32px 16px; }
  h1 { font-size: 26px; margin-bottom: 4px; }
  .sub { opacity: .8; margin-bottom: 22px; font-size: 14px; }
  .card { background: rgba(255,255,255,.1); border-radius: 12px; padding: 18px;
          backdrop-filter: blur(6px); margin-bottom: 18px; }
  .row { display: flex; gap: 10px; flex-wrap: wrap; }
  .row > div { flex: 1; min-width: 160px; }
  label { display: block; font-size: 13px; opacity: .85; margin-bottom: 6px; }
  input { width: 100%; padding: 10px 12px; border: none; border-radius: 8px; font-size: 14px; }
  button { margin-top: 12px; width: 100%; padding: 11px; border: none; border-radius: 8px;
           background: #ffd166; color: #182848; font-size: 15px; font-weight: 700; cursor: pointer; }
  button:hover { background: #ffc233; }
  .note { background: rgba(255,255,255,.08); border-radius: 8px; padding: 12px 14px; margin-bottom: 10px; }
  .note.done { opacity: .55; }
  .note .meta { font-size: 12px; opacity: .75; margin-top: 6px; }
  .note .tags span { background: rgba(255,209,102,.25); color: #ffd166; padding: 2px 8px;
                     border-radius: 10px; font-size: 12px; margin-right: 6px; }
  .note .ops { margin-top: 8px; }
  .note .ops button { width: auto; margin: 0 8px 0 0; padding: 6px 14px; font-size: 13px; }
  .note .ops button.danger { background: #ff6b6b; color: #fff; }
  .note .ops button.danger:hover { background: #e74c3c; }
  #status { margin-top: 10px; font-size: 14px; min-height: 18px; }
  .err { color: #ffb3b3; }
  .ok { color: #b9f6ca; }
  .toolbar { display: flex; gap: 10px; margin-bottom: 14px; }
  .toolbar input { flex: 1; }
</style>
</head>
<body>
<div class="wrap">
  <h1>📝 go-notes 速记本</h1>
  <div class="sub">本地纯标准库实现，数据存于 notes.json。数据自动刷新。</div>

  <div class="card">
    <div class="row">
      <div style="flex:3">
        <label>笔记内容</label>
        <input id="text" placeholder="今天要做的事…">
      </div>
      <div style="flex:1">
        <label>标签（逗号分隔）</label>
        <input id="tags" placeholder="工作,会议">
      </div>
    </div>
    <button onclick="addNote()">添加笔记</button>
    <div id="status"></div>
  </div>

  <div class="toolbar">
    <input id="q" placeholder="搜索关键词…" oninput="searchNotes()">
    <input id="ftag" placeholder="按标签过滤 (如 工作)" oninput="loadNotes()" style="flex:0 0 180px">
    <button style="width:auto;margin:0" onclick="loadNotes()">显示全部</button>
  </div>

  <div id="list"></div>
</div>
<script>
function status(msg, cls) {
  const s = document.getElementById('status');
  s.textContent = msg; s.className = cls || '';
}

function loadNotes() {
  document.getElementById('q').value = '';
  const tag = document.getElementById('ftag').value.trim();
  const url = tag ? '/api/list?tag=' + encodeURIComponent(tag) : '/api/list';
  fetch(url).then(r => r.json()).then(render).catch(e => status('加载失败：' + e, 'err'));
}

function searchNotes() {
  const q = document.getElementById('q').value.trim();
  const url = q ? '/api/search?q=' + encodeURIComponent(q) : '/api/list';
  fetch(url).then(r => r.json()).then(render).catch(e => status('搜索失败：' + e, 'err'));
}

function addNote() {
  const text = document.getElementById('text').value.trim();
  const tags = document.getElementById('tags').value.trim();
  if (!text) { status('内容不能为空', 'err'); return; }
  const fd = new URLSearchParams();
  fd.append('text', text); fd.append('tags', tags);
  fetch('/api/add', {method:'POST', body: fd})
    .then(r => r.json().then(d => ({ok: r.ok, d})))
    .then(({ok, d}) => {
      if (!ok) { status('出错：' + d.error, 'err'); return; }
      status(d.ok, 'ok');
      document.getElementById('text').value = '';
      document.getElementById('tags').value = '';
      loadNotes();
    })
    .catch(e => status('添加失败：' + e, 'err'));
}

function doneNote(id) {
  const fd = new URLSearchParams();
  fd.append('id', id);
  fetch('/api/done', {method:'POST', body: fd})
    .then(r => r.json().then(d => ({ok: r.ok, d})))
    .then(({ok, d}) => {
      if (!ok) { status('出错：' + d.error, 'err'); return; }
      status(d.ok, 'ok');
      loadNotes();
    })
    .catch(e => status('操作失败：' + e, 'err'));
}

function render(notes) {
  const box = document.getElementById('list');
  if (!notes || !notes.length) { box.innerHTML = '<div class="note">还没有笔记，先添加一条吧。</div>'; return; }
  box.innerHTML = notes.map(n => {
    const tags = (n.tags || []).map(t => '<span>#' + escapeHtml(t) + '</span>').join('');
    const cls = n.done ? 'note done' : 'note';
    let ops = '';
    if (!n.done) ops += '<button onclick="doneNote(' + n.id + ')">标记完成</button>';
    ops += '<button class="danger" onclick="rmNote(' + n.id + ')">删除</button>';
    return '<div class="' + cls + '">' +
      '<div>' + escapeHtml(n.text) + '</div>' +
      (tags ? '<div class="tags">' + tags + '</div>' : '') +
      '<div class="meta">#' + n.id + ' · ' + n.created_at + '</div>' +
      '<div class="ops">' + ops + '</div>' +
      '</div>';
  }).join('');
}

function rmNote(id) {
  if (!confirm('确定删除 #' + id + ' 吗？')) return;
  const fd = new URLSearchParams();
  fd.append('id', id);
  fetch('/api/rm', {method:'POST', body: fd})
    .then(r => r.json().then(d => ({ok: r.ok, d})))
    .then(({ok, d}) => {
      if (!ok) { status('出错：' + d.error, 'err'); return; }
      status(d.ok, 'ok');
      loadNotes();
    })
    .catch(e => status('删除失败：' + e, 'err'));
}

function escapeHtml(s) {
  return String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
}

loadNotes();
</script>
</body>
</html>`
