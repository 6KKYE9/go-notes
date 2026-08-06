package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withTempData 把 dataFile 临时指向一个临时文件，测试结束后清理并还原。
func withTempData(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	tmp := filepath.Join(dir, "notes.json")
	old := dataFile
	dataFile = tmp
	t.Cleanup(func() { dataFile = old })
}

func TestParseTags(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"a,b,c", []string{"a", "b", "c"}},
		{"a b c", []string{"a", "b", "c"}},
		{"x, y , z", []string{"x", "y", "z"}},
		{"  ", nil},
	}
	for _, c := range cases {
		got := parseTags(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("parseTags(%q) = %v, want %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("parseTags(%q)[%d] = %q, want %q", c.in, i, got[i], c.want[i])
			}
		}
	}
}

func TestNextID(t *testing.T) {
	if got := nextID(nil); got != 1 {
		t.Fatalf("nextID(nil) = %d, want 1", got)
	}
	notes := []Note{{ID: 3}, {ID: 1}, {ID: 5}}
	if got := nextID(notes); got != 6 {
		t.Fatalf("nextID = %d, want 6", got)
	}
}

func TestLoadSaveRoundTrip(t *testing.T) {
	withTempData(t)
	notes := []Note{
		{ID: 1, Text: "买牛奶", Tags: []string{"todo"}, Done: false, CreatedAt: "2026-08-06 20:00"},
		{ID: 2, Text: "写代码", Tags: nil, Done: true, CreatedAt: "2026-08-06 21:00"},
	}
	save(notes)
	got := load()
	if len(got) != 2 {
		t.Fatalf("load 返回 %d 条, want 2", len(got))
	}
	if got[0].Text != "买牛奶" || got[0].Tags[0] != "todo" || got[0].Done {
		t.Fatalf("第一条数据不一致: %+v", got[0])
	}
	if !got[1].Done {
		t.Fatalf("第二条应为 done=true")
	}
}

func TestLoadMissingFileReturnsEmpty(t *testing.T) {
	withTempData(t)
	got := load()
	if len(got) != 0 {
		t.Fatalf("文件不存在时应返回空切片, got %d 条", len(got))
	}
}

func TestCmdAddAndList(t *testing.T) {
	withTempData(t)
	out, err := cmdAdd([]string{"第一条笔记", "-tag", "工作,重要"})
	if err != nil {
		t.Fatalf("cmdAdd 报错: %v", err)
	}
	if !strings.Contains(out, "#1") || !strings.Contains(out, "第一条笔记") {
		t.Fatalf("cmdAdd 输出异常: %q", out)
	}
	out2, err := cmdAdd([]string{"第二条"})
	if err != nil {
		t.Fatalf("cmdAdd 第二次报错: %v", err)
	}
	if !strings.Contains(out2, "#2") {
		t.Fatalf("第二条编号应为 #2, got %q", out2)
	}
	listed := cmdList()
	if !strings.Contains(listed, "第一条笔记") || !strings.Contains(listed, "#工作") {
		t.Fatalf("cmdList 未包含预期内容:\n%s", listed)
	}
	// 验证确实落盘
	raw, _ := os.ReadFile(dataFile)
	if !strings.Contains(string(raw), "第一条笔记") {
		t.Fatalf("数据未写入文件: %s", string(raw))
	}
}

func TestCmdAddUsageError(t *testing.T) {
	withTempData(t)
	if _, err := cmdAdd(nil); err == nil {
		t.Fatal("空参数应返回用法错误")
	}
	if _, err := cmdAdd([]string{"-tag", "x"}); err == nil {
		t.Fatal("只有 -tag 无正文应返回用法错误")
	}
}

func TestCmdSearch(t *testing.T) {
	withTempData(t)
	cmdAdd([]string{"学习 Go 语言"})
	cmdAdd([]string{"去超市买菜"})
	got := cmdSearch("Go")
	if !strings.Contains(got, "学习 Go 语言") || strings.Contains(got, "买菜") {
		t.Fatalf("搜索 'Go' 结果异常:\n%s", got)
	}
	// 大小写不敏感
	got2 := cmdSearch("go")
	if !strings.Contains(got2, "学习 Go 语言") {
		t.Fatalf("搜索应忽略大小写:\n%s", got2)
	}
	if strings.Contains(cmdSearch("不存在关键词"), "学习") {
		t.Fatal("未命中时不应出现笔记内容")
	}
}

func TestCmdDone(t *testing.T) {
	withTempData(t)
	cmdAdd([]string{"待办事项"})
	out, err := cmdDone(1)
	if err != nil {
		t.Fatalf("cmdDone 报错: %v", err)
	}
	if !strings.Contains(out, "已标记完成 #1") {
		t.Fatalf("cmdDone 输出异常: %q", out)
	}
	// 持久化验证
	notes := load()
	if !notes[0].Done {
		t.Fatal("标记完成未落盘")
	}
	if _, err := cmdDone(999); err == nil {
		t.Fatal("标记不存在的编号应报错")
	}
}
