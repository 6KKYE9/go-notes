package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// 所有测试共用临时数据文件，避免污染真实 notes.json。
func setupWebTest(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	tmp := dir + "/notes.json"
	old := dataFile
	dataFile = tmp
	t.Cleanup(func() { dataFile = old })
}

func TestApiAddAndList(t *testing.T) {
	setupWebTest(t)
	// 新增一条
	form := url.Values{"text": {"写测试"}, "tags": {"工作,重要"}}
	req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	apiAdd(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("apiAdd 状态码 %d, body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "已记录 #1") {
		t.Fatalf("apiAdd 返回异常: %s", w.Body.String())
	}
	// 空内容应 400
	req2 := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader("text="))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	apiAdd(w2, req2)
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("空内容应 400, got %d", w2.Code)
	}
	// 列表应含该条
	lr := httptest.NewRequest(http.MethodGet, "/api/list", nil)
	lw := httptest.NewRecorder()
	apiList(lw, lr)
	if !strings.Contains(lw.Body.String(), "写测试") || !strings.Contains(lw.Body.String(), "工作") {
		t.Fatalf("apiList 未包含新增笔记: %s", lw.Body.String())
	}
}

func TestApiSearch(t *testing.T) {
	setupWebTest(t)
	form := url.Values{"text": {"学习 Go 语言"}}
	req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	apiAdd(httptest.NewRecorder(), req)

	sr := httptest.NewRequest(http.MethodGet, "/api/search?q="+url.QueryEscape("Go"), nil)
	sw := httptest.NewRecorder()
	apiSearch(sw, sr)
	if !strings.Contains(sw.Body.String(), "学习 Go 语言") {
		t.Fatalf("搜索 'Go' 未命中: %s", sw.Body.String())
	}
	// 无命中返回空数组
	nr := httptest.NewRequest(http.MethodGet, "/api/search?q="+url.QueryEscape("不存在"), nil)
	nw := httptest.NewRecorder()
	apiSearch(nw, nr)
	if strings.Contains(nw.Body.String(), "学习") {
		t.Fatalf("未命中时不应出现笔记: %s", nw.Body.String())
	}
}

func TestApiDone(t *testing.T) {
	setupWebTest(t)
	form := url.Values{"text": {"待办"}}
	req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	apiAdd(httptest.NewRecorder(), req)

	done := httptest.NewRequest(http.MethodPost, "/api/done", strings.NewReader("id=1"))
	done.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	dw := httptest.NewRecorder()
	apiDone(dw, done)
	if dw.Code != http.StatusOK || !strings.Contains(dw.Body.String(), "已标记完成 #1") {
		t.Fatalf("apiDone 异常: %d %s", dw.Code, dw.Body.String())
	}
	// 不存在的 id 应 400
	bad := httptest.NewRequest(http.MethodPost, "/api/done", strings.NewReader("id=999"))
	bad.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	bw := httptest.NewRecorder()
	apiDone(bw, bad)
	if bw.Code != http.StatusBadRequest {
		t.Fatalf("不存在 id 应 400, got %d", bw.Code)
	}
	// GET 方法应 405
	gr := httptest.NewRequest(http.MethodGet, "/api/done", nil)
	gw := httptest.NewRecorder()
	apiDone(gw, gr)
	if gw.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/done 应 405, got %d", gw.Code)
	}
}

func TestApiRm(t *testing.T) {
	setupWebTest(t)
	form := url.Values{"text": {"待删"}}
	req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	apiAdd(httptest.NewRecorder(), req)

	rm := httptest.NewRequest(http.MethodPost, "/api/rm", strings.NewReader("id=1"))
	rm.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rw := httptest.NewRecorder()
	apiRm(rw, rm)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "已删除 #1") {
		t.Fatalf("apiRm 异常: %d %s", rw.Code, rw.Body.String())
	}
	// 不存在的 id 应 400
	bad := httptest.NewRequest(http.MethodPost, "/api/rm", strings.NewReader("id=999"))
	bad.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	bw := httptest.NewRecorder()
	apiRm(bw, bad)
	if bw.Code != http.StatusBadRequest {
		t.Fatalf("不存在 id 应 400, got %d", bw.Code)
	}
	// GET 应 405
	gr := httptest.NewRequest(http.MethodGet, "/api/rm", nil)
	gw := httptest.NewRecorder()
	apiRm(gw, gr)
	if gw.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/rm 应 405, got %d", gw.Code)
	}
}

func TestApiListTagFilter(t *testing.T) {
	setupWebTest(t)
	form := url.Values{"text": {"带标签笔记"}, "tags": {"工作"}}
	req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	apiAdd(httptest.NewRecorder(), req)

	lr := httptest.NewRecorder()
	apiList(lr, httptest.NewRequest(http.MethodGet, "/api/list?tag="+url.QueryEscape("工作"), nil))
	if !strings.Contains(lr.Body.String(), "带标签笔记") {
		t.Fatalf("按标签过滤应命中: %s", lr.Body.String())
	}
	nr := httptest.NewRecorder()
	apiList(nr, httptest.NewRequest(http.MethodGet, "/api/list?tag="+url.QueryEscape("无此标签"), nil))
	if strings.Contains(nr.Body.String(), "带标签笔记") {
		t.Fatalf("无关标签不应命中: %s", nr.Body.String())
	}
}

func TestConcurrentAddNoDataLoss(t *testing.T) {
	setupWebTest(t)
	// 模拟 Web 模式：一瞬间并发打很多个 add 请求，验证不会互相覆盖、不丢、不 panic
	const n = 50
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			form := url.Values{"text": {fmt.Sprintf("并发笔记%d", i)}}
			req := httptest.NewRequest(http.MethodPost, "/api/add", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			apiAdd(httptest.NewRecorder(), req)
		}(i)
	}
	wg.Wait()

	notes := listNotes()
	if len(notes) != n {
		t.Fatalf("并发添加后应有 %d 条，实际 %d（出现了覆盖/丢失）", n, len(notes))
	}
	// id 不应重复
	seen := map[int]bool{}
	for _, nt := range notes {
		if seen[nt.ID] {
			t.Fatalf("出现重复 ID: %d", nt.ID)
		}
		seen[nt.ID] = true
	}
}

func TestIndexPage(t *testing.T) {
	setupWebTest(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	indexPage(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("首页状态码 %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "go-notes") || !strings.Contains(w.Body.String(), "/api/add") {
		t.Fatalf("首页内容异常")
	}
}
