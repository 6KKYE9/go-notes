# go-notes

灵感来了想记一笔，打开笔记 App 又要登录又要同步，太沉了。

本地命令行速记本。数据存在当前目录的 `notes.json`，不连网、不依赖数据库。

## 用法

```powershell
go run .
```

也可以直接跑子命令：

```powershell
go run . add 明天和客户端对一下需求 -tag 工作,会议
go run . list
go run . search 需求
go run . done 1
```

### 网页界面（Web UI）

用标准库 `net/http` 实现，不需要 C 编译器，开箱即跑：

```powershell
go run . -mode web
# 或编译后运行
go build -o notes.exe .
.\notes.exe -mode web
```

启动后浏览器访问 **http://localhost:8080**，可以：

- 新增笔记（内容 + 标签）
- 查看全部笔记（完成的高亮置灰）
- 按关键词实时搜索（同时匹配正文与标签）
- 按标签过滤
- 标记某条为完成、删除某条

数据接口：`GET /api/list?tag=`、`GET /api/search?q=`、`POST /api/add`、`POST /api/done`、`POST /api/rm`，前端为内联 HTML/JS 单文件。

## 子命令

| 命令 | 说明 |
|------|------|
| `add <内容> [-tag a,b]` | 记一条笔记，可带标签 |
| `list [-tag 工作]` | 列出全部，按编号升序，完成的标 `[x]`，可按标签过滤 |
| `search <关键词>` | 按内容或标签包含匹配（大小写不敏感） |
| `done <编号>` | 标记某条为完成 |
| `rm <编号>` | 删除某条笔记 |
| `edit <编号> <内容> [-tag a,b]` | 修改某条笔记的正文或标签 |
| `clear` | 清空全部笔记 |

## 设计要点

- 数据用 `encoding/json` 存成带缩进的 `notes.json`，人也能直接看懂、手改。
- `nextID` 取现有最大编号 +1，避免复用已删除编号造成混淆。
- 标签支持 `a,b` 或 `a b c` 两种写法，内部统一成切片。
- `load`/`save` 内部拆出 `loadFromFile`/`saveToFile`，默认文件可被测试替换成临时文件，零副作用。
- Web 层（`server.go`）复用命令行的 `cmdAdd`/`cmdDone`/`listNotes`/`load`，前后端共用同一份数据逻辑。

## 测试

带了 `main_test.go`，覆盖解析、增删查、文件往返等核心逻辑：

```powershell
go test ./...
```

用例包括：

- `parseTags`：`,` 与空格分隔、空白过滤
- `nextID`：空切片返回 1、取最大值 +1
- `load`/`save`：JSON 往返、文件不存在返回空切片
- `cmdAdd`：写入并落盘、编号自增、用法错误
- `cmdList` / `cmdSearch`：按内容匹配（大小写不敏感）、无命中提示
- `cmdDone`：标记完成并落盘、编号不存在报错

没有加密、没有同步，就是一个本地小本子，别把它当严肃笔记软件用。
