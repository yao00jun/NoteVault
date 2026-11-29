<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { AlertTriangle, ArrowUpRight, ChevronDown, Link2, MessageSquarePlus, X, Check, Clock3 } from '@lucide/vue'
import type { WorkbenchTask, WorkbenchTaskSubItem } from '@/api/workbench'
import { useWorkbenchStore } from '@/stores/workbench'
import { useWorkspaceStore } from '@/stores/workspace'
import { isCarryoverTask } from '@/utils/workbench'
import { isImeComposing } from '@/utils/ime'

const props = defineProps<{ task: WorkbenchTask }>()
const { t } = useI18n()
const store = useWorkbenchStore()
const workspace = useWorkspaceStore()
const router = useRouter()
const mode = ref<'progress' | 'blocker' | null>(null)
const entry = ref('')
const error = ref('')
const input = ref<HTMLInputElement | null>(null)
const carryover = computed(() => isCarryoverTask(props.task, store.today))
const blocked = computed(() => !props.task.completed && !!(props.task.blocker || props.task.status === 'blocked'))
const kind = computed(() => ({ US: 'us', DTS: 'dts', 额外: 'extra', todo: 'plain' })[props.task.type])
const latest = computed(() => props.task.progress.at(-1))
// 结构化工作项（需求/缺陷模型）：US 验收标准、DTS 复现/影响/关联
const subItems = computed(() => props.task.subItems ?? [])
const relatedTasks = computed(() =>
  (props.task.related ?? []).map((title) => ({ title, target: store.tasks.find((item) => item.title === title) })),
)
const hasStructured = computed(
  () =>
    subItems.value.length > 0 ||
    (props.task.repro?.length ?? 0) > 0 ||
    !!props.task.impact ||
    relatedTasks.value.length > 0,
)
const structuredExpanded = ref(false)
const structuredSummary = computed(() => {
  const parts: string[] = []
  if (subItems.value.length) {
    const done = subItems.value.filter((item) => item.done).length
    parts.push(t('workbench.task.subItemsCount', { done, total: subItems.value.length }))
  }
  if (props.task.repro?.length) parts.push(t('workbench.task.repro'))
  if (props.task.impact) parts.push(t('workbench.task.impact'))
  return parts.join(' · ') || t('workbench.task.related')
})
async function toggleSub(event: Event, sub: WorkbenchTaskSubItem) {
  // Keep a failed disk write from leaving the native checkbox visually checked.
  ;(event.target as HTMLInputElement).checked = sub.done
  await run(() => store.toggleSubItem(props.task, sub, !sub.done))
}
function openRelated(title: string) {
  const target = store.tasks.find((item) => item.title === title)
  if (!target) return
  workspace.openFile(target.filePath)
  void router.push({ path: '/editor', query: { file: target.filePath, line: target.lineIndex + 1 } })
}

async function run(operation: () => Promise<void>): Promise<boolean> {
  error.value = ''
  try { await operation(); return true } catch (cause) {
    error.value = cause instanceof Error ? cause.message : String(cause)
    return false
  }
}
async function toggle(event: Event) {
  // Keep a failed disk write from leaving the native checkbox visually checked.
  ;(event.target as HTMLInputElement).checked = props.task.completed
  await run(() => store.toggleTask(props.task))
}
async function openEntry(value: 'progress' | 'blocker') {
  mode.value = mode.value === value ? null : value
  entry.value = value === 'blocker' ? props.task.blocker : ''
  await nextTick()
  input.value?.focus()
}
async function saveEntry() {
  if (!mode.value || !entry.value.trim() || store.busy) return
  const saved = await run(() => mode.value === 'progress' ? store.recordProgress(props.task, entry.value) : store.setBlocker(props.task, entry.value))
  if (saved) { mode.value = null; entry.value = '' }
}
function onEnter(event: KeyboardEvent) {
  if (isImeComposing(event)) return
  event.preventDefault()
  void saveEntry()
}
function openSource() {
  workspace.openFile(props.task.filePath)
  void router.push({ path: '/editor', query: { file: props.task.filePath, line: props.task.lineIndex + 1 } })
}
</script>

<template>
  <article
    class="task-card"
    :class="{ carryover, blocked, completed: task.completed }"
  >
    <div class="task-main">
      <input
        class="task-check"
        type="checkbox"
        :checked="task.completed"
        :disabled="store.busy"
        :aria-label="t('workbench.task.toggleAria', { state: task.completed ? t('workbench.task.checkUndo') : t('workbench.task.checkDone'), title: task.title })"
        @change="toggle"
      >
      <div class="task-body">
        <div class="task-meta">
          <span
            class="task-kind"
            :class="kind"
          >{{ task.type === 'todo' ? t('workbench.task.kindTodo') : task.type }}</span>
          <span
            v-if="task.priority === 'high'"
            class="task-flag"
            data-testid="task-flag-p1"
            :title="t('workbench.task.priorityTip', { level: 'P1' })"
          >P1</span>
          <span
            v-if="task.severity"
            class="task-flag"
            :class="task.severity"
            data-testid="task-flag-severity"
            :title="t('workbench.task.severityTip', { level: task.severity.toUpperCase() })"
          >{{ task.severity.toUpperCase() }}</span>
          <span
            v-if="task.epic"
            class="task-flag epic"
            :title="t('workbench.task.epicTip', { epic: task.epic })"
          >{{ task.epic }}</span>
          <span
            v-if="task.sprint"
            class="task-flag sprint"
            :title="t('workbench.task.sprintTip', { sprint: task.sprint })"
          >{{ task.sprint }}</span>
          <span
            v-if="task.project"
            class="task-project"
          >{{ task.project }}</span>
          <span
            v-if="carryover"
            class="carryover-label"
          ><Clock3 :size="11" /> {{ task.date === store.today ? t('workbench.task.overdue') : t('workbench.task.carryover') }}</span>
          <span
            v-if="task.due"
            class="task-due"
          >{{ t('workbench.task.dueOn', { date: task.due.slice(5) }) }}</span>
        </div>
        <h3 class="task-title">
          {{ task.title || task.content }}
        </h3>
        <p
          v-if="blocked"
          class="blocker-reason"
        >
          <AlertTriangle :size="13" />{{ task.blocker || t('workbench.task.noBlocker') }}
        </p>
        <p
          v-else-if="latest"
          class="latest-progress"
        >
          {{ latest.note }}
        </p>
        <div
          v-if="hasStructured"
          class="task-structured"
          data-testid="task-structured"
        >
          <button
            type="button"
            class="structured-toggle"
            data-testid="task-structured-toggle"
            @click="structuredExpanded = !structuredExpanded"
          >
            <ChevronDown
              :size="12"
              class="chev"
              :class="{ open: structuredExpanded }"
            />
            {{ structuredExpanded ? t('workbench.task.collapseStructured') : structuredSummary }}
          </button>
          <div
            v-if="structuredExpanded"
            class="structured-body"
          >
            <div
              v-if="subItems.length"
              class="sub-items"
              data-testid="task-sub-items"
            >
              <label
                v-for="sub in subItems"
                :key="sub.lineIndex"
                class="sub-item"
                :class="{ done: sub.done }"
              >
                <input
                  type="checkbox"
                  :checked="sub.done"
                  :disabled="store.busy"
                  :aria-label="t('workbench.task.subItemAria', { title: sub.title })"
                  @change="toggleSub($event, sub)"
                >
                <span>{{ sub.title }}</span>
              </label>
            </div>
            <div
              v-if="task.repro?.length"
              class="dts-fields"
            >
              <div class="dts-label">
                {{ t('workbench.task.repro') }}
              </div>
              <p
                v-for="step in task.repro"
                :key="step"
              >
                {{ step }}
              </p>
            </div>
            <div
              v-if="task.impact"
              class="dts-fields"
            >
              <div class="dts-label">
                {{ t('workbench.task.impact') }}
              </div>
              <p>{{ task.impact }}</p>
            </div>
            <div
              v-if="relatedTasks.length"
              class="related-row"
            >
              <Link2 :size="12" />
              <button
                v-for="rel in relatedTasks"
                :key="rel.title"
                type="button"
                class="related-chip"
                :disabled="!rel.target"
                :title="rel.target ? t('workbench.task.openRelated') : t('workbench.task.relatedMissing')"
                @click="openRelated(rel.title)"
              >
                {{ rel.title }}
              </button>
            </div>
          </div>
        </div>
      </div>
      <button
        type="button"
        class="source-button"
        :title="t('workbench.task.openSourceTitle')"
        :aria-label="t('workbench.task.openSourceTitle')"
        @click="openSource"
      >
        <ArrowUpRight :size="16" />
      </button>
    </div>
    <div class="task-actions">
      <button
        type="button"
        data-testid="task-progress"
        :class="{ selected: mode === 'progress' }"
        :disabled="store.busy"
        @click="openEntry('progress')"
      >
        <MessageSquarePlus :size="13" />{{ t('workbench.task.recordProgress') }}
      </button>
      <button
        v-if="!task.completed"
        type="button"
        data-testid="task-blocker"
        :class="{ danger: blocked }"
        :disabled="store.busy"
        @click="openEntry('blocker')"
      >
        <AlertTriangle :size="13" />{{ blocked ? t('workbench.task.editBlocker') : t('workbench.task.markBlocked') }}
      </button>
      <button
        v-if="blocked"
        type="button"
        class="resolve-button"
        :disabled="store.busy"
        @click="run(() => store.setBlocker(task, ''))"
      >
        <Check :size="13" />{{ t('workbench.task.unblock') }}
      </button>
    </div>
    <div
      v-if="mode"
      class="task-entry"
      :class="{ 'blocker-entry': mode === 'blocker' }"
    >
      <input
        ref="input"
        v-model="entry"
        type="text"
        :aria-label="mode === 'progress' ? t('workbench.task.progressAria') : t('workbench.task.blockerAria')"
        :placeholder="mode === 'progress' ? t('workbench.task.progressPlaceholder') : t('workbench.task.blockerPlaceholder')"
        :disabled="store.busy"
        @keydown.enter="onEnter"
        @keydown.esc="mode = null"
      >
      <button
        type="button"
        data-testid="task-save-entry"
        :disabled="store.busy || !entry.trim()"
        @click="saveEntry"
      >
        {{ store.busy ? t('workbench.task.saving') : t('workbench.task.save') }}
      </button>
      <button
        type="button"
        :aria-label="t('workbench.task.cancelEntryAria')"
        :disabled="store.busy"
        @click="mode = null"
      >
        <X :size="14" />
      </button>
    </div>
    <p
      v-if="error"
      class="task-error"
      role="alert"
    >
      {{ error }} <button
        type="button"
        @click="store.refresh()"
      >
        {{ t('workbench.task.refresh') }}
      </button>
    </p>
  </article>
</template>

<style scoped>
.task-card { border: 1px solid var(--border); border-radius: 12px; padding: 16px; background: var(--bg-card); transition: border-color .2s; }
.task-card:hover { border-color: var(--border-accent, var(--accent)); }
.task-card.carryover { border-left: 3px solid #d7aa3e; background: color-mix(in srgb, #f5c951 7%, var(--bg-card)); }
.task-card.blocked { border-color: color-mix(in srgb, #df615d 40%, var(--border)); background: color-mix(in srgb, #df615d 5%, var(--bg-card)); }
.task-main { display: flex; gap: 12px; align-items: flex-start; }
.task-check { margin-top: 5px; width: 17px; height: 17px; accent-color: var(--accent); flex-shrink: 0; cursor: pointer; }
.task-body { flex: 1; min-width: 0; }
.task-meta { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; color: var(--text-muted); font-size: 11px; }
.task-kind { border-radius: 4px; padding: 2px 6px; font-size: 10px; font-weight: 700; letter-spacing: .04em; background: var(--bg-hover); }
.task-kind.us { color: #447acb; background: color-mix(in srgb, #447acb 12%, transparent); }
.task-kind.dts { color: #ce6b42; background: color-mix(in srgb, #ce6b42 12%, transparent); }
.task-kind.extra { color: #9365c3; background: color-mix(in srgb, #9365c3 12%, transparent); }
.task-project { color: var(--text-secondary); }
.carryover-label { display: inline-flex; gap: 4px; align-items: center; color: #a57d1e; }
.task-due { margin-left: auto; }
.task-title { margin: 8px 0 0; font-size: 14px; line-height: 1.6; font-weight: 550; color: var(--text-primary); overflow-wrap: anywhere; }
.completed .task-title { text-decoration: line-through; color: var(--text-muted); }
.blocker-reason, .latest-progress { display: flex; align-items: baseline; gap: 6px; margin: 6px 0 0; font-size: 12px; line-height: 1.6; color: var(--text-muted); overflow-wrap: anywhere; }
.blocker-reason { color: #cf5a56; }
.blocker-reason svg { flex-shrink: 0; }
.source-button { color: var(--text-muted); padding: 3px; border-radius: 4px; }
.task-actions { display: flex; flex-wrap: wrap; gap: 12px; margin: 12px 0 0 29px; }
.task-actions button { display: inline-flex; align-items: center; gap: 5px; color: var(--text-muted); font-size: 11px; padding: 2px 0; }
.task-actions button:hover, .task-actions .selected { color: var(--accent); }
.task-actions .danger { color: #cf5a56; }
.task-actions .resolve-button { color: #4e9b72; }
.task-entry { display: flex; gap: 7px; align-items: center; padding-top: 12px; }
.task-entry input { flex: 1; min-width: 0; padding: 8px 10px; border: 1px solid var(--border); border-radius: 6px; background: var(--bg-content); color: var(--text-primary); font-size: 12px; }
.task-entry button { color: var(--accent); font-size: 12px; }
.blocker-entry input { border-color: color-mix(in srgb, #cf5a56 50%, var(--border)); }
.task-error { font-size: 12px; color: #cf5a56; margin: 10px 0 0; }
.task-error button { text-decoration: underline; }
button:disabled, input:disabled { opacity: .5; cursor: wait; }
button:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
/* 结构化工作项（需求/缺陷模型）：徽标 + 可展开块 */
.task-flag { padding: 1px 6px; border-radius: 999px; font-size: 10px; font-weight: 600; font-family: var(--font-mono); flex-shrink: 0; }
.task-flag.p1 { background: color-mix(in srgb, #cf5a56 22%, transparent); color: #e77c78; }
.task-flag.sev1 { background: color-mix(in srgb, #cf5a56 28%, transparent); color: #e77c78; }
.task-flag.sev2 { background: color-mix(in srgb, #d59a2a 22%, transparent); color: #dfb266; }
.task-flag.sev3 { background: color-mix(in srgb, var(--text-muted) 18%, transparent); color: var(--text-muted); }
.task-flag.epic, .task-flag.sprint { background: color-mix(in srgb, var(--accent) 14%, transparent); color: var(--accent); font-weight: 500; max-width: 160px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.task-structured { margin-top: 10px; min-width: 0; }
.structured-toggle { display: inline-flex; align-items: center; gap: 5px; padding: 0; border: 0; background: transparent; color: var(--text-muted); font-size: 11px; cursor: pointer; }
.structured-toggle:hover { color: var(--accent); }
.structured-toggle .chev { transition: transform .15s ease; }
.structured-toggle .chev.open { transform: rotate(180deg); }
.structured-body { display: grid; gap: 10px; margin-top: 8px; padding: 10px 12px; border: 1px solid var(--border); border-radius: 8px; background: color-mix(in srgb, var(--bg-content) 60%, transparent); }
.sub-items { display: grid; gap: 5px; }
.sub-item { display: flex; align-items: flex-start; gap: 7px; font-size: 12px; color: var(--text-secondary); cursor: pointer; }
.sub-item input { margin-top: 2px; }
.sub-item.done span { text-decoration: line-through; color: var(--text-muted); }
.dts-fields .dts-label { font-size: 10px; color: var(--text-muted); margin-bottom: 3px; }
.dts-fields p { margin: 0 0 3px; font-size: 12px; color: var(--text-secondary); overflow-wrap: anywhere; }
.related-row { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; color: var(--text-muted); }
.related-chip { padding: 2px 8px; border: 1px solid var(--border); border-radius: 999px; background: transparent; color: var(--accent); font-size: 11px; cursor: pointer; }
.related-chip:disabled { cursor: default; opacity: .6; }
</style>
