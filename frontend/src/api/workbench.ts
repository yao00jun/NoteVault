import { Call } from '@wailsio/runtime'

export interface DistillRequest {
  sourceFile: string
  targetMode: 'book' | 'interview'
  targetFolder: string
  targetTitle: string
  question: string
  answer: string
  summary: string
  /** Inbox 来源必填：蒸馏产物归属的项目名（后端 normalize 校验）。 */
  relatedProject?: string
}

export interface WorkbenchDocument {
  path: string
  title: string
  modifiedAt: string
  /** frontmatter type/类型 约定值（ba-requirement/design-doc/meeting...），资料页按类型分组用 */
  type?: string
}

export interface WorkbenchProgress {
  id: string
  taskId: string
  filePath: string
  taskTitle: string
  project: string
  note: string
  at: string
}

/** 任务缩进子项：US 的验收标准、DTS 的修复验证项（勾选写回原行） */
export interface WorkbenchTaskSubItem {
  title: string
  lineIndex: number
  done: boolean
}

export interface WorkbenchTask {
  id: string
  filePath: string
  fileName: string
  lineIndex: number
  sourceLine: string
  content: string
  title: string
  type: 'US' | 'DTS' | '额外' | 'todo'
  project: string
  projectPath: string
  completed: boolean
  priority: string
  due: string
  date: string
  completedAt: string
  status: string
  blocker: string
  progress: WorkbenchProgress[]
  /** 缩进 checkbox 子项（US 验收标准 / DTS 修复验证项） */
  subItems?: WorkbenchTaskSubItem[]
  /** 缺陷严重等级（#sev1|#sev2|#sev3 行内标记） */
  severity?: string
  /** 缺陷复现步骤（缩进「复现：」「步骤：」「预期：」「实际：」行） */
  repro?: string[]
  /** 缺陷影响范围（缩进「影响：」行） */
  impact?: string
  /** 关联需求标题（行内 [[双链]]） */
  related?: string[]
  /** 所属 Epic 小节名（Tasks.md 内 `### Epic：xxx` 标题之后的任务自动挂靠） */
  epic?: string
  /** 迭代标记（行内 #sprint/S1） */
  sprint?: string
}

export interface WorkbenchDeliverable {
  path: string
  title: string
  type: string
  stage: string
  version: string
  modifiedAt: string
}

/** project.md frontmatter milestones 列表项的投影（- [x] 名称 #due/日期） */
export interface WorkbenchMilestone {
  name: string
  date: string
  done: boolean
}

export interface WorkbenchProject {
  name: string
  path: string
  folder: string
  status: string
  phase?: string
  coreQuestion?: string
  background?: string
  nextStep: string
  techStack: string[]
  taskIds: string[]
  notes: WorkbenchDocument[]
  deliverables?: WorkbenchDeliverable[]
  milestones?: WorkbenchMilestone[]
  retrospective?: string
  modifiedAt: string
}

export interface WorkbenchAttachment {
  path: string
  name: string
  size: number
  notePath: string
  warning: string
}

export interface WorkbenchBook {
  name: string
  path: string
  folder: string
  status: string
  progress: number
  projects: string[]
  chapters: WorkbenchDocument[]
  noteCount: number
  reviewCount: number
  attachments?: WorkbenchAttachment[]
  studyPlanPath?: string
  sourceRecordsPath?: string
  /** 路径勾选投影（RoadmapService 只读对照，书架进度仍以 book.md 手填 progress 为准） */
  roadmapDone?: number
  roadmapTotal?: number
}

export interface InterviewCard {
  id: string
  filePath: string
  lineIndex: number
  comment: string
  question: string
  answer: string
  level: string
  interval: number
  due: string
  reps: number
  failures: number
  lastReviewed: string
  weak: boolean
  /** 蒸馏来源（如 "Projects/商城"），手写卡为空串。 */
  source: string
}

/** Agent 经 MCP append_worklog 写入的一条工作日志（Daily/Agent/<date>.md）。 */
export interface WorkbenchAgentEvent {
  time: string
  agent: string
  content: string
}

export interface WorkbenchSnapshot {
  date: string
  tasks: WorkbenchTask[]
  projects: WorkbenchProject[]
  books: WorkbenchBook[]
  cards: InterviewCard[]
  progress: WorkbenchProgress[]
  agentEvents: WorkbenchAgentEvent[]
  radar: { path: string; content: string }
  documents: WorkbenchDocument[]
  indexedAt: string
  warnings: string[]
}

const service = 'github.com/notevault/notevault/internal/service.TodoService'

/** The existing registered TodoService owns the Markdown workbench domain. */
export const WorkbenchService = {
  DistillKnowledge(workspacePath: string, request: DistillRequest): Promise<void> {
    return Call.ByName(`${service}.DistillKnowledge`, workspacePath, request)
  },
  GetWorkbench(workspacePath: string, date: string): Promise<WorkbenchSnapshot> {
    return Call.ByName(`${service}.GetWorkbench`, workspacePath, date)
  },
  UpdateWorkbenchTask(
    workspacePath: string,
    filePath: string,
    lineIndex: number,
    expectedLine: string,
    action: 'toggle' | 'progress' | 'blocker',
    value: string,
    date: string,
  ): Promise<void> {
    return Call.ByName(`${service}.UpdateWorkbenchTask`, workspacePath, filePath, lineIndex, expectedLine, action, value, date)
  },
  ReviewInterviewCard(
    workspacePath: string,
    filePath: string,
    lineIndex: number,
    expectedComment: string,
    level: '掌握' | '模糊' | '不会',
    date: string,
  ): Promise<void> {
    return Call.ByName(`${service}.ReviewInterviewCard`, workspacePath, filePath, lineIndex, expectedComment, level, date)
  },
  ReadDailyReport(workspacePath: string, date: string): Promise<string> {
    return Call.ByName(`${service}.ReadDailyReport`, workspacePath, date)
  },
  SaveDailyReport(workspacePath: string, date: string, content: string, expectedContent: string): Promise<string> {
    return Call.ByName(`${service}.SaveDailyReport`, workspacePath, date, content, expectedContent)
  },
  SetProjectMilestoneDone(workspacePath: string, folder: string, name: string, done: boolean): Promise<void> {
    return Call.ByName(`${service}.SetProjectMilestoneDone`, workspacePath, folder, name, done)
  },
  SetTodoSubItemDone(workspacePath: string, filePath: string, lineIndex: number, done: boolean): Promise<void> {
    return Call.ByName(`${service}.SetTodoSubItemDone`, workspacePath, filePath, lineIndex, done)
  },
  ReadWeeklyReport(workspacePath: string, week: string): Promise<string> {
    return Call.ByName(`${service}.ReadWeeklyReport`, workspacePath, week)
  },
  SaveWeeklyReport(workspacePath: string, week: string, content: string, expectedContent: string): Promise<string> {
    return Call.ByName(`${service}.SaveWeeklyReport`, workspacePath, week, content, expectedContent)
  },
  AddWorkbenchTask(
    workspacePath: string,
    projectFolder: string,
    title: string,
    kind: string,
    due: string,
    date: string,
  ): Promise<void> {
    return Call.ByName(`${service}.AddWorkbenchTask`, workspacePath, projectFolder, title, kind, due, date)
  },
}
