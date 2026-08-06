// go-notes 是一个纯标准库实现的本地命令行速记本。
// 数据落在当前目录的 notes.json 里，不依赖任何数据库或外部服务。
// 支持 add（记一条）、list（列全部）、search（按关键词搜）、done（标记完成）。
package main

import (
	"encoding/json"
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

const dataFile = "notes.json"

// load 读取所有笔记；文件不存在时返回空切片而不是报错。
func load() []Note {
	b, err := os.ReadFile(dataFile)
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

// save 把笔记写回文件，带缩进方便人直接看。
func save(notes []Note) {
	b, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		fmt.Println("序列化失败:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(dataFile, b, 0o644); err != nil {
		fmt.Println("写入失败:", err)
		os.Exit(1)
	}
}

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

func cmdAdd(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: go-notes add <内容>  [-tag a,b]")
		return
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
		fmt.Println("用法: go-notes add <内容>  [-tag a,b]")
		return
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
	fmt.Printf("已记录 #%d：%s\n", n.ID, n.Text)
}

func cmdList() {
	notes := load()
	if len(notes) == 0 {
		fmt.Println("还没有任何笔记，先用 add 记一条吧")
		return
	}
	// 按 ID 升序展示
	sort.Slice(notes, func(i, j int) bool { return notes[i].ID < notes[j].ID })
	for _, n := range notes {
		mark := " "
		if n.Done {
			mark = "x"
		}
		tagStr := ""
		if len(n.Tags) > 0 {
			tagStr = "  #" + strings.Join(n.Tags, " #")
		}
		fmt.Printf("[%s] #%d %s%s\n    %s%s\n", mark, n.ID, n.Text, tagStr, n.CreatedAt, "")
	}
}

func cmdSearch(q string) {
	notes := load()
	q = strings.ToLower(q)
	hits := 0
	for _, n := range notes {
		if strings.Contains(strings.ToLower(n.Text), q) {
			mark := " "
			if n.Done {
				mark = "x"
			}
			fmt.Printf("[%s] #%d %s\n", mark, n.ID, n.Text)
			hits++
		}
	}
	if hits == 0 {
		fmt.Println("没找到匹配:", q)
	}
}

func cmdDone(id int) {
	notes := load()
	found := false
	for i := range notes {
		if notes[i].ID == id {
			notes[i].Done = true
			found = true
		}
	}
	if !found {
		fmt.Println("没找到编号:", id)
		return
	}
	save(notes)
	fmt.Printf("已标记完成 #%d\n", id)
}

func usage() {
	fmt.Print(`go-notes 本地速记本

用法:
  go-notes add <内容> [-tag a,b]   记一条笔记
  go-notes list                    列出全部
  go-notes search <关键词>          按内容搜索
  go-notes done <编号>             标记完成
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	switch os.Args[1] {
	case "add":
		cmdAdd(os.Args[2:])
	case "list":
		cmdList()
	case "search":
		if len(os.Args) < 3 {
			fmt.Println("用法: go-notes search <关键词>")
			return
		}
		cmdSearch(strings.Join(os.Args[2:], " "))
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("用法: go-notes done <编号>")
			return
		}
		var id int
		if _, err := fmt.Sscanf(os.Args[2], "%d", &id); err != nil {
			fmt.Println("编号需要是数字")
			return
		}
		cmdDone(id)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Println("未知命令:", os.Args[1])
		usage()
	}
}
