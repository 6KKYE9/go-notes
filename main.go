// go-notes 是本地命令行速记本。
// 数据落在当前目录的 notes.json 里。
// 支持 add（记一条）、list（列全部）、search（按关键词搜）、done（标记完成）。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Note 是一条笔记。
type Note struct {
	ID        int      `json:"id"`
	Text      string   `json:"text"`
	Tags      []string `json:"tags"`
	Done      bool     `json:"done"`
	CreatedAt string   `json:"created_at"`
}

// dataFile 默认数据文件。测试时会被替换成临时文件。
var dataFile = "notes.json"

// loadFromFile 读取指定路径的所有笔记；文件不存在时返回空切片而不是报错。
func loadFromFile(path string) []Note {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Note{}
		}
		fmt.Println("读取笔记失败:", err)
		os.Exit(1)
	}
	if len(b) == 0 {
		return []Note{}
	}
	var notes []Note
	if err := json.Unmarshal(b, &notes); err != nil {
		fmt.Println("笔记文件损坏:", err)
		os.Exit(1)
	}
	return notes
}

// load 读取默认数据文件（便于调用处保持原样）。
func load() []Note { return loadFromFile(dataFile) }

// saveToFile 把笔记写到指定路径，带缩进方便人直接看。
func saveToFile(notes []Note, path string) {
	b, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		fmt.Println("序列化失败:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fmt.Println("写入失败:", err)
		os.Exit(1)
	}
}

// save 写回默认数据文件（便于调用处保持原样）。
func save(notes []Note) { saveToFile(notes, dataFile) }

// nextID 取现有最大 ID + 1，避免出现重复编号。
func nextID(notes []Note) int {
	max := 0
	for _, n := range notes {
		if n.ID > max {
			max = n.ID
		}
	}
	return max + 1
}

// parseTags 把 "a,b,c" 或 "a b c" 拆成标签切片。
func parseTags(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// cmdAdd 记一条笔记，返回结果文案或错误（参数不全时）。
func cmdAdd(args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("用法: go-notes add <内容>  [-tag a,b]")
	}
	tags := []string{}
	// 把 "-tag xxx" 从参数里拆出来，剩下的才是正文，避免把 -tag 写进笔记内容。
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "-tag" && i+1 < len(args) {
			tags = parseTags(args[i+1])
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	if len(rest) == 0 {
		return "", fmt.Errorf("用法: go-notes add <内容>  [-tag a,b]")
	}
	text := strings.Join(rest, " ")
	notes := load()
	n := Note{
		ID:        nextID(notes),
		Text:      text,
		Tags:      tags,
		Done:      false,
		CreatedAt: time.Now().Format("2006-01-02 15:04"),
	}
	notes = append(notes, n)
	save(notes)
	return fmt.Sprintf("已记录 #%d：%s", n.ID, n.Text), nil
}

// listNotes 返回当前所有笔记（按 ID 升序），供展示与测试复用。
func listNotes() []Note {
	notes := load()
	sort.Slice(notes, func(i, j int) bool { return notes[i].ID < notes[j].ID })
	return notes
}

// listOptions 是 list 的过滤选项。
type listOptions struct {
	tag string // 只显示含该标签的笔记（空=不过滤）
}

// filterNotes 按标签过滤笔记；tag 为空表示不过滤（大小写不敏感匹配）。
func filterNotes(notes []Note, opt listOptions) []Note {
	if opt.tag == "" {
		return notes
	}
	var out []Note
	for _, n := range notes {
		for _, tg := range n.Tags {
			if strings.EqualFold(tg, opt.tag) {
				out = append(out, n)
				break
			}
		}
	}
	return out
}

// cmdList 列出全部笔记，可经 opt 按标签过滤，返回渲染后的多行文本。
func cmdList(opt listOptions) string {
	notes := filterNotes(listNotes(), opt)
	if len(notes) == 0 {
		return "没有匹配的笔记"
	}
	var sb strings.Builder
	for _, n := range notes {
		mark := " "
		if n.Done {
			mark = "x"
		}
		tagStr := ""
		if len(n.Tags) > 0 {
			tagStr = "  #" + strings.Join(n.Tags, " #")
		}
		fmt.Fprintf(&sb, "[%s] #%d %s%s\n    %s\n", mark, n.ID, n.Text, tagStr, n.CreatedAt)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// cmdSearch 按内容或标签搜索（大小写不敏感），返回渲染后的多行文本。
func cmdSearch(q string) string {
	notes := load()
	q = strings.ToLower(q)
	var sb strings.Builder
	hits := 0
	for _, n := range notes {
		textHit := strings.Contains(strings.ToLower(n.Text), q)
		tagHit := false
		for _, tg := range n.Tags {
			if strings.Contains(strings.ToLower(tg), q) {
				tagHit = true
				break
			}
		}
		if textHit || tagHit {
			mark := " "
			if n.Done {
				mark = "x"
			}
			fmt.Fprintf(&sb, "[%s] #%d %s\n", mark, n.ID, n.Text)
			hits++
		}
	}
	if hits == 0 {
		return "没找到匹配: " + q
	}
	return strings.TrimRight(sb.String(), "\n")
}

// cmdRm 删除某条笔记，返回结果文案或错误（编号不存在时）。
func cmdRm(id int) (string, error) {
	notes := load()
	idx := -1
	for i := range notes {
		if notes[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return "", fmt.Errorf("没找到编号: %d", id)
	}
	notes = append(notes[:idx], notes[idx+1:]...)
	save(notes)
	return fmt.Sprintf("已删除 #%d", id), nil
}

// cmdEdit 修改某条笔记的正文或标签，返回结果文案或错误（编号不存在时）。
func cmdEdit(id int, args []string) (string, error) {
	if len(args) < 1 {
		return "", fmt.Errorf("用法: go-notes edit <编号> <新内容> [-tag a,b]")
	}
	tags := []string{}
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "-tag" && i+1 < len(args) {
			tags = parseTags(args[i+1])
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	if len(rest) == 0 {
		return "", fmt.Errorf("用法: go-notes edit <编号> <新内容> [-tag a,b]")
	}
	notes := load()
	found := false
	for i := range notes {
		if notes[i].ID == id {
			notes[i].Text = strings.Join(rest, " ")
			notes[i].Tags = tags
			found = true
			break
		}
	}
	if !found {
		return "", fmt.Errorf("没找到编号: %d", id)
	}
	save(notes)
	return fmt.Sprintf("已修改 #%d：%s", id, strings.Join(rest, " ")), nil
}

// cmdClear 清空全部笔记，返回结果文案。
func cmdClear() string {
	save([]Note{})
	return "已清空全部笔记"
}

// cmdDone 标记某条笔记为完成，返回结果文案或错误（编号不存在时）。
func cmdDone(id int) (string, error) {
	notes := load()
	found := false
	for i := range notes {
		if notes[i].ID == id {
			notes[i].Done = true
			found = true
		}
	}
	if !found {
		return "", fmt.Errorf("没找到编号: %d", id)
	}
	save(notes)
	return fmt.Sprintf("已标记完成 #%d", id), nil
}

func usage() {
	fmt.Print(`go-notes 本地速记本

用法:
  go-notes add <内容> [-tag a,b]   记一条笔记
  go-notes list [-tag 工作]         列出全部（可按标签过滤）
  go-notes search <关键词>          按内容或标签搜索
  go-notes done <编号>             标记完成
  go-notes rm <编号>               删除笔记
  go-notes edit <编号> <内容> [-tag a,b]   修改笔记
  go-notes clear                   清空全部笔记
`)
}

func main() {
	// -mode 决定运行模式：cli=命令行（默认），web=网页界面。
	// 用 flag 解析 -mode，其余参数仍按原样交给子命令处理。
	mode := flag.String("mode", "cli", "运行模式：cli=命令行, web=网页界面")
	flag.Parse()

	if *mode == "web" {
		addr := ":8080"
		if err := StartServer(addr); err != nil {
			fmt.Fprintf(os.Stderr, "启动 Web 服务失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	args := flag.Args()
	if len(args) < 1 {
		usage()
		return
	}
	switch args[0] {
	case "add":
		out, err := cmdAdd(args[1:])
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(out)
	case "list":
		opt := listOptions{}
		for i := 1; i < len(args); i++ {
			if args[i] == "-tag" && i+1 < len(args) {
				opt.tag = strings.TrimSpace(args[i+1])
				i++
			}
		}
		fmt.Println(cmdList(opt))
	case "search":
		if len(args) < 2 {
			fmt.Println("用法: go-notes search <关键词>")
			return
		}
		fmt.Println(cmdSearch(strings.Join(args[1:], " ")))
	case "done":
		if len(args) < 2 {
			fmt.Println("用法: go-notes done <编号>")
			return
		}
		var id int
		if _, err := fmt.Sscanf(args[1], "%d", &id); err != nil {
			fmt.Println("编号需要是数字")
			return
		}
		out, err := cmdDone(id)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(out)
	case "rm":
		if len(args) < 2 {
			fmt.Println("用法: go-notes rm <编号>")
			return
		}
		var id int
		if _, err := fmt.Sscanf(args[1], "%d", &id); err != nil {
			fmt.Println("编号需要是数字")
			return
		}
		out, err := cmdRm(id)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(out)
	case "edit":
		if len(args) < 3 {
			fmt.Println("用法: go-notes edit <编号> <新内容> [-tag a,b]")
			return
		}
		var id int
		if _, err := fmt.Sscanf(args[1], "%d", &id); err != nil {
			fmt.Println("编号需要是数字")
			return
		}
		out, err := cmdEdit(id, args[2:])
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(out)
	case "clear":
		fmt.Println(cmdClear())
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Println("未知命令:", args[0])
		usage()
	}
}
