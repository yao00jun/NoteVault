// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, disposePinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { i18n } from '@/i18n'
import { useWorkspaceStore } from '@/stores/workspace'
import type { WorkbenchTask } from '@/api/workbench'
const api = vi.hoisted(() => ({ update: vi.fn(), snapshot: vi.fn(), subItem: vi.fn() }))
vi.mock('@/api', () => ({ WorkbenchService: { GetWorkbench: api.snapshot, UpdateWorkbenchTask: api.update, SetTodoSubItemDone: api.subItem }, ReminderService: { GetAllReminders: vi.fn().mockResolvedValue([]) } }))
import TaskCard from './TaskCard.vue'

const task: WorkbenchTask = { id: '1', filePath: 'Projects/商城/Tasks.md', fileName: 'Tasks.md', lineIndex: 4, sourceLine: '- [ ] [DTS] 修复重试 #due/2026-09-07', content: '修复重试', title: '修复重试', type: 'DTS', project: '商城', projectPath: 'Projects/商城', completed: false, priority: 'high', due: '2026-09-07', date: '', completedAt: '', status: 'pending', blocker: '', progress: [] }
let pinia: ReturnType<typeof createPinia>
let wrapper: ReturnType<typeof mount>
beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(new Date(2026, 8, 8, 10))
  api.update.mockReset().mockResolvedValue(undefined)
  api.subItem.mockReset().mockResolvedValue(undefined)
  api.snapshot.mockResolvedValue({ date: '2026-09-08', tasks: [task], projects: [], books: [], cards: [], progress: [], documents: [], radar: { path: '', content: '' }, indexedAt: '', warnings: [] })
  pinia = createPinia()
  setActivePinia(pinia)
  useWorkspaceStore().setCurrentWorkspace({ id: 'ws', name: '工作', path: '/vault', createdAt: '', lastOpenedAt: '' })
})
afterEach(() => { wrapper?.unmount(); disposePinia(pinia); vi.useRealTimers() })
async function render(override?: WorkbenchTask) {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { template: '<div />' } }, { path: '/editor', component: { template: '<div />' } }] })
  wrapper = mount(TaskCard, { props: { task: override ?? task }, global: { plugins: [pinia, router, i18n] } })
  await flushPromises()
  return { router }
}

describe('task card Markdown actions', () => {
  it('highlights carryover and writes an inline progress note without submitting IME composition', async () => {
    await render()
    expect(wrapper.classes()).toContain('carryover')
    expect(wrapper.text()).toContain('DTS')
    await wrapper.get('[data-testid="task-progress"]').trigger('click')
    const input = wrapper.get('input[type="text"]')
    await input.setValue('已定位重试问题')
    await input.trigger('keydown', { key: 'Enter', isComposing: true })
    expect(api.update).not.toHaveBeenCalled()
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(api.update).toHaveBeenCalledWith('/vault', task.filePath, 4, task.sourceLine, 'progress', '已定位重试问题', '2026-09-08')
    expect(wrapper.find('input[type="text"]').exists()).toBe(false)
  })

  it('shows P1 badge, expands acceptance sub items and toggles one via the store', async () => {
    const us: WorkbenchTask = { ...task, id: '2', type: 'US', title: '登录接口', content: '登录接口', subItems: [{ title: '验收：账密登录成功', lineIndex: 5, done: false }, { title: '验收：错误提示友好', lineIndex: 6, done: true }] }
    await render(us)
    expect(wrapper.get('[data-testid="task-flag-p1"]').text()).toBe('P1')
    const toggleButton = wrapper.get('[data-testid="task-structured-toggle"]')
    expect(toggleButton.text()).toContain('子项 1/2')
    // 默认折叠：展开后才出现子项清单
    expect(wrapper.find('[data-testid="task-sub-items"]').exists()).toBe(false)
    await toggleButton.trigger('click')
    const items = wrapper.findAll('[data-testid="task-sub-items"] .sub-item')
    expect(items).toHaveLength(2)
    expect(items[1]!.classes()).toContain('done')
    await items[0]!.find('input[type="checkbox"]').setValue(true)
    await flushPromises()
    expect(api.subItem).toHaveBeenCalledWith('/vault', us.filePath, 5, true)
  })

  it('shows severity flag, repro/impact details and jumps to the related requirement', async () => {
    const dts: WorkbenchTask = { ...task, id: '3', title: '弱网登录超时', content: '弱网登录超时', severity: 'sev2', repro: ['弱网下 30s 超时，预期 5s 重试'], impact: '核心登录流程', related: ['登录接口'] }
    const related: WorkbenchTask = { ...task, id: '4', type: 'US', title: '登录接口', content: '登录接口', filePath: 'Projects/商城/Requirements.md', priority: 'medium' }
    api.snapshot.mockResolvedValue({ date: '2026-09-08', tasks: [dts, related], projects: [], books: [], cards: [], progress: [], documents: [], radar: { path: '', content: '' }, indexedAt: '', warnings: [] })
    const { router } = await render(dts) as unknown as { router: ReturnType<typeof createRouter> }
    expect(wrapper.get('[data-testid="task-flag-severity"]').text()).toBe('SEV2')
    await wrapper.get('[data-testid="task-structured-toggle"]').trigger('click')
    const body = wrapper.get('[data-testid="task-structured"] .structured-body')
    expect(body.text()).toContain('复现步骤')
    expect(body.text()).toContain('弱网下 30s 超时，预期 5s 重试')
    expect(body.text()).toContain('影响范围')
    expect(body.text()).toContain('核心登录流程')
    // 关联芯片点击 → 打开同名需求文档
    const chip = body.get('.related-chip')
    expect(chip.text()).toBe('登录接口')
    await chip.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/editor')
    expect(router.currentRoute.value.query.file).toBe('Projects/商城/Requirements.md')
  })

  it('retains entered text and shows a useful error when Markdown changed externally', async () => {
    api.update.mockRejectedValue(new Error('文件已变化，请刷新后重试'))
    await render()
    await wrapper.get('[data-testid="task-blocker"]').trigger('click')
    await wrapper.get('input[type="text"]').setValue('缺环境权限')
    await wrapper.get('[data-testid="task-save-entry"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('文件已变化')
    expect((wrapper.get('input[type="text"]').element as HTMLInputElement).value).toBe('缺环境权限')
  })
})
