package service

import (
	"fmt"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WorkbenchTask enriches the existing todo contract without replacing legacy APIs.
type WorkbenchTask = TodoItem

type WorkbenchDocument struct {
	Path       string `json:"path"`
	Title      string `json:"title"`
	ModifiedAt string `json:"modifiedAt"`
	// Type 是 frontmatter 的 type/类型 约定值（ba-requirement / design-doc /
	// meeting / outlook ...），供项目资料页按类型分组筛选；未标注时为空串。
	Type string `json:"type,omitempty"`
}

type WorkbenchProgress struct {
	ID        string `json:"id"`
	TaskID    string `json:"taskId"`
	FilePath  string `json:"filePath"`
	TaskTitle string `json:"taskTitle"`
	Project   string `json:"project"`
	Note      string `json:"note"`
	At        string `json:"at"`
}

// WorkbenchDeliverable 是项目交付物（文章、报告、表格、PPT 等）在项目页的投影。
// 约定放在 Projects/<name>/Deliverables/ 下，用 frontmatter 标注类型与阶段，
// 让 AI 与用户都能按「初稿 / 修改稿 / 最终版」持续推进同一份产物。
type WorkbenchDeliverable struct {
	Path       string `json:"path"`
	Title      string `json:"title"`
	Type       string `json:"type"`
	Stage      string `json:"stage"`
	Version    string `json:"version"`
	ModifiedAt string `json:"modifiedAt"`
}

type WorkbenchProject struct {
	Name         string                 `json:"name"`
	Path         string                 `json:"path"`
	Folder       string                 `json:"folder"`
	Status       string                 `json:"status"`
	Phase        string                 `json:"phase"`
	CoreQuestion string                 `json:"coreQuestion"`
	Background   string                 `json:"background"`
	NextStep     string                 `json:"nextStep"`
	TechStack    []string               `json:"techStack"`
	TaskIDs      []string               `json:"taskIds"`
	Notes        []WorkbenchDocument    `json:"notes"`
	Deliverables []WorkbenchDeliverable `json:"deliverables"`
	// Milestones 是 project.md frontmatter 里的里程碑投影，按文档顺序返回。
	Milestones []WorkbenchMilestone `json:"milestones"`
	// Retrospective 是复盘文件路径；未生成复盘时为空串。
	Retrospective string `json:"retrospective"`
	ModifiedAt    string `json:"modifiedAt"`
}

// WorkbenchMilestone 是单个里程碑。frontmatter 列表项约定：
//   - [ ] 里程碑名称 #due/2027-01-24
//
// 前缀 [x] 表示已完成；日期可省略（无日期的里程碑只按文档顺序展示）。
type WorkbenchMilestone struct {
	Name string `json:"name"`
	Date string `json:"date"` // YYYY-MM-DD；未标注 #due/ 时为空串
	Done bool   `json:"done"`
}

type WorkbenchBook struct {
	Name              string                `json:"name"`
	Path              string                `json:"path"`
	Folder            string                `json:"folder"`
	Status            string                `json:"status"`
	Progress          float64               `json:"progress"`
	Projects          []string              `json:"projects"`
	Chapters          []WorkbenchDocument   `json:"chapters"`
	NoteCount         int                   `json:"noteCount"`
	ReviewCount       int                   `json:"reviewCount"`
	Attachments       []WorkbenchAttachment `json:"attachments"`
	StudyPlanPath     string                `json:"studyPlanPath"`
	SourceRecordsPath string                `json:"sourceRecordsPath"`
	// RoadmapDone / RoadmapTotal：本书章节被各路径文档（kind: roadmap）勾选的只读投影。
	// 路径勾选项的双链目标解析到本书文件夹内的章节文档时计入（同一文档多篇路径去重，
	// 任一路径勾选即视为完成）；书架进度仍以 book.md 手填 progress 为准，此处只作对照展示。
	RoadmapDone  int `json:"roadmapDone"`
	RoadmapTotal int `json:"roadmapTotal"`
}

type InterviewCard struct {
	ID           string `json:"id"`
	FilePath     string `json:"filePath"`
	LineIndex    int    `json:"lineIndex"`
	Comment      string `json:"comment"`
	Question     string `json:"question"`
	Answer       string `json:"answer"`
	Level        string `json:"level"`
	Interval     int    `json:"interval"`
	Due          string `json:"due"`
	Reps         int    `json:"reps"`
	Failures     int    `json:"failures"`
	LastReviewed string `json:"lastReviewed"`
	Weak         bool   `json:"weak"`
	// Source 是蒸馏时的实战案例来源（srs JSON 的 source 字段，如 "Projects/商城"）；
	// 手写卡片无此字段（空串）。
	Source string `json:"source"`
}

type WorkbenchRadar struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// WorkbenchAgentEvent 是 Agent 经 MCP append_worklog 写入的一条工作日志，
// 来源文件 Daily/Agent/<date>.md（与人工日报隔离）。
type WorkbenchAgentEvent struct {
	Time    string `json:"time"`
	Agent   string `json:"agent"`
	Content string `json:"content"`
}

type WorkbenchSnapshot struct {
	Date        string                `json:"date"`
	Tasks       []*WorkbenchTask      `json:"tasks"`
	Projects    []WorkbenchProject    `json:"projects"`
	Books       []WorkbenchBook       `json:"books"`
	Cards       []InterviewCard       `json:"cards"`
	Progress    []WorkbenchProgress   `json:"progress"`
	AgentEvents []WorkbenchAgentEvent `json:"agentEvents"`
	Radar       WorkbenchRadar        `json:"radar"`
	Documents   []WorkbenchDocument   `json:"documents"`
	IndexedAt   string                `json:"indexedAt"`
	Warnings    []string              `json:"warnings"`
}

// GetWorkbench derives every field from the current Markdown, without a cache or database.
func (s *TodoService) GetWorkbench(workspacePath, date string) (*WorkbenchSnapshot, error) {
	if _, err := workbenchDate(date); err != nil {
		return nil, err
	}
	s.workbenchMu.RLock()
	defer s.workbenchMu.RUnlock()
	files, warnings, err := readWorkbenchFiles(workspacePath)
	if err != nil {
		return nil, err
	}
	snapshot := &WorkbenchSnapshot{
		Date: date, Tasks: []*WorkbenchTask{}, Projects: []WorkbenchProject{}, Books: []WorkbenchBook{},
		Cards: []InterviewCard{}, Progress: []WorkbenchProgress{}, AgentEvents: []WorkbenchAgentEvent{}, Documents: []WorkbenchDocument{},
		Radar: WorkbenchRadar{Path: "Learning/技术雷达.md"}, IndexedAt: time.Now().Format(time.RFC3339Nano), Warnings: warnings,
	}
	// 交付物与复盘按项目文件夹归类，第二轮再挂到 WorkbenchProject 上：
	// frontmatter 只有在首轮扫描时可得，Documents 投影里不含 props。
	deliverablesByFolder := map[string][]WorkbenchDeliverable{}
	retrospectiveByFolder := map[string]string{}
	for _, file := range files {
		parts := strings.Split(file.path, "/")
		// Template sources remain accessible through TemplateService and the editor.
		if len(parts) > 1 && strings.EqualFold(parts[0], templatesDirName) {
			continue
		}
		document := workbenchDocument(file)
		snapshot.Documents = append(snapshot.Documents, document)
		snapshot.Tasks = append(snapshot.Tasks, parseWorkbenchTasks(file)...)
		if len(parts) == 3 && strings.EqualFold(parts[0], "Projects") && strings.EqualFold(parts[2], "project.md") {
			name := workbenchText(file.props, "name", "title", "名称", "项目名称", "项目")
			if name == "" {
				name = workbenchHeadingTitle(file, parts[1])
			}
			snapshot.Projects = append(snapshot.Projects, WorkbenchProject{
				Name: name, Path: file.path, Folder: path.Dir(file.path),
				Status:       workbenchTextDefault(file.props, "进行中", "status", "状态"),
				Phase:        workbenchText(file.props, "phase", "阶段", "当前阶段"),
				CoreQuestion: workbenchText(file.props, "coreQuestion", "core_question", "核心问题", "关键问题"),
				Background:   workbenchText(file.props, "background", "背景", "背景信息"),
				NextStep:     workbenchText(file.props, "nextStep", "next_step", "下一步", "下一步行动"),
				TechStack:    workbenchList(file.props, "techStack", "tech_stack", "stack", "技术栈", "关联技术"),
				Milestones:   workbenchMilestones(file.props),
				TaskIDs:      []string{}, Notes: []WorkbenchDocument{}, Deliverables: []WorkbenchDeliverable{},
				ModifiedAt: file.modifiedAt,
			})
		}
		if len(parts) >= 4 && strings.EqualFold(parts[0], "Projects") && strings.EqualFold(parts[2], "Deliverables") {
			folder := "Projects/" + parts[1]
			title := workbenchText(file.props, "title", "name", "名称", "标题")
			if title == "" {
				title = workbenchHeadingTitle(file, strings.TrimSuffix(path.Base(file.path), path.Ext(file.path)))
			}
			deliverablesByFolder[folder] = append(deliverablesByFolder[folder], WorkbenchDeliverable{
				Path: file.path, Title: title,
				Type:       workbenchTextDefault(file.props, "doc", "deliverableType", "deliverable_type", "类型", "交付物类型"),
				Stage:      workbenchTextDefault(file.props, "draft", "stage", "阶段", "交付阶段"),
				Version:    workbenchText(file.props, "version", "版本"),
				ModifiedAt: file.modifiedAt,
			})
		}
		if len(parts) == 3 && strings.EqualFold(parts[0], "Projects") && workbenchRetrospectiveName(parts[2]) {
			retrospectiveByFolder["Projects/"+parts[1]] = file.path
		}
		if len(parts) == 3 && strings.EqualFold(parts[0], "Learning") && strings.EqualFold(parts[2], "book.md") {
			name := workbenchText(file.props, "name", "title", "名称", "书名", "分册名", "分册名称")
			if name == "" {
				name = workbenchHeadingTitle(file, parts[1])
			}
			progress, _ := strconv.ParseFloat(strings.TrimSuffix(workbenchText(file.props, "progress", "进度", "研读进度", "阅读进度"), "%"), 64)
			progress = math.Max(0, math.Min(100, progress))
			snapshot.Books = append(snapshot.Books, WorkbenchBook{
				Name: name, Path: file.path, Folder: path.Dir(file.path),
				Status: workbenchTextDefault(file.props, "在学", "status", "状态"), Progress: progress,
				Projects: workbenchList(file.props, "projects", "relatedProjects", "关联项目", "项目"), Chapters: []WorkbenchDocument{},
			})
		}
		if len(parts) > 1 && strings.EqualFold(parts[0], "Learning") {
			cards, cardWarnings := parseWorkbenchCards(file)
			snapshot.Cards = append(snapshot.Cards, cards...)
			snapshot.Warnings = append(snapshot.Warnings, cardWarnings...)
		}
		if strings.EqualFold(file.path, "Learning/技术雷达.md") {
			snapshot.Radar = WorkbenchRadar{Path: file.path, Content: file.content}
		}
	}
	for i := range snapshot.Projects {
		project := &snapshot.Projects[i]
		if items, ok := deliverablesByFolder[project.Folder]; ok {
			project.Deliverables = items
		}
		if retro := retrospectiveByFolder[project.Folder]; retro != "" {
			project.Retrospective = retro
		}
		for _, task := range snapshot.Tasks {
			if workbenchProjectMatches(task, *project) {
				task.Project, task.ProjectPath = project.Name, project.Path
				project.TaskIDs = append(project.TaskIDs, task.ID)
			}
		}
		for _, document := range snapshot.Documents {
			if !strings.HasPrefix(document.Path, project.Folder+"/") {
				continue
			}
			project.ModifiedAt = workbenchLatestTime(project.ModifiedAt, document.ModifiedAt)
			if document.Path == project.Path || strings.EqualFold(path.Base(document.Path), "Tasks.md") {
				continue
			}
			// 交付物与复盘有独立字段，不再混入普通笔记列表。
			if strings.HasPrefix(document.Path, project.Folder+"/Deliverables/") {
				continue
			}
			if document.Path == project.Retrospective {
				continue
			}
			project.Notes = append(project.Notes, document)
		}
	}
	roadmapTargets := roadmapChapterTargets(files)
	for i := range snapshot.Books {
		book := &snapshot.Books[i]
		chapterPaths := map[string]bool{}
		for _, document := range snapshot.Documents {
			if strings.HasPrefix(document.Path, book.Folder+"/") && document.Path != book.Path && document.Path != book.Folder+"/sources.md" && document.Path != book.Folder+"/ai-plan.md" {
				chapterPaths[document.Path] = true
				book.Chapters = append(book.Chapters, document)
			}
		}
		book.NoteCount = len(book.Chapters)
		// 路径勾选投影：双链目标解析到本书章节文档的计入 RoadmapTotal，已勾选计入 RoadmapDone。
		// 整册链接（指向 book.md 本身）与解析不到文档的目标天然落在 chapterPaths 之外。
		seen := map[string]bool{}
		for target, done := range roadmapTargets {
			resolved := workbenchResolveLinkTarget(target, snapshot.Documents)
			if !chapterPaths[resolved] || seen[resolved] {
				continue
			}
			seen[resolved] = true
			book.RoadmapTotal++
			if done {
				book.RoadmapDone++
			}
		}
		if err := workbenchBookSources(workspacePath, book); err != nil {
			snapshot.Warnings = append(snapshot.Warnings, fmt.Sprintf("无法完整读取 %s 的来源资料：%v", book.Name, err))
		}
		for _, card := range snapshot.Cards {
			if workbenchCardBelongsToBook(card, *book, files) && card.LastReviewed != date && (card.Due == "" || card.Due <= date) {
				book.ReviewCount++
			}
		}
	}
	for _, task := range snapshot.Tasks {
		for i := range task.Progress {
			task.Progress[i].Project = task.Project
		}
		snapshot.Progress = append(snapshot.Progress, task.Progress...)
	}
	snapshot.AgentEvents = readWorkbenchAgentEvents(workspacePath, date)
	sort.SliceStable(snapshot.Cards, func(i, j int) bool { return snapshot.Cards[i].Due < snapshot.Cards[j].Due })
	sort.SliceStable(snapshot.Progress, func(i, j int) bool { return workbenchProgressBefore(snapshot.Progress[j], snapshot.Progress[i]) })
	return snapshot, nil
}

func workbenchProperty(props map[string]PropValue, aliases ...string) (PropValue, bool) {
	for _, alias := range aliases {
		if value, ok := props[alias]; ok && !value.IsEmpty() {
			return value, true
		}
	}
	normalize := func(key string) string {
		return strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(key))
	}
	keys := make([]string, 0, len(props))
	for key := range props {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, alias := range aliases {
		for _, key := range keys {
			if normalize(key) == normalize(alias) && !props[key].IsEmpty() {
				return props[key], true
			}
		}
	}
	return PropValue{}, false
}

func workbenchText(props map[string]PropValue, aliases ...string) string {
	if value, ok := workbenchProperty(props, aliases...); ok {
		return strings.TrimSpace(value.StringValue())
	}
	return ""
}

func workbenchTextDefault(props map[string]PropValue, fallback string, aliases ...string) string {
	if value := workbenchText(props, aliases...); value != "" {
		return value
	}
	return fallback
}

// workbenchMilestones 解析 project.md frontmatter 的 milestones 列表为结构化里程碑。
// 列表项格式：`- [ ] 名称 #due/2027-01-24`——前缀 [x] 表示已完成，
// #due/ 日期可省略；解析不了任何信息的空项跳过。
func workbenchMilestones(props map[string]PropValue) []WorkbenchMilestone {
	items := workbenchList(props, "milestones", "里程碑")
	out := make([]WorkbenchMilestone, 0, len(items))
	for _, item := range items {
		text := strings.TrimSpace(item)
		done := false
		switch {
		case strings.HasPrefix(text, "[x]"), strings.HasPrefix(text, "[X]"):
			done = true
			text = strings.TrimSpace(text[3:])
		case strings.HasPrefix(text, "[ ]"):
			text = strings.TrimSpace(text[3:])
		}
		date := ""
		if idx := strings.Index(text, "#due/"); idx >= 0 {
			date = strings.TrimSpace(text[idx+len("#due/"):])
			if space := strings.IndexAny(date, " \t"); space >= 0 {
				date = date[:space]
			}
			text = strings.TrimSpace(text[:idx])
		}
		if text == "" && date == "" {
			continue
		}
		out = append(out, WorkbenchMilestone{Name: text, Date: date, Done: done})
	}
	return out
}

func workbenchList(props map[string]PropValue, aliases ...string) []string {
	result := []string{}
	value, ok := workbenchProperty(props, aliases...)
	if !ok {
		return result
	}
	items := value.List
	if value.Kind != KindList {
		items = strings.FieldsFunc(value.StringValue(), func(r rune) bool { return r == ',' || r == '，' || r == ';' || r == '；' })
	}
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func workbenchHeadingTitle(file workbenchFile, fallback string) string {
	for i, line := range file.lines {
		if file.visible[i] {
			if match := workbenchHeadingRE.FindStringSubmatch(line.text); match != nil {
				return strings.TrimSpace(match[2])
			}
		}
	}
	return fallback
}

// workbenchResolveLinkTarget 把双链目标解析为工作区文档路径：优先按文件名去扩展名
// 精确匹配（与图谱的 base→path 口径一致），其次按文档标题匹配；找不到返回空串。
func workbenchResolveLinkTarget(target string, documents []WorkbenchDocument) string {
	for _, document := range documents {
		if strings.EqualFold(strings.TrimSuffix(path.Base(document.Path), path.Ext(document.Path)), target) {
			return document.Path
		}
	}
	for _, document := range documents {
		if strings.EqualFold(document.Title, target) {
			return document.Path
		}
	}
	return ""
}

func workbenchDocument(file workbenchFile) WorkbenchDocument {
	title := workbenchText(file.props, "title", "name", "名称", "项目名称", "书名")
	if title == "" {
		title = workbenchHeadingTitle(file, strings.TrimSuffix(path.Base(file.path), path.Ext(file.path)))
	}
	return WorkbenchDocument{Path: file.path, Title: title, ModifiedAt: file.modifiedAt, Type: workbenchText(file.props, "type", "类型")}
}

func workbenchProjectMatches(task *TodoItem, project WorkbenchProject) bool {
	if task.ProjectPath != "" {
		return strings.EqualFold(task.ProjectPath, project.Path)
	}
	return task.Project != "" && (task.Project == project.Name || task.Project == path.Base(project.Folder) || strings.EqualFold(task.Project, project.Folder))
}

func workbenchLatestTime(a, b string) string {
	left, leftErr := time.Parse(time.RFC3339Nano, a)
	right, rightErr := time.Parse(time.RFC3339Nano, b)
	if rightErr == nil && (leftErr != nil || right.After(left)) {
		return b
	}
	return a
}

func workbenchCardBelongsToBook(card InterviewCard, book WorkbenchBook, files []workbenchFile) bool {
	if strings.HasPrefix(card.FilePath, book.Folder+"/") {
		return true
	}
	for _, file := range files {
		if file.path != card.FilePath {
			continue
		}
		for _, related := range workbenchList(file.props, "book", "books", "technology", "分册", "技术") {
			if related == book.Name || related == path.Base(book.Folder) || related == book.Folder {
				return true
			}
		}
	}
	return strings.HasPrefix(card.FilePath, "Learning/面试宝典/") && strings.HasPrefix(strings.ToLower(path.Base(card.FilePath)), strings.ToLower(path.Base(book.Folder)))
}

// workbenchRetrospectiveName 识别项目复盘文件。约定为 复盘.md，
// 同时兼容英文命名，避免用户自建项目时因文件名不同而丢失复盘入口。
func workbenchRetrospectiveName(name string) bool {
	switch strings.ToLower(name) {
	case "复盘.md", "retrospective.md", "retro.md":
		return true
	}
	return false
}
