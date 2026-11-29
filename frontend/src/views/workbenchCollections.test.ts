// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { reactive, defineComponent, h, onUnmounted } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { i18n } from '@/i18n'
import type { Component } from 'vue'
import type {
  InterviewCard,
  WorkbenchBook,
  WorkbenchDocument,
  WorkbenchProject,
  WorkbenchTask,
} from '@/api/workbench'
import { useWorkspaceStore } from '@/stores/workspace'
import ProjectsView from './ProjectsView.vue'
import LearningView from './LearningView.vue'
import KnowledgeVaultView from './KnowledgeVaultView.vue'
import GlobalNavigation from '@/components/layout/GlobalNavigation.vue'
import { useNavigationStore } from '@/stores/navigation'
import { useRouter } from 'vue-router'

const harness = vi.hoisted(() => ({ state: {} as Record<string, unknown>, copilot: vi.fn() }))
vi.mock('@/stores/workbench', () => ({ useWorkbenchStore: () => harness.state }))
vi.mock('@/composables/useCopilotRequest', () => ({ requestCopilot: harness.copilot }))

const document = (path: string, title: string): WorkbenchDocument => ({
  path,
  title,
  modifiedAt: '2026-09-08T10:00:00+08:00',
})
function task(id: string, project: string, values: Partial<WorkbenchTask> = {}): WorkbenchTask {
  return {
    id,
    filePath: `Projects/${project}/Tasks.md`,
    fileName: 'Tasks.md',
    lineIndex: 0,
    sourceLine: `- [ ] [US] ${id}`,
    title: id,
    content: id,
    type: 'US',
    project,
    projectPath: `Projects/${project}/project.md`,
    completed: false,
    priority: '',
    due: '2026-09-08',
    date: '',
    completedAt: '',
    status: '',
    blocker: '',
    progress: [],
    ...values,
  }
}
function project(name: string, status: string, taskIds: string[]): WorkbenchProject {
  return {
    name,
    path: `Projects/${name}/project.md`,
    folder: `Projects/${name}`,
    status,
    nextStep: '完成接口联调',
    techStack: ['Go', 'Redis'],
    taskIds,
    notes: [],
    milestones: [],
    modifiedAt: '2026-09-08T09:20:00+08:00',
  }
}
function book(name: string, projects: string[]): WorkbenchBook {
  return {
    name,
    path: `Learning/${name}/book.md`,
    folder: `Learning/${name}`,
    status: '在学',
    progress: 40,
    projects,
    chapters: [document(`Learning/${name}/01-并发.md`, '01 并发模型')],
    noteCount: 1,
    reviewCount: 1,
  }
}
function card(id: string, weak: boolean, values: Partial<InterviewCard> = {}): InterviewCard {
  return {
    id,
    filePath: 'Learning/面试宝典/Go.md',
    lineIndex: 1,
    comment: '<!-- srs: {} -->',
    question: id,
    answer: '通过 context 管理生命周期',
    level: '不会',
    interval: 1,
    due: '2026-09-08',
    reps: 2,
    failures: weak ? 2 : 1,
    lastReviewed: '',
    weak,
    source: '',
    ...values,
  }
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  localStorage.clear()
  harness.copilot.mockReset()
  const tasks = [
    task('US 登录接口', '商城'),
    task('DTS 消费权限', '物流', {
      type: 'DTS',
      due: '2026-09-07',
      status: 'blocked',
      blocker: '缺少 MQ 联调权限',
    }),
    task('额外 文档补齐', '商城', { type: '额外', due: '2026-09-20' }),
  ]
  harness.state = reactive({
    today: '2026-09-08',
    tasks,
    projects: [
      project('商城', '进行中', [tasks[0]!.id, tasks[2]!.id]),
      project('物流', '暂停', [tasks[1]!.id]),
    ],
    books: [book('Go', ['商城']), book('Java', ['物流'])],
    cards: [card('Goroutine 泄漏', true), card('Channel 缓冲', false)],
    documents: [
      document('Projects/商城/架构总结.md', '商城服务架构'),
      document('Projects/商城/联调笔记.md', '接口联调笔记'),
      document('Resources/缓存设计.md', '缓存设计指南'),
      document('Inbox/新想法.md', '新想法'),
      document('Daily/2026-09-08.md', '今日日记'),
    ],
    progress: [],
    radar: {
      path: 'Learning/技术雷达.md',
      content:
        '## 评估中\n- Bun：等待生态验证\n## 尝试中\n- Temporal：验证补偿流程\n## 采用推荐\n- Go：部署成本低\n## 放弃废弃\n- 旧 ORM：维护成本高',
    },
    todayTasks: [tasks[0]],
    blockers: [tasks[1]],
    reviewQueue: [card('Goroutine 泄漏', true)],
    reviewedToday: 0,
    reviewTarget: 5,
    loading: false,
    error: '',
    busy: false,
    refresh: vi.fn(),
    toggleTask: vi.fn(),
    recordProgress: vi.fn(),
    setBlocker: vi.fn(),
    reviewCard: vi.fn(),
    addTask: vi.fn(),
  })
})

async function renderView(component: Component, path: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/projects', component: ProjectsView },
      { path: '/learning', component: LearningView },
      { path: '/vault', component: KnowledgeVaultView },
      ...[
        '/',
        '/editor',
        '/insights',
        '/discover',
        '/library',
        '/archive',
        '/review',
        '/import',
        '/plugins',
        '/canvas',
        '/trash',
        '/settings',
      ].map((route) => ({ path: route, component: { template: '<div />' } })),
    ],
  })
  const workspace = useWorkspaceStore()
  workspace.setCurrentWorkspace({
    id: 'collections',
    name: '研发笔记',
    path: '/workspace',
    createdAt: '',
    lastOpenedAt: '',
  })
  await router.push(path)
  await router.isReady()
  const wrapper = mount(component, { global: { plugins: [pinia, router, i18n] } })
  await flushPromises()
  return { wrapper, router, workspace }
}

describe('ProjectsView', () => {
  it('keeps global blockers visible when status, type and time filters hide that project', async () => {
    const { wrapper } = await renderView(ProjectsView, '/projects')
    expect(wrapper.find('[data-testid="project-status-filter"]').exists()).toBe(true)
    await wrapper.get('[data-testid="project-status-filter"]').setValue('进行中')
    await wrapper.get('[data-testid="project-type-filter"]').setValue('US')
    await wrapper.get('[data-testid="project-period-filter"]').setValue('today')
    expect(wrapper.get('[data-testid="global-blockers"]').text()).toContain('缺少 MQ 联调权限')
    const cards = wrapper.findAll('[data-testid="project-card"]')
    expect(cards).toHaveLength(1)
    expect(cards[0]!.text()).toContain('商城')
    expect(cards[0]!.text()).not.toContain('额外 文档补齐')
  })

  it('groups tasks under epic headings in list view and splits columns in board view', async () => {
    const { wrapper } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    // 夹具：AI 转型项目下两个任务挂 Epic；带进展的任务进「进行中」列
    harness.state.tasks = [
      { ...task('US 登录接口', '商城'), epic: '登录体系', sprint: 'S1' },
      { ...task('DTS 弱网超时', '商城', { type: 'DTS', status: 'blocked', blocker: '缺环境' }), epic: '登录体系' },
      { ...task('US 联调完成', '商城'), progress: [{ id: 'p', taskId: 'US 联调完成', filePath: 'Tasks.md', taskTitle: 'US 联调完成', project: '商城', note: '已联调', at: '2026-09-08T10:00:00+08:00' }] },
    ]
    await flushPromises()
    // 列表视图：Epic 分组小标题 + 分组成员
    const headings = wrapper.findAll('.epic-group-heading').map(h => h.text())
    expect(headings).toEqual(['登录体系'])
    await wrapper.get('[data-testid="task-view-board"]').trigger('click')
    // 看板四列：待办 1（无进展）/ 进行中 1（有进展）/ 阻塞 1 / 已完成 0
    const columnOf = (id: string) => wrapper.get(`[data-testid="kanban-column-${id}"]`)
    expect(columnOf('doing').findAll('.kanban-card')).toHaveLength(1)
    expect(columnOf('blocked').findAll('.kanban-card')).toHaveLength(1)
    expect(columnOf('todo').findAll('.kanban-card')).toHaveLength(1)
    expect(columnOf('done').findAll('.kanban-card')).toHaveLength(0)
    expect(columnOf('todo').text()).toContain('US 登录接口')
    expect(columnOf('blocked').text()).toContain('DTS 弱网超时')
  })

  it('groups requirement and design documents by frontmatter type on the materials tab', async () => {
    const { wrapper } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    // 夹具：带 frontmatter type 约定的需求/设计文档（与交付物类型同源）
    const documents = harness.state.documents as Array<Record<string, unknown>>
    documents.push(
      { ...document('Projects/商城/订单需求说明书.md', '订单需求说明书'), type: 'ba-requirement' },
      { ...document('Projects/商城/登录服务设计.md', '登录服务设计'), type: 'design-doc' },
    )
    await flushPromises()
    // 筛选 chips 只在资料页签渲染
    await wrapper.get('[data-testid="project-tab-notes"]').trigger('click')
    const chips = wrapper.findAll('[data-testid^="project-doc-filter-"]').map(chip => chip.text())
    expect(chips.some(text => text.includes('需求'))).toBe(true)
    expect(chips.some(text => text.includes('设计'))).toBe(true)
    // 点「需求」→ 只剩需求文档；点「设计」→ 只剩设计文档
    await wrapper.get('[data-testid="project-doc-filter-requirements"]').trigger('click')
    const content = wrapper.get('[data-testid="project-detail-content"]').text()
    expect(content).toContain('订单需求说明书')
    expect(content).not.toContain('接口联调笔记')
    await wrapper.get('[data-testid="project-doc-filter-design"]').trigger('click')
    expect(wrapper.get('[data-testid="project-detail-content"]').text()).toContain('登录服务设计')
    expect(wrapper.get('[data-testid="project-detail-content"]').text()).not.toContain('订单需求说明书')
  })

  it('opens project architecture from the materials tab and sends project-specific context to Copilot', async () => {
    const { wrapper, router } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    expect(wrapper.findAll('[data-testid^="project-tab-"]')).toHaveLength(3)
    await wrapper.get('[data-testid="project-tab-notes"]').trigger('click')
    await wrapper.get('[data-testid="project-doc-filter-architecture"]').trigger('click')
    expect(wrapper.get('[data-testid="project-detail-content"]').text()).toContain('商城服务架构')
    expect(wrapper.get('[data-testid="project-detail-content"]').text()).not.toContain(
      '缓存设计指南'
    )
    await wrapper.get('[data-testid="project-ai-summary"]').trigger('click')
    expect(harness.copilot).toHaveBeenCalledWith(
      expect.objectContaining({ context: expect.stringContaining('商城'), source: 'project' })
    )
    await wrapper.get('[data-testid="project-open-document"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/editor')
  })

  it('shows distilled review cards with due counts on the materials tab', async () => {
    harness.state.cards = [
      card('Goroutine 泄漏', true, { source: 'Projects/商城' }),
      card('Channel 缓冲', false, { source: 'Projects/物流' }),
    ]
    const { wrapper, router } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    await wrapper.get('[data-testid="project-tab-notes"]').trigger('click')
    const block = wrapper.get('[data-testid="project-review-cards"]')
    expect(block.text()).toContain('Goroutine 泄漏')
    expect(block.text()).not.toContain('Channel 缓冲')
    expect(block.text()).toContain('1 张卡片 · 1 张待复习')
    await wrapper.get('[data-testid="project-review-cards-go"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/learning')
    expect(router.currentRoute.value.query.tab).toBe('review')
  })

  it('shows a deliverable stage band and filters the list by stage', async () => {
    harness.state.projects = [
      {
        ...project('商城', '进行中', ['US 登录接口', '额外 文档补齐']),
        deliverables: [
          {
            path: 'Projects/商城/Deliverables/方案.md',
            title: '方案初稿',
            type: 'article',
            stage: 'draft',
            version: 'v1',
            modifiedAt: '2026-09-08T09:00:00+08:00',
          },
          {
            path: 'Projects/商城/Deliverables/方案-v2.md',
            title: '方案二稿',
            type: 'article',
            stage: 'review',
            version: 'v2',
            modifiedAt: '2026-09-08T09:30:00+08:00',
          },
        ],
      },
      project('物流', '暂停', ['DTS 消费权限']),
    ]
    const { wrapper } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    await wrapper.get('[data-testid="project-tab-deliverables"]').trigger('click')
    expect(wrapper.get('[data-testid="deliverable-stage-draft"]').text()).toContain('初稿')
    expect(wrapper.get('[data-testid="deliverable-stage-review"]').text()).toContain('1 个')
    // 没有产出的阶段不可点，避免进入空列表
    expect(wrapper.get('[data-testid="deliverable-stage-final"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="deliverable-stage-draft"]').trigger('click')
    const panel = () => wrapper.get('[data-testid="project-deliverables"]').text()
    expect(panel()).toContain('方案初稿')
    expect(panel()).not.toContain('方案二稿')

    await wrapper.get('[data-testid="deliverable-stage-reset"]').trigger('click')
    expect(panel()).toContain('方案二稿')
  })

  it('groups deliverables by type when the type view is selected', async () => {
    harness.state.projects = [
      {
        ...project('商城', '进行中', ['US 登录接口']),
        deliverables: [
          {
            path: 'Projects/商城/Deliverables/需求.md',
            title: '订单需求说明书',
            type: 'ba-requirement',
            stage: 'final',
            version: 'v1.1',
            modifiedAt: '2026-09-08T09:00:00+08:00',
          },
          {
            path: 'Projects/商城/Deliverables/设计.md',
            title: '订单服务设计文档',
            type: 'design-doc',
            stage: 'review',
            version: 'v0.9',
            modifiedAt: '2026-09-08T09:10:00+08:00',
          },
          {
            path: 'Projects/商城/Deliverables/报告.md',
            title: '上线周报',
            type: 'report',
            stage: 'final',
            version: 'v1',
            modifiedAt: '2026-09-08T09:20:00+08:00',
          },
        ],
      },
    ]
    const { wrapper } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    await wrapper.get('[data-testid="project-tab-deliverables"]').trigger('click')

    // 默认按阶段；切到按类型后出现 BA 需求/设计文档两个分组标签
    expect(wrapper.get('[data-testid="deliverable-view-stage"]').text()).toContain('按阶段')
    await wrapper.get('[data-testid="deliverable-view-type"]').trigger('click')
    const panel = wrapper.get('[data-testid="project-deliverables"]').text()
    expect(panel).toContain('BA 需求文档')
    expect(panel).toContain('开发设计文档')
    expect(panel).toContain('订单需求说明书')
    // 类型视图下阶段带隐藏，回到阶段视图恢复
    expect(wrapper.find('.project-stage-band').exists()).toBe(false)
    await wrapper.get('[data-testid="deliverable-view-stage"]').trigger('click')
    expect(wrapper.find('.project-stage-band').exists()).toBe(true)
    expect(wrapper.get('[data-testid="deliverable-stage-review"]').text()).toContain('1 个')
  })

  it('shows project milestones with done and overdue states', async () => {
    harness.state.projects = [
      {
        ...project('商城', '进行中', ['US 登录接口']),
        milestones: [
          { name: '环境搭建', date: '2020-01-01', done: true },
          { name: '需求评审通过', date: '2020-02-01', done: false },
          { name: '一期上线', date: '2099-01-01', done: false },
          { name: '无日期里程碑', date: '', done: false },
        ],
      },
    ]
    const { wrapper } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md'
    )
    const strip = wrapper.get('[data-testid="project-milestones"]')
    const items = strip.findAll('li')
    expect(items).toHaveLength(4)
    // 已完成标绿、已过期未完成标红、无日期只按顺序展示
    expect(items[0]!.classes()).toContain('done')
    expect(items[1]!.classes()).toContain('overdue')
    expect(items[2]!.classes()).not.toContain('overdue')
    expect(items[2]!.text()).toContain('2099-01-01')
    expect(items[3]!.text()).not.toContain('20')
    expect(strip.text()).toContain('一期上线')
  })

  it('anchors the ?milestone row, flashes it and consumes the query param', async () => {
    const scrolled: Element[] = []
    HTMLElement.prototype.scrollIntoView = function (this: HTMLElement) {
      scrolled.push(this)
    }
    harness.state.projects = [
      {
        ...project('商城', '进行中', ['US 登录接口']),
        milestones: [
          { name: '环境搭建', date: '2020-01-01', done: true },
          { name: '需求评审通过', date: '2020-02-01', done: false },
        ],
      },
    ]
    // shouldAdvanceTime：microtask/flushPromises 正常走，只把 2.4s 闪烁窗口快进掉
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      const { wrapper, router } = await renderView(
        ProjectsView,
        '/projects?project=Projects/商城/project.md&milestone=需求评审通过'
      )
      // 目标行滚进可视区并闪烁；未命中行不闪
      expect(scrolled).toHaveLength(1)
      const target = wrapper.get('[data-milestone="需求评审通过"]')
      expect(scrolled[0]).toBe(target.element)
      expect(target.classes()).toContain('milestone-flash')
      expect(wrapper.find('[data-milestone="环境搭建"]').classes()).not.toContain('milestone-flash')
      // 消费掉参数：地址栏不再携带 milestone；约 2.4s 后闪烁自动结束
      expect(router.currentRoute.value.query.milestone).toBeUndefined()
      await vi.advanceTimersByTimeAsync(2500)
      expect(target.classes()).not.toContain('milestone-flash')
    } finally {
      vi.useRealTimers()
    }
  })

  it('consumes an unknown ?milestone without flashing anything', async () => {
    harness.state.projects = [
      {
        ...project('商城', '进行中', ['US 登录接口']),
        milestones: [{ name: '需求评审通过', date: '2020-02-01', done: false }],
      },
    ]
    const { wrapper, router } = await renderView(
      ProjectsView,
      '/projects?project=Projects/商城/project.md&milestone=不存在的里程碑'
    )
    expect(wrapper.find('.milestone-flash').exists()).toBe(false)
    expect(router.currentRoute.value.query.milestone).toBeUndefined()
  })
})

describe('LearningView', () => {
  it('opens the learning folder when the default radar path has no document yet', async () => {
    harness.state.radar = { path: 'Learning/技术雷达.md', content: '' }
    const { wrapper, router } = await renderView(LearningView, '/learning?tab=radar')
    await wrapper.get('[data-testid="technology-radar"]').get('.collection-section-title button').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/editor')
    expect(router.currentRoute.value.query.folder).toBe('Learning')
  })

  it('opens chapters and navigates related projects from the selected book', async () => {
    const { wrapper, router } = await renderView(LearningView, '/learning?book=Learning/Go/book.md')
    expect(wrapper.find('[data-testid="book-detail"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="book-detail"]').text()).toContain('01 并发模型')
    await wrapper.get('[data-testid="book-related-project"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/projects')
    expect(router.currentRoute.value.query.project).toBe('商城')
  })

  it('shows only persistent weak cards and derives all four radar decisions from Markdown', async () => {
    const { wrapper } = await renderView(LearningView, '/learning')
    expect(wrapper.find('[data-testid="learning-tab-weak"]').exists()).toBe(true)
    await wrapper.get('[data-testid="learning-tab-weak"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="weak-card-list"]').text()).toContain('Goroutine 泄漏')
    expect(wrapper.get('[data-testid="weak-card-list"]').text()).not.toContain('Channel 缓冲')
    await wrapper.get('[data-testid="learning-tab-radar"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('[data-testid="radar-category"]')).toHaveLength(4)
    expect(wrapper.get('[data-testid="technology-radar"]').text()).toContain('验证补偿流程')
    expect(wrapper.get('[data-testid="technology-radar"]').text()).toContain('维护成本高')
  })
})

describe('KnowledgeVaultView', () => {
  it('uses the shell Back control to restore the filtered document list and Forward to reopen its file', async () => {
    const Host = defineComponent({ setup() {
      const router = useRouter()
      onUnmounted(useNavigationStore().connect(router, useWorkspaceStore()))
      return () => h('div', [h(GlobalNavigation), h(KnowledgeVaultView)])
    } })
    const { wrapper, router } = await renderView(Host, '/vault')
    await wrapper.get('[data-testid="vault-search"]').setValue('商城')
    await wrapper.get('select[aria-label="文档空间"]').setValue('Projects')
    await flushPromises()
    const filteredLocation = router.currentRoute.value.fullPath
    await wrapper.findAll('[data-testid="vault-document"]')[0]!.get('.collection-document-open').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/editor')
    const openedFile = router.currentRoute.value.query.file
    expect(openedFile).toContain('Projects/商城/')
    await wrapper.get('[data-testid="global-back"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe(filteredLocation)
    expect((wrapper.get('[data-testid="vault-search"]').element as HTMLInputElement).value).toBe('商城')
    expect(wrapper.findAll('[data-testid="vault-document"]')).toHaveLength(2)
    await wrapper.get('[data-testid="global-forward"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.file).toBe(openedFile)
  })

  it('searches document titles and paths and shares pin state with the workspace', async () => {
    const { wrapper, workspace } = await renderView(KnowledgeVaultView, '/vault')
    expect(wrapper.find('[data-testid="vault-search"]').exists()).toBe(true)
    await wrapper.get('[data-testid="vault-search"]').setValue('resources/缓存')
    const rows = wrapper.findAll('[data-testid="vault-document"]')
    expect(rows).toHaveLength(1)
    expect(rows[0]!.text()).toContain('缓存设计指南')
    await rows[0]!.get('[data-testid="document-pin"]').trigger('click')
    expect(workspace.isPinned('Resources/缓存设计.md')).toBe(true)
    expect(rows[0]!.get('[data-testid="document-pin"]').attributes('aria-pressed')).toBe('true')
  })

  it('filters all five spaces in the document browser and exposes existing insight tools', async () => {
    const { wrapper, router } = await renderView(KnowledgeVaultView, '/vault')
    expect(wrapper.findAll('[data-testid="vault-space"]')).toHaveLength(5)
    await wrapper.get('[data-space="Daily"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/vault')
    expect(router.currentRoute.value.query.space).toBe('Daily')
    await wrapper.get('[data-testid="vault-insight-bases"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/insights')
    expect(router.currentRoute.value.query.tab).toBe('bases')
  })
})
