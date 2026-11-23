<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import {
  createReusableTemplate,
  useElementSize,
  useEventListener,
  useMediaQuery,
  useWindowSize,
} from '@vueuse/core'
import type { InfraEdge, InfraEdgeKind, InfraGraph, InfraNode } from '@/types'
import { INFRA_EDGE_KINDS, INFRA_NODE_KINDS } from '@/constants'

const props = defineProps<{
  graph: InfraGraph
  nodes: Record<string, InfraNode>
}>()

const NODE_H = 46
const ROW_STEP = 64
const PAD = 20
const HEAD = 30

interface PlacedNode {
  key: string
  node: InfraNode
  x: number
  y: number
  col: number
}

interface PlacedEdge {
  id: string
  edge: InfraEdge
  path: string
  xs: number[]
  ys: number[]
}

const [DefineDetails, NodeDetails] = createReusableTemplate()

// ---------- раскладка ----------

const nodeW = computed(() => props.graph.nodeWidth ?? 176)
const colStep = computed(() => nodeW.value + (props.graph.colGap ?? 96))

const placed = computed<PlacedNode[]>(() =>
  props.graph.layout
    .filter(item => props.nodes[item.node])
    .map(item => ({
      key: item.key ?? item.node,
      node: props.nodes[item.node],
      x: PAD + item.col * colStep.value,
      y: PAD + HEAD + item.row * ROW_STEP,
      col: item.col,
    })),
)

const byKey = computed(() => new Map(placed.value.map(n => [n.key, n])))

const width = computed(() => Math.max(...placed.value.map(n => n.x)) + nodeW.value + PAD)
const height = computed(() => Math.max(...placed.value.map(n => n.y)) + NODE_H + PAD)

function bezierPoint(p: number[], t: number) {
  const u = 1 - t
  return u * u * u * p[0] + 3 * u * u * t * p[1] + 3 * u * t * t * p[2] + t * t * t * p[3]
}

const allEdges = computed<PlacedEdge[]>(() =>
  props.graph.edges.flatMap((edge, i) => {
    const a = byKey.value.get(edge.from)
    const b = byKey.value.get(edge.to)
    if (!a || !b) return []

    const sy = a.y + NODE_H / 2
    const ey = b.y + NODE_H / 2
    let xs: number[]
    if (b.col > a.col) {
      const sx = a.x + nodeW.value
      const d = (b.x - sx) / 2
      xs = [sx, sx + d, b.x - d, b.x]
    } else if (b.col < a.col) {
      const ex = b.x + nodeW.value
      const d = (a.x - ex) / 2
      xs = [a.x, a.x - d, ex + d, ex]
    } else {
      // Один столбец: петля справа
      const sx = a.x + nodeW.value
      xs = [sx, sx + 70, sx + 70, sx]
    }
    const ys = [sy, sy, ey, ey]

    return [{
      id: `${edge.from}>${edge.to}#${i}`,
      edge,
      path: `M${xs[0]},${ys[0]} C${xs[1]},${ys[1]} ${xs[2]},${ys[2]} ${xs[3]},${ys[3]}`,
      xs,
      ys,
    }]
  }),
)

// ---------- фильтры ----------

const hiddenKinds = ref<InfraEdgeKind[]>([])
const edges = computed(() => allEdges.value.filter(e => !hiddenKinds.value.includes(e.edge.kind)))

function toggleKind(kind: InfraEdgeKind) {
  hiddenKinds.value = hiddenKinds.value.includes(kind)
    ? hiddenKinds.value.filter(k => k !== kind)
    : [...hiddenKinds.value, kind]
}

const usedEdgeKinds = computed(() => {
  const kinds = new Set(props.graph.edges.map(e => e.kind))
  return (Object.keys(INFRA_EDGE_KINDS) as InfraEdgeKind[]).filter(k => kinds.has(k))
})

const usedNodeKinds = computed(() => {
  const seen = new Map<string, { label: string; color: string }>()
  for (const n of placed.value) {
    const kind = INFRA_NODE_KINDS[n.node.kind]
    seen.set(kind.label, kind)
  }
  return [...seen.values()]
})

const query = ref('')
const matches = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return null
  return new Set(
    placed.value
      .filter(n => `${n.node.label} ${n.node.sub ?? ''}`.toLowerCase().includes(q))
      .map(n => n.key),
  )
})

function selectFirstMatch() {
  const first = placed.value.find(n => matches.value?.has(n.key))
  if (first) selected.value = first.key
}

// ---------- выбор ----------

const selected = ref<string | null>(null)
const hovered = ref<string | null>(null)
const active = computed(() => hovered.value ?? selected.value)

const related = computed(() => {
  const set = new Set<string>()
  if (!active.value) return set
  set.add(active.value)
  for (const { edge } of edges.value) {
    if (edge.from === active.value) set.add(edge.to)
    if (edge.to === active.value) set.add(edge.from)
  }
  return set
})

function isEdgeActive(edge: InfraEdge) {
  return edge.from === active.value || edge.to === active.value
}

function isNodeDim(key: string) {
  if (active.value) return !related.value.has(key)
  return matches.value ? !matches.value.has(key) : false
}

// Подпись ставится ближе к дальнему концу связи: у веера из одного узла
// подписи расходятся по строкам, а не слипаются у общего начала
function labelStyle(e: PlacedEdge) {
  const t = e.edge.from === active.value ? 0.74 : 0.26
  return { left: bezierPoint(e.xs, t) + 'px', top: bezierPoint(e.ys, t) + 'px' }
}

function toggle(key: string) {
  selected.value = selected.value === key ? null : key
}

// На тач-экранах hover залипает после тапа, поэтому только мышь
function onHover(e: PointerEvent, key: string | null) {
  if (e.pointerType === 'mouse') hovered.value = key
}

const selectedNode = computed(() => (selected.value ? byKey.value.get(selected.value) ?? null : null))
const outgoing = computed(() => allEdges.value.filter(e => e.edge.from === selected.value))
const incoming = computed(() => allEdges.value.filter(e => e.edge.to === selected.value))

function labelOf(key: string) {
  return byKey.value.get(key)?.node.label ?? key
}

useEventListener(window, 'keydown', (e: KeyboardEvent) => {
  if (e.key === 'Escape') selected.value = null
})

// ---------- вид: схема или список ----------

const isWide = useMediaQuery('(min-width: 1100px)')
const isPhone = useMediaQuery('(max-width: 640px)')
// На телефоне граф целиком не помещается, список читать удобнее
const mode = ref<'graph' | 'list'>(isPhone.value ? 'list' : 'graph')

const listGroups = computed(() =>
  props.graph.columns
    .map((title, col) => ({
      title,
      nodes: placed.value
        .filter(n => n.col === col && (!matches.value || matches.value.has(n.key)))
        .map(n => ({
          ...n,
          out: allEdges.value.filter(e => e.edge.from === n.key).map(e => labelOf(e.edge.to)),
          in: allEdges.value.filter(e => e.edge.to === n.key).map(e => labelOf(e.edge.from)),
        })),
    }))
    .filter(g => g.nodes.length),
)

// ---------- масштаб ----------

const viewportEl = ref<HTMLElement | null>(null)
const { width: vpW } = useElementSize(viewportEl)
const { height: winH } = useWindowSize()
const vpTop = ref(0)

function measure() {
  if (viewportEl.value) vpTop.value = viewportEl.value.getBoundingClientRect().top + window.scrollY
}

// Место под схему до низа окна: под ней ещё легенда
const availH = computed(() => Math.max(360, winH.value - vpTop.value - 72))

function clamp(v: number, min: number, max: number) {
  return Math.min(max, Math.max(min, v))
}

const fitScale = computed(() => {
  if (!vpW.value) return 1
  const byWidth = vpW.value / width.value
  // Узкий экран: не мельче читаемого, лишнее уходит в горизонтальную прокрутку
  if (!isWide.value) return clamp(byWidth, 0.8, 1)
  // Широкий: схема целиком в окне и растёт вместе с ним
  return clamp(Math.min(byWidth, availH.value / height.value), 0.6, 1.6)
})

const zoom = ref<number | null>(null)
const scale = computed(() => zoom.value ?? fitScale.value)

function zoomBy(factor: number) {
  zoom.value = clamp(Math.round(scale.value * factor * 100) / 100, 0.4, 2.5)
}

useEventListener(viewportEl, 'wheel', (e: WheelEvent) => {
  if (!e.ctrlKey && !e.metaKey) return
  e.preventDefault()
  zoomBy(e.deltaY < 0 ? 1.1 : 1 / 1.1)
}, { passive: false })

// Перетаскивание мышью двигает схему, когда она больше окна
let drag: { x: number; y: number; left: number; top: number; moved: boolean } | null = null
const dragging = ref(false)

function onPointerDown(e: PointerEvent) {
  if (e.pointerType !== 'mouse' || e.button !== 0 || !viewportEl.value) return
  if ((e.target as HTMLElement).closest('.node')) return
  drag = {
    x: e.clientX,
    y: e.clientY,
    left: viewportEl.value.scrollLeft,
    top: viewportEl.value.scrollTop,
    moved: false,
  }
}

function onPointerMove(e: PointerEvent) {
  if (!drag || !viewportEl.value) return
  const dx = e.clientX - drag.x
  const dy = e.clientY - drag.y
  if (!drag.moved && Math.abs(dx) + Math.abs(dy) < 4) return
  drag.moved = true
  dragging.value = true
  viewportEl.value.scrollLeft = drag.left - dx
  viewportEl.value.scrollTop = drag.top - dy
}

useEventListener(window, 'pointerup', () => {
  // dragging гасится после click, чтобы перетаскивание не сбрасывало выбор
  setTimeout(() => (dragging.value = false))
  drag = null
})

function onCanvasClick() {
  if (!dragging.value) selected.value = null
}

watch(selected, async key => {
  if (!key || mode.value !== 'graph') return
  await nextTick()
  viewportEl.value
    ?.querySelector(`[data-key="${CSS.escape(key)}"]`)
    ?.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'smooth' })
})

watch(() => props.graph.id, async () => {
  selected.value = null
  hovered.value = null
  hiddenKinds.value = []
  query.value = ''
  zoom.value = null
  await nextTick()
  measure()
})

watch(mode, () => nextTick(measure))
onMounted(measure)
useEventListener(window, 'resize', measure)
</script>

<template>
  <DefineDetails>
    <template v-if="selectedNode">
      <div class="details-head">
        <span class="kind-badge" :style="{ '--kind': INFRA_NODE_KINDS[selectedNode.node.kind].color }">
          {{ INFRA_NODE_KINDS[selectedNode.node.kind].label }}
        </span>
        <button class="icon-btn" title="Закрыть (Esc)" aria-label="Закрыть" @click="selected = null">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6 6 18M6 6l12 12" /></svg>
        </button>
      </div>
      <h2 class="panel-title">{{ selectedNode.node.label }}</h2>
      <p class="panel-text">{{ selectedNode.node.description }}</p>

      <dl v-if="selectedNode.node.facts?.length" class="facts">
        <template v-for="fact in selectedNode.node.facts" :key="fact.label">
          <dt>{{ fact.label }}</dt>
          <dd>{{ fact.value }}</dd>
        </template>
      </dl>

      <template v-for="group in [
        { title: 'Обращается к', items: outgoing, side: 'to' as const },
        { title: 'К нему обращаются', items: incoming, side: 'from' as const },
      ]" :key="group.title">
        <template v-if="group.items.length">
          <h3 class="panel-subtitle">{{ group.title }} <span class="count">{{ group.items.length }}</span></h3>
          <ul class="links">
            <li v-for="e in group.items" :key="e.id">
              <button class="link-btn" @click="selected = e.edge[group.side]">
                <span class="link-dot" :style="{ background: INFRA_EDGE_KINDS[e.edge.kind].color }" />
                <span class="link-name">{{ labelOf(e.edge[group.side]) }}</span>
                <span class="link-kind">{{ INFRA_EDGE_KINDS[e.edge.kind].label }}</span>
              </button>
              <p v-if="e.edge.label" class="link-label">{{ e.edge.label }}</p>
              <p v-if="e.edge.detail" class="link-detail">{{ e.edge.detail }}</p>
            </li>
          </ul>
        </template>
      </template>
    </template>
  </DefineDetails>

  <div class="infra" :class="{ 'sheet-open': !isWide && selectedNode }">
    <div class="canvas-wrap">
      <div class="toolbar">
        <div class="search">
          <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="7" />
            <path d="m21 21-4.3-4.3" />
          </svg>
          <input
            v-model="query"
            type="search"
            class="search-input"
            placeholder="Найти узел…"
            aria-label="Найти узел на схеме"
            @keydown.enter="selectFirstMatch"
          />
        </div>

        <div class="segmented" role="group" aria-label="Вид">
          <button :class="{ on: mode === 'graph' }" :aria-pressed="mode === 'graph'" @click="mode = 'graph'">Схема</button>
          <button :class="{ on: mode === 'list' }" :aria-pressed="mode === 'list'" @click="mode = 'list'">Список</button>
        </div>

        <div v-if="mode === 'graph'" class="zoom" role="group" aria-label="Масштаб">
          <button class="icon-btn" title="Уменьшить" aria-label="Уменьшить" @click="zoomBy(1 / 1.2)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14" /></svg>
          </button>
          <button
            class="zoom-value"
            :title="zoom === null ? 'Схема вписана в окно' : 'Вписать в окно'"
            @click="zoom = null"
          >{{ Math.round(scale * 100) }}%</button>
          <button class="icon-btn" title="Увеличить" aria-label="Увеличить" @click="zoomBy(1.2)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14" /></svg>
          </button>
        </div>
      </div>

      <div
        v-if="mode === 'graph'"
        ref="viewportEl"
        class="viewport"
        :class="{ dragging }"
        :style="isWide ? { maxHeight: availH + 16 + 'px' } : undefined"
        @click="onCanvasClick"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
      >
        <div class="stage-box" :style="{ width: width * scale + 'px', height: height * scale + 'px' }">
          <div
            class="stage"
            :style="{ width: width + 'px', height: height + 'px', transform: `scale(${scale})` }"
          >
            <svg class="edges" :width="width" :height="height" aria-hidden="true">
              <defs>
                <marker
                  v-for="kind in usedEdgeKinds"
                  :id="`infra-arrow-${kind}`"
                  :key="kind"
                  viewBox="0 0 8 8"
                  refX="7.5"
                  refY="4"
                  markerWidth="7"
                  markerHeight="7"
                  orient="auto"
                >
                  <path d="M0,0.5 L8,4 L0,7.5 z" :style="{ fill: INFRA_EDGE_KINDS[kind].color }" />
                </marker>
              </defs>
              <path
                v-for="e in edges"
                :key="e.id"
                class="edge"
                :class="{ active: isEdgeActive(e.edge), dim: active && !isEdgeActive(e.edge) }"
                :d="e.path"
                :style="{ stroke: INFRA_EDGE_KINDS[e.edge.kind].color }"
                :marker-end="`url(#infra-arrow-${e.edge.kind})`"
              />
            </svg>

            <span
              v-for="(title, i) in graph.columns"
              :key="title"
              class="col-title"
              :style="{ left: PAD + i * colStep + 'px', top: PAD + 'px', width: nodeW + 'px' }"
            >{{ title }}</span>

            <button
              v-for="n in placed"
              :key="n.key"
              type="button"
              class="node"
              :class="{
                selected: selected === n.key,
                dim: isNodeDim(n.key),
                match: matches?.has(n.key),
              }"
              :data-key="n.key"
              :style="{
                left: n.x + 'px',
                top: n.y + 'px',
                width: nodeW + 'px',
                height: NODE_H + 'px',
                '--kind': INFRA_NODE_KINDS[n.node.kind].color,
              }"
              :aria-pressed="selected === n.key"
              @click.stop="toggle(n.key)"
              @pointerenter="onHover($event, n.key)"
              @pointerleave="onHover($event, null)"
            >
              <span class="node-label">{{ n.node.label }}</span>
              <span v-if="n.node.sub" class="node-sub">{{ n.node.sub }}</span>
            </button>

            <!-- Подписи только у связей выбранного узла: иначе граф не читается -->
            <template v-for="e in edges" :key="e.id">
              <span
                v-if="e.edge.label && isEdgeActive(e.edge)"
                class="edge-label"
                :style="labelStyle(e)"
              >{{ e.edge.label }}</span>
            </template>
          </div>
        </div>
      </div>

      <div v-else class="list">
        <p v-if="!listGroups.length" class="list-empty">Ничего не найдено</p>
        <section v-for="group in listGroups" :key="group.title" class="list-group">
          <h3 class="list-title">{{ group.title }}</h3>
          <div class="list-grid">
            <button
              v-for="n in group.nodes"
              :key="n.key"
              type="button"
              class="card"
              :class="{ selected: selected === n.key }"
              :style="{ '--kind': INFRA_NODE_KINDS[n.node.kind].color }"
              :aria-pressed="selected === n.key"
              @click="toggle(n.key)"
            >
              <span class="card-label">{{ n.node.label }}</span>
              <span v-if="n.node.sub" class="card-sub">{{ n.node.sub }}</span>
              <span v-if="n.out.length" class="card-links"><b>→</b> {{ n.out.join(', ') }}</span>
              <span v-if="n.in.length" class="card-links"><b>←</b> {{ n.in.join(', ') }}</span>
            </button>
          </div>
        </section>
      </div>

      <div class="legend">
        <template v-if="mode === 'graph'">
          <button
            v-for="kind in usedEdgeKinds"
            :key="kind"
            class="legend-toggle"
            :class="{ off: hiddenKinds.includes(kind) }"
            :aria-pressed="!hiddenKinds.includes(kind)"
            :title="hiddenKinds.includes(kind) ? 'Показать связи' : 'Скрыть связи'"
            @click="toggleKind(kind)"
          >
            <span class="legend-line" :style="{ background: INFRA_EDGE_KINDS[kind].color }" />
            {{ INFRA_EDGE_KINDS[kind].label }}
          </button>
          <span class="legend-sep" />
        </template>
        <span v-for="kind in usedNodeKinds" :key="kind.label" class="legend-item">
          <span class="legend-dot" :style="{ background: kind.color }" />
          {{ kind.label }}
        </span>
        <span v-if="mode === 'graph' && isWide" class="legend-hint">Ctrl + колесо — масштаб</span>
      </div>
    </div>

    <aside class="panel">
      <NodeDetails v-if="isWide && selectedNode" />
      <template v-else>
        <h2 class="panel-title">{{ graph.title }}</h2>
        <p class="panel-text">{{ graph.summary }}</p>
        <p class="panel-hint">Нажмите на узел, чтобы увидеть его связи и подробности.</p>
        <template v-if="graph.notes?.length">
          <h3 class="panel-subtitle">Что важно знать</h3>
          <ul class="notes">
            <li v-for="note in graph.notes" :key="note">{{ note }}</li>
          </ul>
        </template>
      </template>
    </aside>

    <Transition name="sheet">
      <div v-if="!isWide && selectedNode" class="sheet" role="dialog" :aria-label="selectedNode.node.label">
        <NodeDetails />
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.infra {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}
/* Запас под выезжающую снизу карточку, чтобы она не закрывала конец страницы */
.infra.sheet-open {
  padding-bottom: 58vh;
}
@media (min-width: 1100px) {
  .infra {
    grid-template-columns: minmax(0, 1fr) clamp(320px, 24vw, 420px);
  }
  .panel {
    position: sticky;
    top: calc(var(--header-h, 56px) + 60px);
    max-height: calc(100vh - var(--header-h, 56px) - 76px);
    overflow-y: auto;
  }
}
.canvas-wrap {
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-bg-secondary);
  overflow: hidden;
}

/* ---------- панель инструментов ---------- */
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border-bottom: 1px solid var(--color-border);
}
.search {
  position: relative;
  flex: 1 1 180px;
  max-width: 320px;
}
.search-icon {
  position: absolute;
  left: 10px;
  top: 50%;
  width: 14px;
  height: 14px;
  transform: translateY(-50%);
  color: var(--color-text-muted);
  pointer-events: none;
}
.search-input {
  width: 100%;
  height: 34px;
  padding: 0 10px 0 30px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-bg);
  color: var(--color-text);
  font: inherit;
  font-size: 13px;
  outline: none;
}
.search-input::placeholder {
  color: var(--color-text-muted);
}
.search-input:focus {
  border-color: var(--accent-border);
  box-shadow: 0 0 0 3px var(--accent-bg);
}
.segmented,
.zoom {
  display: flex;
  align-items: center;
  height: 34px;
  padding: 2px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-bg);
}
.segmented {
  margin-left: auto;
}
.segmented button,
.zoom-value {
  height: 100%;
  padding: 0 12px;
  border: 0;
  border-radius: var(--radius-sm);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
}
.segmented button:hover,
.zoom-value:hover {
  color: var(--color-text);
}
.segmented button.on {
  background: var(--color-bg-tertiary);
  color: var(--color-text);
}
.zoom-value {
  min-width: 52px;
  padding: 0 4px;
  font-variant-numeric: tabular-nums;
}
.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: var(--radius-sm);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
  flex-shrink: 0;
}
.icon-btn:hover {
  color: var(--color-text);
  background: var(--fill-hover);
}
.icon-btn svg {
  width: 15px;
  height: 15px;
}
button:focus-visible,
.search-input:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 1px;
}

/* ---------- схема ---------- */
.viewport {
  overflow: auto;
  padding: 8px;
  overscroll-behavior-x: contain;
}
.viewport.dragging {
  cursor: grabbing;
  user-select: none;
}
.stage-box {
  margin: 0 auto;
}
.stage {
  position: relative;
  transform-origin: 0 0;
}
.edges {
  position: absolute;
  inset: 0;
}
.col-title {
  position: absolute;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  text-align: center;
  color: var(--color-text-muted);
}
.edge {
  fill: none;
  stroke-width: 1.3;
  opacity: 0.5;
  transition: opacity 0.15s;
}
.edge.active {
  stroke-width: 2;
  opacity: 1;
}
.edge.dim {
  opacity: 0.07;
}
.edge-label {
  position: absolute;
  transform: translate(-50%, -50%);
  padding: 1px 6px;
  border-radius: var(--radius-sm);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border);
  font-size: 11px;
  font-weight: 500;
  white-space: nowrap;
  color: var(--color-text);
  pointer-events: none;
}
.node {
  position: absolute;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 0 10px 0 14px;
  border: 1px solid var(--color-border);
  border-radius: 9px;
  background: var(--color-bg-tertiary);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: opacity 0.15s, border-color 0.15s;
}
.node::before {
  content: '';
  position: absolute;
  left: 0;
  top: 9px;
  bottom: 9px;
  width: 3px;
  border-radius: 1.5px;
  background: var(--kind);
}
.node:hover {
  border-color: var(--color-border-hover);
}
.node.match {
  border-color: var(--accent-border);
}
.node.selected {
  border-color: var(--kind);
  box-shadow: 0 0 0 1px var(--kind);
}
.node.dim {
  opacity: 0.25;
}
.node-label,
.node-sub {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.node-label {
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text);
}
.node-sub {
  font-size: 10.5px;
  line-height: 1.3;
  color: var(--color-text-muted);
}

/* ---------- список ---------- */
.list {
  padding: 12px;
  display: grid;
  gap: 18px;
}
.list-empty {
  padding: 32px 0;
  text-align: center;
  font-size: 13px;
  color: var(--color-text-muted);
}
.list-title {
  margin-bottom: 8px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--color-text-muted);
}
.list-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 8px;
}
.card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 10px 12px 10px 16px;
  border: 1px solid var(--color-border);
  border-radius: 9px;
  background: var(--color-bg-tertiary);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s;
}
.card::before {
  content: '';
  position: absolute;
  left: 0;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 1.5px;
  background: var(--kind);
}
.card:hover {
  border-color: var(--color-border-hover);
}
.card.selected {
  border-color: var(--kind);
  box-shadow: 0 0 0 1px var(--kind);
}
.card-label {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text);
  overflow-wrap: anywhere;
}
.card-sub {
  font-size: 12px;
  color: var(--color-text-muted);
}
.card-links {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.card-links b {
  color: var(--color-text-muted);
  font-weight: 600;
}

/* ---------- легенда ---------- */
.legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 14px;
  padding: 8px 12px;
  border-top: 1px solid var(--color-border);
  font-size: 12px;
  color: var(--color-text-secondary);
}
.legend-item,
.legend-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.legend-toggle {
  padding: 3px 9px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-full);
  background: var(--fill-soft);
  color: var(--color-text);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
  transition: opacity 0.15s, border-color 0.15s;
}
.legend-toggle:hover {
  border-color: var(--color-border-hover);
}
.legend-toggle.off {
  opacity: 0.45;
  text-decoration: line-through;
}
.legend-line {
  width: 16px;
  height: 2px;
  border-radius: 1px;
}
.legend-dot {
  width: 3px;
  height: 12px;
  border-radius: 1.5px;
}
.legend-sep {
  width: 1px;
  height: 14px;
  background: var(--color-border);
}
.legend-hint {
  margin-left: auto;
  color: var(--color-text-muted);
}

/* ---------- боковая панель и карточка узла ---------- */
.panel,
.sheet {
  border: 1px solid var(--color-border);
  background: var(--color-bg-secondary);
  padding: 18px;
}
.panel {
  border-radius: var(--radius-lg);
}
.sheet {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 40;
  max-height: 56vh;
  overflow-y: auto;
  overscroll-behavior: contain;
  border-width: 1px 0 0;
  border-radius: 16px 16px 0 0;
  padding-bottom: calc(18px + env(safe-area-inset-bottom));
  box-shadow: 0 -12px 32px rgba(0, 0, 0, 0.35);
}
.sheet-enter-active,
.sheet-leave-active {
  transition: transform 0.2s ease, opacity 0.2s ease;
}
.sheet-enter-from,
.sheet-leave-to {
  transform: translateY(24px);
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .sheet-enter-active,
  .sheet-leave-active {
    transition: none;
  }
}
.details-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}
.kind-badge {
  display: inline-block;
  padding: 2px 9px;
  border-radius: var(--radius-full);
  border: 1px solid color-mix(in srgb, var(--kind) 30%, transparent);
  background: color-mix(in srgb, var(--kind) 10%, transparent);
  color: var(--kind);
  font-size: 11px;
  font-weight: 500;
}
.panel-title {
  font-size: 17px;
  font-weight: 700;
  margin-bottom: 8px;
  overflow-wrap: anywhere;
}
.panel-text {
  font-size: 13px;
  color: var(--color-text-secondary);
}
.panel-hint {
  margin-top: 12px;
  font-size: 12px;
  color: var(--color-text-muted);
}
.panel-subtitle {
  margin: 18px 0 8px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--color-text-muted);
}
.count {
  margin-left: 4px;
  font-weight: 500;
  letter-spacing: 0;
}
.facts {
  margin-top: 14px;
  display: grid;
  gap: 2px;
  font-size: 12.5px;
}
.facts dt {
  color: var(--color-text-muted);
  font-size: 11.5px;
}
.facts dd {
  margin-bottom: 8px;
  color: var(--color-text);
  overflow-wrap: anywhere;
}
.links,
.notes {
  list-style: none;
  display: grid;
  gap: 10px;
}
.notes li {
  position: relative;
  padding-left: 14px;
  font-size: 12.5px;
  color: var(--color-text-secondary);
}
.notes li::before {
  content: '';
  position: absolute;
  left: 0;
  top: 8px;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--color-border-hover);
}
.link-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  width: calc(100% + 16px);
  min-height: 32px;
  padding: 6px 8px;
  margin: 0 -8px;
  border: 0;
  border-radius: var(--radius-sm);
  background: none;
  color: var(--color-text);
  font: inherit;
  font-size: 13px;
  font-weight: 500;
  text-align: left;
  cursor: pointer;
}
.link-btn:hover {
  background: var(--fill-hover);
}
.link-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}
.link-name {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
.link-kind {
  font-size: 11px;
  font-weight: 400;
  color: var(--color-text-muted);
}
.link-label,
.link-detail {
  padding-left: 16px;
  font-size: 12px;
  overflow-wrap: anywhere;
}
.link-label {
  color: var(--color-text-secondary);
  font-family: 'JetBrains Mono', ui-monospace, Consolas, monospace;
  font-size: 11.5px;
}
.link-detail {
  margin-top: 2px;
  color: var(--color-text-muted);
}

@media (max-width: 640px) {
  .search {
    flex-basis: 100%;
    max-width: none;
  }
  .segmented {
    margin-left: 0;
  }
  .zoom {
    margin-left: auto;
  }
  .list-grid {
    grid-template-columns: 1fr;
  }
}
</style>
