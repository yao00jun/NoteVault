package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type workbenchTaskWriter interface {
	UpdateWorkbenchTask(string, string, int, string, string, string, string) error
}

func workbenchWriter(t *testing.T, service *TodoService) workbenchTaskWriter {
	t.Helper()
	writer, ok := any(service).(workbenchTaskWriter)
	if !ok {
		t.Fatal("TodoService must provide stale-checked task mutations")
	}
	return writer
}

func TestWorkbenchProgressIsReadableAndReconstructableFromItsProject(t *testing.T) {
	root := t.TempDir()
	relative := "Projects/商城/Tasks.md"
	source := "\ufeff# Tasks\r\n\r\n- [ ] [US] 订单接口 #date/2026-09-08  \r\n  - 保留已有细节\r\n\r\n- [ ] Next\r\n尾注"
	daily := "# 私人日记\r\n保留流水账\r\n\r\n## 工作进展\r\n- 08:00 · 历史镜像 <!-- workbench-mirror: {\"id\":\"legacy\",\"taskId\":\"Projects/商城/Tasks.md:2\",\"filePath\":\"Projects/商城/Tasks.md\",\"taskTitle\":\"订单接口\",\"project\":\"商城\",\"note\":\"历史镜像\",\"at\":\"2026-09-08T08:00:00+08:00\"} -->\r\n"
	workbenchWrite(t, root, relative, source)
	workbenchWrite(t, root, "Daily/2026-09-08.md", daily)
	service := NewTodoService()
	task := workbenchSnapshot(t, service, root, "2026-09-08").Tasks[0]
	note := "接口已联调，等待验证 <5ms>"
	if err := workbenchWriter(t, service).UpdateWorkbenchTask(root, relative, task.LineIndex, task.SourceLine, "progress", note, "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	updated := workbenchRead(t, root, relative)
	if !strings.HasPrefix(updated, "\ufeff# Tasks\r\n\r\n"+task.SourceLine+"\r\n") || !strings.HasSuffix(updated, "  - 保留已有细节\r\n\r\n- [ ] Next\r\n尾注") || !strings.Contains(updated, "  - 2026-09-08 ") {
		t.Fatalf("task progress must preserve unrelated bytes and remain readable: %q", updated)
	}
	if strings.Count(updated, "\n") != strings.Count(updated, "\r\n") {
		t.Fatal("progress changed the note's CRLF endings")
	}
	if got := workbenchRead(t, root, "Daily/2026-09-08.md"); got != daily {
		t.Fatalf("project progress must leave the existing diary unchanged: %q", got)
	}
	rebuilt := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
	if len(rebuilt.Progress) != 1 || len(rebuilt.Tasks[0].Progress) != 1 || rebuilt.Progress[0].Note != note || rebuilt.Progress[0].ID == "" || !strings.HasPrefix(rebuilt.Progress[0].At, "2026-09-08T") {
		t.Fatalf("progress reconstructs once from the original task without counting a legacy diary mirror: %#v", rebuilt.Progress)
	}
	if rebuilt.Progress[0].TaskID != rebuilt.Tasks[0].ID || rebuilt.Progress[0].FilePath != relative {
		t.Fatalf("progress belongs to its current Markdown task: %#v", rebuilt.Progress[0])
	}
}

func TestWorkbenchProgressOnDailyTaskDoesNotDuplicateItself(t *testing.T) {
	root := t.TempDir()
	workbenchWrite(t, root, "Daily/2026-09-08.md", "- [ ] 自己的日记任务")
	service := NewTodoService()
	writer := workbenchWriter(t, service)
	if err := writer.UpdateWorkbenchTask(root, "Daily/2026-09-08.md", 0, "- [ ] 自己的日记任务", "progress", "第一条", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
	if len(snapshot.Tasks) != 1 || len(snapshot.Progress) != 1 || strings.Count(workbenchRead(t, root, "Daily/2026-09-08.md"), "第一条") > 2 {
		t.Fatalf("a task already in today's diary needs only one source entry: %#v", snapshot)
	}
}

func TestWorkbenchTaskCompletionAndBlockerClearPreserveMarkdown(t *testing.T) {
	root := t.TempDir()
	line := "  * [ ] [DTS] 修复问题 #custom/保留 #status/blocked (卡点: 缺权限)  "
	source := "# Work\r\n" + line + "\r\n正文保持不变"
	workbenchWrite(t, root, "Tasks.md", source)
	service := NewTodoService()
	writer := workbenchWriter(t, service)
	if err := writer.UpdateWorkbenchTask(root, "Tasks.md", 1, line, "toggle", "", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	completed := workbenchSnapshot(t, service, root, "2026-09-08").Tasks[0]
	if !completed.Completed || completed.CompletedAt != "2026-09-08" || completed.Status != "done" || !strings.Contains(completed.SourceLine, "#custom/保留") || !strings.HasSuffix(completed.SourceLine, "  ") {
		t.Fatalf("completion metadata: %#v", completed)
	}
	if err := writer.UpdateWorkbenchTask(root, "Tasks.md", 1, completed.SourceLine, "toggle", "", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	if got := workbenchRead(t, root, "Tasks.md"); got != source {
		t.Fatalf("toggle twice restores the exact original Markdown: %q", got)
	}
	if err := writer.UpdateWorkbenchTask(root, "Tasks.md", 1, line, "blocker", "", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	cleared := workbenchSnapshot(t, service, root, "2026-09-08").Tasks[0]
	if cleared.Status == "blocked" || cleared.Blocker != "" || strings.Contains(cleared.SourceLine, "#status/blocked") || strings.Contains(cleared.SourceLine, "卡点") {
		t.Fatalf("clear removes both blocker sources: %#v", cleared)
	}
	if err := writer.UpdateWorkbenchTask(root, "Tasks.md", 1, cleared.SourceLine, "blocker", "环境（测试）权限缺失", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	blocked := workbenchSnapshot(t, service, root, "2026-09-08").Tasks[0]
	if blocked.Blocker != "环境（测试）权限缺失" || blocked.Status != "blocked" || !strings.HasSuffix(workbenchRead(t, root, "Tasks.md"), "\r\n正文保持不变") {
		t.Fatalf("blockers with parentheses round-trip without changing surrounding text: %#v", blocked)
	}
}

func TestWorkbenchTaskRejectsStaleUnsafeAndInvalidMutations(t *testing.T) {
	root := t.TempDir()
	source := "- [ ] Changed in editor\n```md\n- [ ] example\n```\n"
	workbenchWrite(t, root, "Tasks.md", source)
	writer := workbenchWriter(t, NewTodoService())
	cases := []struct {
		name, relative, expected, action, value, date string
		line                                          int
	}{
		{"stale", "Tasks.md", "- [ ] Original", "toggle", "", "2026-09-08", 0},
		{"out of range", "Tasks.md", "- [ ] Changed in editor", "toggle", "", "2026-09-08", 90},
		{"fence", "Tasks.md", "- [ ] example", "toggle", "", "2026-09-08", 2},
		{"traversal", "../outside.md", "anything", "toggle", "", "2026-09-08", 0},
		{"backslash traversal", "..\\outside.md", "anything", "toggle", "", "2026-09-08", 0},
		{"invalid date", "Tasks.md", "- [ ] Changed in editor", "toggle", "", "2026-02-30", 0},
		{"unknown action", "Tasks.md", "- [ ] Changed in editor", "erase", "", "2026-09-08", 0},
		{"multiline", "Tasks.md", "- [ ] Changed in editor", "progress", "injected\n- [x] task", "2026-09-08", 0},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if err := writer.UpdateWorkbenchTask(root, test.relative, test.line, test.expected, test.action, test.value, test.date); err == nil {
				t.Fatal("unsafe mutation must fail")
			}
			if got := workbenchRead(t, root, "Tasks.md"); got != source {
				t.Fatalf("rejected mutation changed user text: %q", got)
			}
		})
	}
}

func TestWorkbenchProgressDoesNotDependOnDailyStorage(t *testing.T) {
	root := t.TempDir()
	workbenchWrite(t, root, "Projects/A/Tasks.md", "- [ ] Keep me\n")
	workbenchWrite(t, root, "Daily", "this is a file, not a folder")
	err := workbenchWriter(t, NewTodoService()).UpdateWorkbenchTask(root, "Projects/A/Tasks.md", 0, "- [ ] Keep me", "progress", "source only", "2026-09-08")
	if err != nil {
		t.Fatalf("recording project progress must not depend on a Daily folder: %v", err)
	}
	if got := workbenchRead(t, root, "Daily"); got != "this is a file, not a folder" {
		t.Fatalf("progress changed unrelated Daily storage: %q", got)
	}
	snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
	if len(snapshot.Progress) != 1 || snapshot.Progress[0].Note != "source only" || snapshot.Progress[0].FilePath != "Projects/A/Tasks.md" {
		t.Fatalf("the timeline must use the project's task progress: %#v", snapshot.Progress)
	}
}

func TestWorkbenchProgressDoesNotCreateADailyDiary(t *testing.T) {
	for _, relative := range []string{"Projects/A/Tasks.md", "Daily/2020-01-01.md"} {
		t.Run(relative, func(t *testing.T) {
			root := t.TempDir()
			workbenchWrite(t, root, relative, "- [ ] Carryover\n")
			if err := NewTodoService().UpdateWorkbenchTask(root, relative, 0, "- [ ] Carryover", "progress", "advanced today", "2026-09-08"); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(root, "Daily", "2026-09-08.md")); !os.IsNotExist(err) {
				t.Fatalf("progress must not create another daily diary: %v", err)
			}
			snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
			if len(snapshot.Progress) != 1 || snapshot.Progress[0].FilePath != relative {
				t.Fatalf("project and legacy task progress must remain editable at their source: %#v", snapshot.Progress)
			}
		})
	}
}

func TestWorkbenchDailyReportsPersistExactDraftAndPropagateErrors(t *testing.T) {
	service := NewTodoService()
	reports, ok := any(service).(interface {
		ReadDailyReport(string, string) (string, error)
		SaveDailyReport(string, string, string, string) (string, error)
	})
	if !ok {
		t.Fatal("TodoService must expose Markdown daily reports")
	}
	root := t.TempDir()
	if content, err := reports.ReadDailyReport(root, "2026-09-08"); err != nil || content != "" {
		t.Fatalf("a missing report is an empty draft: %q, %v", content, err)
	}
	draft := "主题：【日报】测试\r\n\r\n今日完成：\r\n1. 保留文字  \r\n"
	if relative, err := reports.SaveDailyReport(root, "2026-09-08", draft, ""); err != nil || relative != "Daily/Reports/2026-09-08-日报.md" {
		t.Fatalf("save report: %q, %v", relative, err)
	}
	if content, err := reports.ReadDailyReport(root, "2026-09-08"); err != nil || content != draft {
		t.Fatalf("report draft must round-trip verbatim: %q, %v", content, err)
	}
	if _, err := reports.SaveDailyReport(root, "../outside", draft, ""); err == nil {
		t.Fatal("report date must reject traversal")
	}
	if err := os.MkdirAll(filepath.Join(root, "Daily", "Reports", "2026-09-09-日报.md"), 0750); err != nil {
		t.Fatal(err)
	}
	if _, err := reports.ReadDailyReport(root, "2026-09-09"); err == nil {
		t.Fatal("non-missing read errors must be surfaced")
	}
}

func TestWorkbenchWeeklyReportsPersistExactDraftAndValidateWeek(t *testing.T) {
	service := NewTodoService()
	reports, ok := any(service).(interface {
		ReadWeeklyReport(string, string) (string, error)
		SaveWeeklyReport(string, string, string, string) (string, error)
	})
	if !ok {
		t.Fatal("TodoService must expose Markdown weekly reports")
	}
	root := t.TempDir()
	if content, err := reports.ReadWeeklyReport(root, "2026-W47"); err != nil || content != "" {
		t.Fatalf("a missing weekly report is an empty draft: %q, %v", content, err)
	}
	draft := "主题：【周报】测试\r\n\r\n本周完成：\r\n1. 保留文字  \r\n"
	if relative, err := reports.SaveWeeklyReport(root, "2026-W47", draft, ""); err != nil || relative != "Daily/Reports/2026-W47-周报.md" {
		t.Fatalf("save weekly report: %q, %v", relative, err)
	}
	if content, err := reports.ReadWeeklyReport(root, "2026-W47"); err != nil || content != draft {
		t.Fatalf("weekly report draft must round-trip verbatim: %q, %v", content, err)
	}
	// 周标识非法（非 ISO 周格式 / 路径穿越）一律拒绝
	for _, bad := range []string{"2026W47", "2026-W4", "2026-W478", "../W47", "2026-09-08"} {
		if _, err := reports.SaveWeeklyReport(root, bad, draft, ""); err == nil {
			t.Fatalf("invalid week %q must be rejected", bad)
		}
	}
	// 并发保护：expectedContent 不一致时拒绝覆盖
	if _, err := reports.SaveWeeklyReport(root, "2026-W47", "覆盖", "旧内容"); err == nil {
		t.Fatal("stale expected content must be rejected")
	}
	if err := os.MkdirAll(filepath.Join(root, "Daily", "Reports", "2026-W48-周报.md"), 0750); err != nil {
		t.Fatal(err)
	}
	if _, err := reports.ReadWeeklyReport(root, "2026-W48"); err == nil {
		t.Fatal("non-missing read errors must be surfaced")
	}
}

func TestWorkbenchAddTaskCreatesPortableProjectAndGeneralTasks(t *testing.T) {
	service := NewTodoService()
	adder, ok := any(service).(interface {
		AddWorkbenchTask(string, string, string, string, string, string) error
	})
	if !ok {
		t.Fatal("TodoService must add tasks to Markdown")
	}
	root := t.TempDir()
	workbenchWrite(t, root, "Projects/A/Tasks.md", "# Existing\r\nKeep this paragraph")
	if err := adder.AddWorkbenchTask(root, "Projects/A", "联调接口", "US", "2026-09-10", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	if err := adder.AddWorkbenchTask(root, "", "临时排查", "额外", "", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
	if len(snapshot.Tasks) != 2 {
		t.Fatalf("added tasks reconstruct from Markdown: %#v", snapshot.Tasks)
	}
	for _, task := range snapshot.Tasks {
		if task.Date != "2026-09-08" {
			t.Errorf("new tasks have a scheduling day: %#v", task)
		}
		if task.Type == "US" && (task.Project != "A" || task.Due != "2026-09-10" || task.Title != "联调接口") {
			t.Errorf("project task metadata: %#v", task)
		}
		if task.Type == "额外" && (task.Project != "通用事务" || task.FilePath != "Projects/通用事务/Tasks.md" || task.ProjectPath != "Projects/通用事务/project.md") {
			t.Errorf("a general task must belong to its own project: %#v", task)
		}
	}
	if len(snapshot.Projects) != 1 || snapshot.Projects[0].Name != "通用事务" || len(snapshot.Projects[0].TaskIDs) != 1 {
		t.Errorf("the general project must be discoverable immediately: %#v", snapshot.Projects)
	}
	if _, err := os.Stat(filepath.Join(root, "Daily")); !os.IsNotExist(err) {
		t.Fatalf("adding a task must not create daily storage: %v", err)
	}
	if !strings.HasPrefix(workbenchRead(t, root, "Projects/A/Tasks.md"), "# Existing\r\nKeep this paragraph\r\n") {
		t.Fatal("adding a task must preserve existing Markdown and newline style")
	}
	for _, folder := range []string{"../outside", "Resources/anything", "Projects/../../outside"} {
		if err := adder.AddWorkbenchTask(root, folder, "bad", "todo", "", "2026-09-08"); err == nil {
			t.Errorf("invalid project folder %q was accepted", folder)
		}
	}
	if err := adder.AddWorkbenchTask(root, "", "bad\n- [x] injected", "todo", "", "2026-09-08"); err == nil {
		t.Fatal("new task title must be one line")
	}
}

func TestWorkbenchLegacyToggleKeepsCompletionDatesConsistent(t *testing.T) {
	root := t.TempDir()
	workbenchWrite(t, root, "Daily/2020-01-01.md", "- [ ] carryover\n```md\n- [ ] example\n```\n")
	service := NewTodoService()
	if err := service.ToggleTodo(root, "Daily/2020-01-01.md", 0); err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format("2006-01-02")
	task := workbenchSnapshot(t, service, root, today).Tasks[0]
	if task.CompletedAt != today {
		t.Fatalf("the legacy entry point must stamp the actual completion day: %#v", task)
	}
	if err := service.ToggleTodo(root, "Daily/2020-01-01.md", 2); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(workbenchRead(t, root, "Daily/2020-01-01.md"), "[x] example") {
		t.Fatal("legacy toggle must honor the same Markdown visibility rules")
	}
}

func TestWorkbenchAddTaskDoesNotWriteIntoAnUnclosedExample(t *testing.T) {
	root := t.TempDir()
	source := "# Tasks\n```md\nexample that is still being edited\n"
	workbenchWrite(t, root, "Projects/通用事务/Tasks.md", source)
	err := NewTodoService().AddWorkbenchTask(root, "", "Real task", "todo", "", "2026-09-08")
	if err == nil || workbenchRead(t, root, "Projects/通用事务/Tasks.md") != source {
		t.Fatalf("an invisible task must not be silently written into a code sample: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "Projects", "通用事务", "project.md")); !os.IsNotExist(err) {
		t.Fatalf("an invalid task must not partially create project metadata: %v", err)
	}
}

func TestWorkbenchAddTaskInitializesExplicitGeneralProject(t *testing.T) {
	for _, folder := range []string{"", "Projects/通用事务", "Projects\\通用事务"} {
		t.Run(folder, func(t *testing.T) {
			root := t.TempDir()
			if err := NewTodoService().AddWorkbenchTask(root, folder, "处理报销", "todo", "", "2026-09-08"); err != nil {
				t.Fatal(err)
			}
			snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
			if len(snapshot.Projects) != 1 || snapshot.Projects[0].Folder != "Projects/通用事务" || snapshot.Projects[0].Status != "进行中" || len(snapshot.Tasks) != 1 || snapshot.Tasks[0].FilePath != "Projects/通用事务/Tasks.md" {
				t.Fatalf("empty or explicit general selection must create a discoverable project and task: %#v", snapshot)
			}
		})
	}
}

func TestWorkbenchAddTaskPreservesExistingGeneralProjectMetadata(t *testing.T) {
	for _, metadata := range []string{"", "\ufeff---\r\ntitle: 自定义杂务\r\nstatus: paused\r\ncustom: keep\r\n---\r\n手写说明  "} {
		t.Run(metadata, func(t *testing.T) {
			root := t.TempDir()
			workbenchWrite(t, root, "Projects/通用事务/project.md", metadata)
			if err := NewTodoService().AddWorkbenchTask(root, "Projects/通用事务", "一般事项", "todo", "", "2026-09-08"); err != nil {
				t.Fatal(err)
			}
			if got := workbenchRead(t, root, "Projects/通用事务/project.md"); got != metadata {
				t.Fatalf("an existing project.md must be preserved verbatim, including an empty file: %q", got)
			}
		})
	}
}

func TestWorkbenchAddTaskPreflightsGeneralProjectMetadata(t *testing.T) {
	root := t.TempDir()
	source := "# Existing tasks\r\n- [ ] Keep me\r\n"
	workbenchWrite(t, root, "Projects/通用事务/Tasks.md", source)
	if err := os.Mkdir(filepath.Join(root, "Projects", "通用事务", "project.md"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := NewTodoService().AddWorkbenchTask(root, "Projects/通用事务", "cannot save", "todo", "", "2026-09-08"); err == nil {
		t.Fatal("invalid project metadata must reject the whole change")
	}
	if got := workbenchRead(t, root, "Projects/通用事务/Tasks.md"); got != source {
		t.Fatalf("metadata preparation failure must leave tasks unchanged: %q", got)
	}
}

func TestWorkbenchTaskProgressEndsWithLatestEntry(t *testing.T) {
	root := t.TempDir()
	workbenchWrite(t, root, "Tasks.md", "- [ ] Work\n")
	service := NewTodoService()
	for _, note := range []string{"Started", "Finished"} {
		if err := service.UpdateWorkbenchTask(root, "Tasks.md", 0, "- [ ] Work", "progress", note, "2026-09-08"); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
	progress := snapshot.Tasks[0].Progress
	if len(progress) != 2 || progress[0].Note != "Started" || progress[1].Note != "Finished" || snapshot.Progress[0].Note != "Finished" {
		t.Fatalf("task history is chronological and the global timeline starts with the latest: task=%#v global=%#v", progress, snapshot.Progress)
	}
	if err := service.AddWorkbenchTask(root, "", "临时任务", "Extra", "", "2026-09-08"); err != nil {
		t.Fatalf("adding an English Extra task should use the canonical extra type: %v", err)
	}
}

func TestWorkbenchAddTaskRejectsMissingProject(t *testing.T) {
	root := t.TempDir()
	err := NewTodoService().AddWorkbenchTask(root, "Projects/Deleted", "stale selection", "US", "", "2026-09-08")
	if err == nil {
		t.Fatal("a stale selection must not recreate a missing project")
	}
	if _, statErr := os.Stat(filepath.Join(root, "Projects", "Deleted")); !os.IsNotExist(statErr) {
		t.Fatalf("the missing project directory must remain missing: %v", statErr)
	}
}

func TestWorkbenchDailyReportRejectsStaleDraft(t *testing.T) {
	reports, ok := any(NewTodoService()).(interface {
		SaveDailyReport(string, string, string, string) (string, error)
	})
	if !ok {
		t.Fatal("saving a report must accept the original content for conflict detection")
	}
	root := t.TempDir()
	relative := "Daily/Reports/2026-09-08-日报.md"
	workbenchWrite(t, root, relative, "Edited in another window\r\n")
	if _, err := reports.SaveDailyReport(root, "2026-09-08", "Stale modal draft", "Original draft"); err == nil {
		t.Fatal("a stale report save must fail visibly")
	}
	if got := workbenchRead(t, root, relative); got != "Edited in another window\r\n" {
		t.Fatalf("stale save overwrote the external edit: %q", got)
	}
	if saved, err := reports.SaveDailyReport(root, "2026-09-08", "Merged draft", "Edited in another window\r\n"); err != nil || saved != relative {
		t.Fatalf("saving against the current content should succeed: %q, %v", saved, err)
	}
	if got := workbenchRead(t, root, relative); got != "Merged draft" {
		t.Fatalf("latest report content: %q", got)
	}
}

func TestTodoService_SetProjectMilestoneDoneTogglesFrontmatterLine(t *testing.T) {
	service := NewTodoService()
	mutator, ok := any(service).(interface {
		SetProjectMilestoneDone(string, string, string, bool) error
	})
	if !ok {
		t.Fatal("TodoService must expose milestone toggle")
	}
	root := t.TempDir()
	// 引号包裹 + 带日期的里程碑行（与 AI 转型 project.md 同构），正文含同名标题不误伤
	doc := "---\nname: AI 转型\nmilestones:\n  - \"[ ] 第 4 周 demo #due/2026-12-20\"\n  - \"[x] 环境搭建 #due/2026-11-20\"\n---\n# AI 转型\n\n## 第 4 周 demo\n\n正文同名小节。\n"
	if err := os.MkdirAll(filepath.Join(root, "Projects", "转型"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Projects", "转型", "project.md"), []byte(doc), 0644); err != nil {
		t.Fatal(err)
	}

	// 标记完成：只动 frontmatter 里对应行，正文不动
	if err := mutator.SetProjectMilestoneDone(root, "Projects/转型", "第 4 周 demo", true); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "Projects", "转型", "project.md"))
	text := string(data)
	if !strings.Contains(text, `- "[x] 第 4 周 demo #due/2026-12-20"`) {
		t.Fatalf("frontmatter milestone should be checked: %q", text)
	}
	if !strings.Contains(text, "## 第 4 周 demo") {
		t.Fatal("body heading must be untouched")
	}

	// 重复标记 → 明确报错
	if err := mutator.SetProjectMilestoneDone(root, "Projects/转型", "第 4 周 demo", true); err == nil {
		t.Fatal("re-checking an already-done milestone must fail")
	}
	// 取消完成
	if err := mutator.SetProjectMilestoneDone(root, "Projects/转型", "第 4 周 demo", false); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(root, "Projects", "转型", "project.md"))
	if !strings.Contains(string(data), `- "[ ] 第 4 周 demo #due/2026-12-20"`) {
		t.Fatalf("un-check should restore pending marker: %s", data)
	}
	// 名称不存在 → 报错
	if err := mutator.SetProjectMilestoneDone(root, "Projects/转型", "不存在的里程碑", true); err == nil {
		t.Fatal("unknown milestone name must fail")
	}
	// 目录穿越拒绝
	if err := mutator.SetProjectMilestoneDone(root, "../escape", "x", true); err == nil {
		t.Fatal("path traversal must be rejected")
	}
}

// TestWorkbenchStructuredItemsParse 需求/缺陷行内模型（2026-11）：
// US 缩进 checkbox → 验收标准子项（不再平铺混入统计）；DTS 缩进字段行 →
// 复现/影响；#p1/#sev2 紧凑标记；[[双链]] → 关联需求；普通任务的缩进
// checkbox 保持原有平铺行为（向后兼容）。
func TestWorkbenchStructuredItemsParse(t *testing.T) {
	root := t.TempDir()
	source := strings.Join([]string{
		"- [ ] [US] 登录接口 #p1 #due/2026-12-15",
		"    - [ ] 验收：账密登录成功",
		"    - [x] 验收：错误提示友好",
		"- [ ] [DTS] 弱网登录超时 #sev2 [[登录接口]]",
		"    - 复现：弱网下 30s 超时，预期 5s 重试",
		"    - 影响：核心登录流程",
		"    <!-- progress: {\"id\":\"p1\",\"taskId\":\"x\",\"filePath\":\"Projects/商城/Tasks.md\",\"taskTitle\":\"x\",\"project\":\"商城\",\"note\":\"排查中\",\"at\":\"2026-09-08T08:00:00+08:00\"} -->",
		"- [ ] 普通任务",
		"    - [ ] 缩进普通子任务",
	}, "\n")
	workbenchWrite(t, root, "Projects/商城/Tasks.md", source)
	snapshot := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08")
	tasks := snapshot.Tasks
	// 4 个平铺任务：US + DTS + 普通 + 普通任务的缩进子项；两个验收项不平铺
	if len(tasks) != 4 {
		t.Fatalf("expected 4 flat tasks (acceptance items must not flatten), got %d: %+v", len(tasks), tasks)
	}
	byType := func(typ string) *TodoItem {
		for _, task := range tasks {
			if task.Type == typ {
				return task
			}
		}
		t.Fatalf("task type %q not found: %+v", typ, tasks)
		return nil
	}
	us := byType("US")
	if us.Priority != "high" {
		t.Fatalf("#p1 must map to high priority: %q", us.Priority)
	}
	if len(us.SubItems) != 2 || us.SubItems[0].Title != "账密登录成功" || us.SubItems[0].Done || us.SubItems[0].LineIndex != 1 || !us.SubItems[1].Done {
		t.Fatalf("US acceptance items parse wrong (prefix stripped): %+v", us.SubItems)
	}
	dts := byType("DTS")
	if dts.Severity != "sev2" {
		t.Fatalf("#sev2 must map to severity: %q", dts.Severity)
	}
	if len(dts.Related) != 1 || dts.Related[0] != "登录接口" {
		t.Fatalf("wikilink must become related requirement: %+v", dts.Related)
	}
	if len(dts.Repro) != 1 || dts.Repro[0] != "弱网下 30s 超时，预期 5s 重试" || dts.Impact != "核心登录流程" {
		t.Fatalf("DTS structured fields parse wrong: repro=%+v impact=%q", dts.Repro, dts.Impact)
	}
	if len(dts.Progress) != 1 || dts.Progress[0].Note != "排查中" {
		t.Fatalf("indented progress JSON must still attach to the DTS parent: %+v", dts.Progress)
	}
	if plain := byType("todo"); len(plain.SubItems) != 0 {
		t.Fatalf("plain todo indented checkboxes must stay flat for compatibility: %+v", plain.SubItems)
	}
}

// TestWorkbenchSubItemToggleRoundTrip 子项勾选写回：按 LineIndex 切换原行
// checkbox，保留缩进与内容；重读投影一致；路径穿越拒绝。
func TestWorkbenchSubItemToggleRoundTrip(t *testing.T) {
	root := t.TempDir()
	workbenchWrite(t, root, "Projects/商城/Tasks.md", "- [ ] [US] 登录接口\n    - [ ] 验收：账密登录成功\n    - [ ] 验收：错误提示\n")
	service := NewTodoService()
	us := workbenchSnapshot(t, service, root, "2026-09-08").Tasks[0]
	sub := us.SubItems[0]
	if err := service.SetTodoSubItemDone(root, us.FilePath, sub.LineIndex, true); err != nil {
		t.Fatal(err)
	}
	rebuilt := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08").Tasks[0]
	if !rebuilt.SubItems[0].Done || rebuilt.SubItems[1].Done {
		t.Fatalf("toggle must flip only the targeted sub item: %+v", rebuilt.SubItems)
	}
	content := workbenchRead(t, root, "Projects/商城/Tasks.md")
	if !strings.Contains(content, "    - [x] 验收：账密登录成功") || strings.Count(content, "[x]") != 1 {
		t.Fatalf("write-back must preserve indentation and touch one checkbox: %q", content)
	}
	if err := service.SetTodoSubItemDone(root, us.FilePath, sub.LineIndex, true); err == nil {
		t.Fatal("re-toggling to the same state must fail loudly")
	}
	if err := service.SetTodoSubItemDone(root, "../evil.md", 1, true); err == nil {
		t.Fatal("path traversal must be rejected")
	}
}

// TestWorkbenchEpicSprintAndSkeleton Epic 小节挂靠、#sprint 迭代标记、
// 新建任务的结构化骨架（US 验收 / DTS 复现影响）。
func TestWorkbenchEpicSprintAndSkeleton(t *testing.T) {
	root := t.TempDir()
	source := strings.Join([]string{
		"# 任务清单",
		"",
		"### Epic：登录体系",
		"",
		"- [ ] [US] 登录接口 #p1 #sprint/S1",
		"- [ ] [DTS] 弱网超时 #sev2 [[登录接口]]",
		"## 轨一",
		"- [ ] [US] 无主任务",
	}, "\n")
	workbenchWrite(t, root, "Projects/商城/Tasks.md", source)
	tasks := workbenchSnapshot(t, NewTodoService(), root, "2026-09-08").Tasks
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d: %+v", len(tasks), tasks)
	}
	if tasks[0].Epic != "登录体系" || tasks[1].Epic != "登录体系" || tasks[2].Epic != "" {
		t.Fatalf("epic membership wrong: %+v", []string{tasks[0].Epic, tasks[1].Epic, tasks[2].Epic})
	}
	if tasks[0].Sprint != "S1" {
		t.Fatalf("#sprint/S1 must project to sprint: %q", tasks[0].Sprint)
	}

	service := NewTodoService()
	if err := service.AddWorkbenchTask(root, "Projects/商城", "头像上传", "US", "2026-09-20", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	if err := service.AddWorkbenchTask(root, "Projects/商城", "上传超时", "DTS", "", "2026-09-08"); err != nil {
		t.Fatal(err)
	}
	content := workbenchRead(t, root, "Projects/商城/Tasks.md")
	if !strings.Contains(content, "- [ ] [US] 头像上传 #date/2026-09-08 #due/2026-09-20\n    - [ ] 验收：") {
		t.Fatalf("US skeleton missing: %q", content)
	}
	if !strings.Contains(content, "- [ ] [DTS] 上传超时 #date/2026-09-08\n    - 复现：\n    - 影响：") {
		t.Fatalf("DTS skeleton missing: %q", content)
	}
}
