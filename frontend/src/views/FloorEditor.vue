<template>
  <section>
    <header class="page-header">
      <div>
        <h2>{{ t('admin.floorEditor.title', { name: floor?.name || '…' }) }}</h2>
        <p class="page-sub">{{ t('admin.floorEditor.quickGuide') }}</p>
      </div>
      <div class="header-actions">
        <button class="btn-primary" @click="saveAll" :disabled="saving">{{ saving ? t('admin.floorEditor.saving') : t('admin.floorEditor.saveRegions') }}</button>
        <button class="btn-ghost" @click="$router.push('/admin/floors')">{{ t('admin.floorEditor.back') }}</button>
      </div>
    </header>

    <div class="editor-grid">
      <div class="card plan-card">
        <div class="toolbar">
          <span class="toolbar-label">{{ t('admin.floorEditor.drawMode') }}</span>
          <div class="tool-switch">
            <button
              class="tool-btn"
              :class="{ active: drawMode === 'rect' }"
              type="button"
              @click="drawMode = 'rect'"
            >{{ t('admin.floorEditor.modeRect') }}</button>
            <button
              class="tool-btn"
              :class="{ active: drawMode === 'polygon' }"
              type="button"
              @click="drawMode = 'polygon'"
            >{{ t('admin.floorEditor.modePolygon') }}</button>
          </div>
        </div>
        <p class="toolbar-tip">{{ drawMode === 'polygon' ? t('admin.floorEditor.polygonHint') : t('admin.floorEditor.rectHint') }}</p>
        <div class="status-legend">
          <span class="legend-title">{{ t('admin.floorEditor.statusLegend') }}</span>
          <span class="legend-item"><i class="swatch swatch-available"></i>{{ t('admin.floorEditor.statusAvailable') }}</span>
          <span class="legend-item"><i class="swatch swatch-unavailable"></i>{{ t('admin.floorEditor.statusUnavailable') }}</span>
          <span class="legend-item"><i class="swatch swatch-maintenance"></i>{{ t('admin.floorEditor.statusMaintenance') }}</span>
        </div>

        <div v-if="!floor?.image_url" class="no-image">{{ t('admin.floorEditor.noImage') }}</div>
        <div
          v-else
          ref="stageEl"
          class="stage"
          @mousedown="onStageDown"
          @mousemove="onStageMove"
          @mouseup="onStageUp"
          @mouseleave="onStageUp"
          @dblclick="onStageDblClick"
        >
          <img :src="floor.image_url" :alt="floor.name" draggable="false" @load="onPlanImageLoad" />
          <svg class="region-svg" viewBox="0 0 1 1" preserveAspectRatio="none">
            <!-- Placed regions -->
            <g
              v-for="s in placedSpaces"
              :key="s.id"
              @mouseenter="hoveredId = s.id"
              @mouseleave="hoveredId = null"
            >
              <polygon
                v-if="s.region.shape === 'polygon'"
                :points="svgPoints(s.region.points)"
                class="region-shape"
                :class="regionClasses(s)"
                @mousedown.stop="onRegionDown($event, s)"
                @dblclick.stop="onRegionDblClick($event, s)"
              />
              <rect
                v-else
                :x="s.region.x"
                :y="s.region.y"
                :width="s.region.w"
                :height="s.region.h"
                :transform="rectTransform(s.region)"
                class="region-shape"
                :class="regionClasses(s)"
                @mousedown.stop="onRegionDown($event, s)"
              />
            </g>

            <!-- Draft rectangle -->
            <rect
              v-if="draftRect"
              :x="draftRect.x"
              :y="draftRect.y"
              :width="draftRect.w"
              :height="draftRect.h"
              class="region-shape draft"
            />

            <!-- Draft polygon -->
            <g v-if="draftPolygon">
              <polyline
                v-if="draftPolygon.points.length"
                :points="svgPoints(draftPolygon.points) + (cursor ? ' ' + cursor[0] + ',' + cursor[1] : '')"
                class="draft-line"
              />
            </g>
          </svg>

          <!-- Labels + handles in screen pixels (avoids SVG stretch distortion) -->
          <div class="stage-overlay">
            <div
              v-for="s in placedSpaces"
              :key="'lbl-' + s.id"
              class="region-label"
              :class="{ 'label-selected': s.id === selectedId }"
              :style="labelStyle(s)"
            >{{ s.name }}</div>

            <template v-if="selected?.region">
              <template v-if="selected.region.shape === 'polygon'">
                <div
                  v-for="(mid, ei) in edgeMidpointsOf(selected.region)"
                  :key="'eh-' + ei"
                  class="handle-dot handle-edge"
                  :style="pointStyle(mid[0], mid[1])"
                  @mousedown.stop="onEdgeDown($event, selected, mid[2])"
                  @dblclick.stop="onEdgeDblClick($event, selected, mid[2], mid[0], mid[1])"
                />
                <div
                  v-for="(pt, vi) in selected.region.points"
                  :key="'vh-' + vi"
                  class="handle-dot handle-vertex"
                  :style="pointStyle(pt[0], pt[1])"
                  @mousedown.stop="onVertexDown($event, selected, vi)"
                />
              </template>
              <template v-else>
                <div
                  class="rotate-connector"
                  :style="rotateLineStyle(selected.region)"
                />
                <div
                  class="handle-dot handle-resize"
                  :style="pointStyle(resizeHandle(selected.region)[0], resizeHandle(selected.region)[1])"
                  title="Resize"
                  @mousedown.stop="onResizeDown($event, selected)"
                />
                <div
                  class="handle-dot handle-rotate"
                  :style="pointStyle(rotateHandlePos(selected.region)[0], rotateHandlePos(selected.region)[1])"
                  title="Rotate"
                  @mousedown.stop="onRotateDown($event, selected)"
                />
              </template>
            </template>

            <div
              v-for="(pt, i) in draftPolygon?.points || []"
              :key="'dp-' + i"
              class="handle-dot handle-draft"
              :style="pointStyle(pt[0], pt[1])"
            />
          </div>
        </div>
      </div>

      <div class="card side-panel">
        <div class="side-head">
          <h3>{{ t('admin.floorEditor.spacesOnFloor') }}</h3>
          <span class="side-count">{{ placedSpaces.length }}</span>
        </div>

        <input
          v-model="spaceSearch"
          type="search"
          class="space-search"
          :placeholder="t('admin.floorEditor.searchSpaces')"
        />

        <div v-if="selected" class="selected-box">
          <div class="sel-tag">{{ t('admin.floorEditor.editing') }}</div>
          <div class="sel-name">{{ selected.name }}</div>
          <div class="sel-meta">
            {{ t('admin.floorEditor.capacity', { n: selected.capacity }) }}
            <span v-if="shapeLabel(selected.region) !== t('admin.floorEditor.shapeRect')" class="sel-shape"> · {{ shapeLabel(selected.region) }}</span>
          </div>

          <div class="form-group compact">
            <label>{{ t('admin.floorEditor.statusLabel') }}</label>
            <select v-model="selected.status">
              <option value="available">{{ t('admin.floorEditor.statusAvailable') }}</option>
              <option value="unavailable">{{ t('admin.floorEditor.statusUnavailable') }}</option>
              <option value="maintenance">{{ t('admin.floorEditor.statusMaintenance') }}</option>
            </select>
          </div>

          <div v-if="selected.region.shape === 'rect'" class="form-group compact">
            <label>{{ t('admin.floorEditor.rotation') }}</label>
            <input
              v-model.number="selected.region.rotation"
              type="range"
              min="-180"
              max="180"
              step="1"
            />
            <span class="muted small">{{ Math.round(selected.region.rotation || 0) }}°</span>
          </div>

          <div v-if="selected.region.shape === 'polygon'" class="form-group compact">
            <label>{{ t('admin.floorEditor.vertices', { n: selected.region.points.length }) }}</label>
            <p class="muted small">{{ t('admin.floorEditor.vertexHint') }}</p>
          </div>

          <div v-if="selected.region.shape === 'rect'" class="convert-hint">
            <p class="muted small">{{ t('admin.floorEditor.convertHint') }}</p>
            <button
              class="btn-ghost btn-sm"
              type="button"
              @click="convertToPolygon(selected)"
            >{{ t('admin.floorEditor.convertPolygon') }}</button>
          </div>

          <div class="sel-actions">
            <button
              v-if="selected.region.shape === 'polygon' && selected.region.points.length > 3"
              class="btn-ghost btn-sm"
              type="button"
              @click="removeLastVertex(selected)"
            >{{ t('admin.floorEditor.removeVertex') }}</button>
            <button class="btn-ghost btn-sm danger" type="button" @click="unplace(selected)">{{ t('admin.floorEditor.removeFromPlan') }}</button>
          </div>
        </div>

        <div class="list-section">
          <h4>{{ t('admin.floorEditor.placed', { n: filteredPlacedSpaces.length }) }}</h4>
          <p v-if="!filteredPlacedSpaces.length" class="empty-list">{{ t('admin.floorEditor.noPlaced') }}</p>
          <button
            v-for="s in filteredPlacedSpaces"
            :key="s.id"
            type="button"
            class="list-row"
            :class="{ active: s.id === selectedId, hovered: s.id === hoveredId }"
            @click="selectedId = s.id"
            @mouseenter="hoveredId = s.id"
            @mouseleave="hoveredId = selectedId"
          >
            <span class="list-name">{{ s.name }}</span>
            <span class="list-cap">{{ s.capacity || '—' }}</span>
          </button>
        </div>

        <div class="list-section muted-section" v-if="unplacedSpaces.length">
          <h4>{{ t('admin.floorEditor.unplaced', { n: unplacedSpaces.length }) }}</h4>
          <p class="hint-text">{{ t('admin.floorEditor.unplacedHint') }}</p>
          <div v-for="s in unplacedSpaces" :key="s.id" class="chip-row">{{ s.name }}</div>
        </div>

        <details class="list-section attach-section">
          <summary>{{ t('admin.floorEditor.addExisting') }}</summary>
          <select v-model.number="addExistingId" class="attach-select">
            <option :value="0">{{ t('admin.floorEditor.selectSpace') }}</option>
            <option v-for="s in otherSpaces" :key="s.id" :value="s.id">{{ s.name }} (floor {{ s.floor_id || "—" }})</option>
          </select>
          <button class="btn-ghost btn-sm attach-btn" :disabled="!addExistingId" @click="addExisting">{{ t('admin.floorEditor.attachFloor') }}</button>
        </details>
      </div>
    </div>

    <div v-if="linkModal.open" class="modal-overlay" @click.self="cancelDraft">
      <div class="modal-box">
        <h3>{{ t('admin.floorEditor.assignTitle') }}</h3>
        <div class="form-group">
          <label>{{ t('admin.floorEditor.attachExisting') }}</label>
          <select v-model.number="linkModal.spaceId">
            <option :value="0">{{ t('admin.floorEditor.createNew') }}</option>
            <option v-for="s in unplacedSpaces" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </div>
        <template v-if="linkModal.spaceId === 0">
          <div class="form-group"><label>{{ t('admin.floorEditor.newName') }}</label><input v-model="linkModal.name" placeholder="e.g. A12" /></div>
          <div class="form-group"><label>{{ t('admin.floorEditor.capacityLabel') }}</label><input v-model.number="linkModal.capacity" type="number" /></div>
        </template>
        <div class="form-actions">
          <button class="btn-primary" @click="confirmDraft">{{ t('admin.floorEditor.place') }}</button>
          <button class="btn-ghost" @click="cancelDraft">{{ t('admin.floorEditor.cancel') }}</button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, watch, nextTick } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import axios from "axios";
import { useFloorStore } from "../stores/floors";
import { useSpaceStore } from "../stores/spaces";
import {
  parseRegion,
  serializeRegion,
  regionCenter,
  rectCorners,
  pointsToSvg,
  rectToPolygon,
  translateRegion,
  hitTestRegion,
  nearestEdgeIndex,
  insertVertex,
  removeVertex,
  angleDeg,
  rotatePoint,
  clamp01,
  regionBBox,
  edgeMidpoints,
  moveEdge,
} from "../utils/regionGeometry";

const { t } = useI18n();
const route = useRoute();
const floorStore = useFloorStore();
const spaceStore = useSpaceStore();
const floorId = Number(route.params.id);

const floor = ref(null);
const stageEl = ref(null);
const selectedId = ref(null);
const saving = ref(false);
const addExistingId = ref(0);
const redrawTick = ref(0);
const drawMode = ref("polygon");
const cursor = ref(null);
const spaceSearch = ref("");
const hoveredId = ref(null);
let stageResizeObserver = null;

const spaces = reactive([]);

const placedSpaces = computed(() => spaces.filter((s) => s.region));
const unplacedSpaces = computed(() => spaces.filter((s) => !s.region));
const otherSpaces = computed(() => spaceStore.items.filter((s) => s.floor_id !== floorId));
const selected = computed(() => spaces.find((s) => s.id === selectedId.value) || null);
const filteredPlacedSpaces = computed(() => {
  const q = spaceSearch.value.trim().toLowerCase();
  const list = [...placedSpaces.value].sort((a, b) => a.name.localeCompare(b.name));
  if (!q) return list;
  return list.filter((s) => s.name.toLowerCase().includes(q));
});

function regionClasses(s) {
  const status = s.status || "available";
  return {
    selected: s.id === selectedId.value,
    hovered: s.id === hoveredId.value,
    "status-available": status === "available",
    "status-unavailable": status === "unavailable",
    "status-maintenance": status === "maintenance",
  };
}

function edgeMidpointsOf(region) {
  return edgeMidpoints(region);
}

function svgPoints(points) {
  return pointsToSvg(points);
}

function rectTransform(region) {
  if (!region.rotation) return "";
  const [cx, cy] = regionCenter(region);
  return `rotate(${region.rotation} ${cx} ${cy})`;
}

function pointStyle(x, y) {
  return { left: `${x * 100}%`, top: `${y * 100}%` };
}

function labelStyle(s) {
  redrawTick.value;
  const [x, y] = regionCenter(s.region);
  const bb = regionBBox(s.region);
  const stage = stageEl.value?.getBoundingClientRect();
  const maxW = bb && stage ? Math.max(48, bb.w * stage.width * 0.92) : 96;
  return { ...pointStyle(x, y), maxWidth: `${maxW}px` };
}

function rotateHandlePos(region) {
  redrawTick.value;
  const [cx, cy] = regionCenter(region);
  const rad = ((region.rotation || 0) * Math.PI) / 180;
  const stage = stageEl.value?.getBoundingClientRect();
  const offsetPx = 36;
  const normY = stage ? -offsetPx / stage.height : -0.04;
  return rotatePoint(cx, cy + normY, cx, cy, rad);
}

function rotateLineStyle(region) {
  redrawTick.value;
  const stage = stageEl.value?.getBoundingClientRect();
  if (!stage) return { display: "none" };
  const [cx, cy] = regionCenter(region);
  const [rx, ry] = rotateHandlePos(region);
  const x1 = cx * stage.width;
  const y1 = cy * stage.height;
  const x2 = rx * stage.width;
  const y2 = ry * stage.height;
  const len = Math.hypot(x2 - x1, y2 - y1);
  const angle = (Math.atan2(y2 - y1, x2 - x1) * 180) / Math.PI;
  return {
    left: `${cx * 100}%`,
    top: `${cy * 100}%`,
    width: `${len}px`,
    transform: `rotate(${angle}deg)`,
  };
}

function resizeHandle(region) {
  return rectCorners(region)[2];
}

function shapeLabel(region) {
  if (!region) return "";
  if (region.shape === "polygon") return t("admin.floorEditor.shapePolygon", { n: region.points.length });
  if (region.rotation) return t("admin.floorEditor.shapeRotated", { deg: Math.round(region.rotation) });
  return t("admin.floorEditor.shapeRect");
}

function convertToPolygon(s) {
  if (s.region?.shape === "rect") s.region = rectToPolygon(s.region);
}

function removeLastVertex(s) {
  if (s.region?.shape !== "polygon") return;
  const idx = s.region.points.length - 1;
  s.region = removeVertex(s.region, idx);
}

function stagePos(e) {
  const rect = stageEl.value.getBoundingClientRect();
  return {
    x: clamp01((e.clientX - rect.left) / rect.width),
    y: clamp01((e.clientY - rect.top) / rect.height),
  };
}

function localPoint(region, px, py) {
  const [cx, cy] = regionCenter(region);
  const rad = (-(region.rotation || 0) * Math.PI) / 180;
  return rotatePoint(px, py, cx, cy, rad);
}

// ── Drawing ─────────────────────────────────────────────────────────
const draft = reactive({ active: false, startX: 0, startY: 0, x: 0, y: 0, w: 0, h: 0 });
const draftPolygon = ref(null);

const draftRect = computed(() => {
  if (!draft.active || drawMode.value !== "rect") return null;
  if (draft.w < 0.005 && draft.h < 0.005) return null;
  return { x: draft.x, y: draft.y, w: draft.w, h: draft.h };
});

const moveState = reactive({
  mode: null,
  space: null,
  vertexIndex: -1,
  edgeIndex: -1,
  grabX: 0,
  grabY: 0,
  startPoints: null,
  startMouse: null,
  startRegion: null,
  startAngle: 0,
});

function regionAtPoint(px, py) {
  for (let i = placedSpaces.value.length - 1; i >= 0; i--) {
    const s = placedSpaces.value[i];
    if (hitTestRegion(s.region, px, py)) return s;
  }
  return null;
}

function onStageDown(e) {
  if (e.target.closest?.(".handle-dot")) return;
  const p = stagePos(e);

  if (drawMode.value === "polygon") {
    if (e.detail > 1) return;
    const hit = regionAtPoint(p.x, p.y);
    if (hit) {
      onRegionDown(e, hit);
      return;
    }
    if (!draftPolygon.value) {
      selectedId.value = null;
      draftPolygon.value = { points: [[p.x, p.y]] };
    } else {
      draftPolygon.value.points.push([p.x, p.y]);
    }
    return;
  }

  const hit = regionAtPoint(p.x, p.y);
  if (hit) return;

  selectedId.value = null;
  draft.active = true;
  draft.startX = p.x;
  draft.startY = p.y;
  draft.x = p.x;
  draft.y = p.y;
  draft.w = 0;
  draft.h = 0;
}

function onStageMove(e) {
  const p = stagePos(e);
  cursor.value = [p.x, p.y];

  if (draft.active && drawMode.value === "rect") {
    draft.x = Math.min(p.x, draft.startX);
    draft.y = Math.min(p.y, draft.startY);
    draft.w = Math.abs(p.x - draft.startX);
    draft.h = Math.abs(p.y - draft.startY);
    return;
  }

  if (!moveState.mode || !moveState.space) return;
  const region = moveState.space.region;

  if (moveState.mode === "move") {
    const dx = p.x - moveState.startMouse[0];
    const dy = p.y - moveState.startMouse[1];
    if (region.shape === "polygon") {
      region.points = moveState.startPoints.map(([x, y]) => [clamp01(x + dx), clamp01(y + dy)]);
    } else {
      const moved = translateRegion(moveState.startRegion, dx, dy);
      Object.assign(region, moved);
    }
  } else if (moveState.mode === "resize" && region.shape === "rect") {
    const local = localPoint(region, p.x, p.y);
    region.w = Math.min(1 - region.x, Math.max(0.02, local[0] - region.x));
    region.h = Math.min(1 - region.y, Math.max(0.02, local[1] - region.y));
  } else if (moveState.mode === "rotate" && region.shape === "rect") {
    const [cx, cy] = regionCenter(region);
    region.rotation = angleDeg(cx, cy, p.x, p.y) + 90;
  } else if (moveState.mode === "vertex" && region.shape === "polygon") {
    region.points[moveState.vertexIndex] = [clamp01(p.x), clamp01(p.y)];
  } else if (moveState.mode === "edge" && region.shape === "polygon") {
    const dx = p.x - moveState.startMouse[0];
    const dy = p.y - moveState.startMouse[1];
    region.points = moveEdge(
      { shape: "polygon", points: moveState.startPoints },
      moveState.edgeIndex,
      dx,
      dy
    ).points;
  }
}

function onStageUp() {
  if (draft.active && drawMode.value === "rect") {
    draft.active = false;
    if (draft.w > 0.01 && draft.h > 0.01) openLinkModal();
  }
  moveState.mode = null;
  moveState.space = null;
}

function onRegionDblClick(e, s) {
  const p = stagePos(e);
  if (s.region?.shape !== "polygon") return;
  const edge = nearestEdgeIndex(s.region, p.x, p.y);
  if (edge >= 0) s.region = insertVertex(s.region, edge, p.x, p.y);
}

function onStageDblClick(e) {
  const p = stagePos(e);

  if (draftPolygon.value) {
    if (draftPolygon.value.points.length >= 3) {
      finishPolygonDraft();
    }
    return;
  }
}

function finishPolygonDraft() {
  if (!draftPolygon.value || draftPolygon.value.points.length < 3) {
    draftPolygon.value = null;
    return;
  }
  linkModal.open = true;
  linkModal.spaceId = unplacedSpaces.value[0]?.id || 0;
  linkModal.name = "";
  linkModal.capacity = 30;
  linkModal.region = { shape: "polygon", points: [...draftPolygon.value.points] };
  draftPolygon.value = null;
}

function onRegionDown(e, s) {
  selectedId.value = s.id;
  const p = stagePos(e);
  moveState.mode = "move";
  moveState.space = s;
  moveState.startMouse = [p.x, p.y];
  moveState.startRegion = s.region.shape === "rect" ? { ...s.region } : null;
  moveState.startPoints = s.region.shape === "polygon" ? s.region.points.map((pt) => [...pt]) : null;
}

function onResizeDown(e, s) {
  selectedId.value = s.id;
  moveState.mode = "resize";
  moveState.space = s;
}

function onRotateDown(e, s) {
  selectedId.value = s.id;
  moveState.mode = "rotate";
  moveState.space = s;
}

function onVertexDown(e, s, vi) {
  selectedId.value = s.id;
  moveState.mode = "vertex";
  moveState.space = s;
  moveState.vertexIndex = vi;
}

function onEdgeDown(e, s, edgeIndex) {
  selectedId.value = s.id;
  const p = stagePos(e);
  moveState.mode = "edge";
  moveState.space = s;
  moveState.edgeIndex = edgeIndex;
  moveState.startMouse = [p.x, p.y];
  moveState.startPoints = s.region.points.map((pt) => [...pt]);
}

function onEdgeDblClick(e, s, edgeIndex, mx, my) {
  selectedId.value = s.id;
  s.region = insertVertex(s.region, edgeIndex, mx, my);
}

function onKeyDown(e) {
  if (e.key === "Escape") {
    draft.active = false;
    draftPolygon.value = null;
    linkModal.open = false;
  }
  if (e.key === "Enter" && draftPolygon.value) {
    finishPolygonDraft();
  }
}

// ── Link draft to space ─────────────────────────────────────────────
const linkModal = reactive({ open: false, spaceId: 0, name: "", capacity: 30, region: null });

function openLinkModal() {
  linkModal.open = true;
  linkModal.spaceId = unplacedSpaces.value[0]?.id || 0;
  linkModal.name = "";
  linkModal.capacity = 30;
  linkModal.region = {
    shape: "rect",
    x: draft.x,
    y: draft.y,
    w: draft.w,
    h: draft.h,
    rotation: 0,
  };
}

async function confirmDraft() {
  const region = linkModal.region;
  if (linkModal.spaceId) {
    const s = spaces.find((x) => x.id === linkModal.spaceId);
    if (s) s.region = region;
    selectedId.value = linkModal.spaceId;
  } else {
    const created = await spaceStore.create({
      name: linkModal.name || "New Space",
      capacity: linkModal.capacity || 0,
      status: "available",
      floor: floor.value?.level || 0,
      floor_id: floorId,
      amenities: [],
    });
    spaces.push({ ...created, region, amenities: [] });
    selectedId.value = created.id;
  }
  linkModal.open = false;
}

function cancelDraft() {
  linkModal.open = false;
}

function unplace(s) {
  s.region = null;
  if (selectedId.value === s.id) selectedId.value = null;
}

async function addExisting() {
  const src = spaceStore.items.find((s) => s.id === addExistingId.value);
  if (!src) return;
  if (!spaces.find((s) => s.id === src.id)) {
    spaces.push({ ...src, region: parseRegion(src.region_json) });
  }
  addExistingId.value = 0;
}

async function saveAll() {
  saving.value = true;
  try {
    for (const s of spaces) {
      const region_json = serializeRegion(s.region);
      await axios.put(`/api/spaces/${s.id}/region`, { floor_id: floorId, region_json });
      await axios.put(`/api/spaces/${s.id}`, {
        name: s.name,
        capacity: s.capacity,
        location: s.location || "",
        status: s.status || "available",
        floor: s.floor ?? floor.value?.level ?? 0,
        floor_id: s.floor_id ?? floorId,
        region_json,
        amenities: typeof s.amenities === "string" ? s.amenities : JSON.stringify(s.amenities || []),
        shape: s.shape || "rect",
        images: typeof s.images === "string" ? s.images : JSON.stringify(s.images || []),
        documents: typeof s.documents === "string" ? s.documents : JSON.stringify(s.documents || []),
        layout_json: s.layout_json || "{}",
      });
    }
    await spaceStore.fetchAll();
  } catch (err) {
    alert(t("admin.floorEditor.saveFailed", { error: err.response?.data?.error || err.message }));
  } finally {
    saving.value = false;
  }
}

function attachStageObserver() {
  if (!stageEl.value || stageResizeObserver) return;
  stageResizeObserver = new ResizeObserver(() => {
    redrawTick.value++;
  });
  stageResizeObserver.observe(stageEl.value);
}

function onPlanImageLoad() {
  redrawTick.value++;
  nextTick(() => attachStageObserver());
}

onMounted(async () => {
  window.addEventListener("keydown", onKeyDown);
  const { data } = await axios.get(`/api/floors/${floorId}`);
  floor.value = data.data || data;
  await floorStore.fetchAll();
  await spaceStore.fetchAll();
  spaces.splice(0, spaces.length);
  spaceStore.items
    .filter((s) => s.floor_id === floorId)
    .forEach((s) => spaces.push({ ...s, region: parseRegion(s.region_json) }));
  await nextTick();
  attachStageObserver();
});

watch(() => floor.value?.image_url, async () => {
  await nextTick();
  attachStageObserver();
});

onUnmounted(() => {
  window.removeEventListener("keydown", onKeyDown);
  stageResizeObserver?.disconnect();
  stageResizeObserver = null;
});
</script>

<style scoped>
.page-sub {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--color-muted);
  font-weight: 500;
}
.header-actions {
  display: flex;
  gap: 10px;
  flex-shrink: 0;
}
.editor-grid {
  display: grid;
  grid-template-columns: 1fr 280px;
  gap: 20px;
  align-items: start;
}
.plan-card {
  padding: 14px;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}
.toolbar-label {
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-muted);
}
.tool-switch {
  display: inline-flex;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  overflow: hidden;
  background: var(--color-surface);
}
.toolbar-tip {
  margin: 0 0 8px;
  padding: 8px 10px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-muted);
  background: var(--color-bg);
  border-radius: 6px;
  border: 1px solid var(--color-border);
}
.status-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 16px;
  margin: 0 0 12px;
  padding: 8px 10px;
  font-size: 11px;
  color: var(--color-muted);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 6px;
}
.legend-title {
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  color: var(--color-text);
}
.swatch {
  display: inline-block;
  width: 12px;
  height: 12px;
  border-radius: 2px;
  border: 1px solid rgba(0, 0, 0, 0.2);
}
.swatch-available { background: rgba(0, 200, 83, 0.45); border-color: #00c853; }
.swatch-unavailable { background: rgba(80, 80, 80, 0.45); border-color: #555; }
.swatch-maintenance { background: rgba(255, 92, 0, 0.45); border-color: #ff5c00; }
.convert-hint {
  margin: 8px 0;
  padding: 10px;
  background: var(--color-bg);
  border: 1px dashed var(--color-border);
  border-radius: 6px;
}
.convert-hint .btn-sm {
  margin-top: 6px;
}
.form-group.compact select {
  width: 100%;
  padding: 6px 8px;
  font-size: 13px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  background: var(--color-surface);
}
.tool-btn {
  border: none;
  background: transparent;
  padding: 7px 14px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  color: var(--color-text);
  transition: background 0.12s, color 0.12s;
}
.tool-btn + .tool-btn {
  border-left: 1px solid var(--color-border);
}
.tool-btn.active {
  background: var(--color-brand);
  color: #fff;
}
.no-image {
  padding: 48px 24px;
  text-align: center;
  color: var(--color-muted);
  font-size: 13px;
}
.stage {
  position: relative;
  user-select: none;
  cursor: crosshair;
  border: 1px solid var(--color-border);
  border-radius: 4px;
  background: #f5f0e8;
  overflow: hidden;
}
.stage img {
  display: block;
  width: 100%;
  height: auto;
  pointer-events: none;
}
.region-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}
.region-shape {
  pointer-events: auto;
}
.stage-overlay {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 2;
}
.region-label {
  position: absolute;
  transform: translate(-50%, -50%);
  padding: 2px 7px;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.2;
  text-align: center;
  color: #0a0a0a;
  background: rgba(255, 255, 255, 0.88);
  border: 1px solid rgba(0, 0, 0, 0.15);
  border-radius: 4px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.12);
  pointer-events: none;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.region-label.label-selected {
  font-weight: 800;
  background: #fff;
  border-color: #0a0a0a;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.18);
  z-index: 3;
}
.handle-dot {
  position: absolute;
  transform: translate(-50%, -50%);
  pointer-events: auto;
  box-sizing: border-box;
  z-index: 4;
}
.handle-vertex {
  width: 14px;
  height: 14px;
  background: #0a0a0a;
  border: 2px solid #fff;
  border-radius: 50%;
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.35);
  cursor: crosshair;
}
.handle-edge {
  width: 10px;
  height: 10px;
  background: #fff;
  border: 2px solid #0a0a0a;
  border-radius: 2px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
  cursor: move;
}
.handle-resize {
  width: 14px;
  height: 14px;
  background: #fff;
  border: 2px solid #0a0a0a;
  border-radius: 2px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.25);
  cursor: nwse-resize;
}
.handle-rotate {
  width: 16px;
  height: 16px;
  background: var(--color-brand);
  border: 2px solid #fff;
  border-radius: 50%;
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.3), 0 2px 4px rgba(0, 0, 0, 0.2);
  cursor: grab;
}
.handle-rotate:active {
  cursor: grabbing;
}
.handle-draft {
  width: 8px;
  height: 8px;
  background: var(--color-brand);
  border: 2px solid #fff;
  border-radius: 50%;
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.25);
}
.rotate-connector {
  position: absolute;
  height: 2px;
  background: #888;
  transform-origin: 0 50%;
  pointer-events: none;
  z-index: 3;
}
.region-shape {
  stroke-width: 0.003;
  vector-effect: non-scaling-stroke;
  cursor: move;
  transition: fill 0.12s, stroke 0.12s;
}
.region-shape.status-available {
  fill: rgba(0, 200, 83, 0.25);
  stroke: #00c853;
}
.region-shape.status-unavailable {
  fill: rgba(80, 80, 80, 0.3);
  stroke: #555;
}
.region-shape.status-maintenance {
  fill: rgba(255, 92, 0, 0.25);
  stroke: #ff5c00;
}
.region-shape.hovered {
  filter: brightness(1.08);
}
.region-shape.selected {
  fill: rgba(10, 10, 10, 0.18) !important;
  stroke: #0a0a0a !important;
  stroke-width: 0.004;
}
.region-shape.draft {
  fill: rgba(255, 92, 0, 0.08);
  stroke-dasharray: 0.012 0.008;
  pointer-events: none;
}
.draft-line {
  fill: none;
  stroke: var(--color-brand);
  stroke-width: 0.003;
  vector-effect: non-scaling-stroke;
  stroke-dasharray: 0.01 0.008;
  pointer-events: none;
}
.side-panel {
  padding: 14px;
  max-height: calc(100vh - 140px);
  overflow-y: auto;
}
.side-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
.side-head h3 {
  font-size: 15px;
  font-weight: 800;
  margin: 0;
}
.side-count {
  font-size: 11px;
  font-weight: 700;
  color: var(--color-muted);
  background: var(--color-bg);
  padding: 2px 8px;
  border-radius: 999px;
}
.space-search {
  width: 100%;
  box-sizing: border-box;
  margin-bottom: 12px;
  padding: 8px 10px;
  font-size: 13px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  background: var(--color-surface);
}
.side-panel h4 {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 0 0 8px;
  color: var(--color-muted);
  font-weight: 700;
}
.list-section {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--color-border);
}
.list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  text-align: left;
  padding: 8px 10px;
  margin-bottom: 4px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid transparent;
  border-radius: 6px;
  background: var(--color-surface);
  transition: background 0.12s, border-color 0.12s;
}
.list-row:hover,
.list-row.hovered {
  background: rgba(255, 92, 0, 0.08);
}
.list-row.active {
  background: rgba(255, 92, 0, 0.12);
  border-color: rgba(255, 92, 0, 0.35);
}
.list-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding-right: 8px;
}
.list-cap {
  font-size: 11px;
  font-weight: 600;
  color: var(--color-muted);
  flex-shrink: 0;
}
.empty-list,
.hint-text {
  font-size: 12px;
  color: var(--color-muted);
  line-height: 1.45;
  margin: 0 0 8px;
}
.chip-row {
  display: inline-block;
  font-size: 12px;
  font-weight: 600;
  padding: 4px 10px;
  margin: 0 6px 6px 0;
  border-radius: 999px;
  background: var(--color-bg);
  color: var(--color-muted);
}
.muted-section .chip-row {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
}
.muted {
  color: var(--color-muted);
  font-weight: 500;
}
.small { font-size: 12px; }
.selected-box {
  background: var(--color-bg);
  border: 1px solid var(--color-border);
  border-left: 3px solid var(--color-brand);
  border-radius: 6px;
  padding: 12px;
  margin-bottom: 4px;
}
.sel-tag {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-brand);
  margin-bottom: 4px;
}
.sel-name {
  font-weight: 800;
  font-size: 15px;
}
.sel-meta {
  font-size: 12px;
  color: var(--color-muted);
  margin: 4px 0 10px;
}
.sel-shape {
  color: var(--color-text);
}
.sel-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}
.sel-actions .danger {
  color: #b00020;
}
.form-group.compact {
  margin: 8px 0;
}
.form-group.compact input[type="range"] {
  width: 100%;
}
.attach-section summary {
  cursor: pointer;
  font-size: 12px;
  font-weight: 700;
  color: var(--color-muted);
  user-select: none;
}
.attach-section summary:hover {
  color: var(--color-text);
}
.attach-select {
  width: 100%;
  margin-top: 10px;
  padding: 8px;
  font-size: 13px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
}
.attach-btn {
  margin-top: 8px;
}
@media (max-width: 900px) {
  .editor-grid {
    grid-template-columns: 1fr;
  }
  .side-panel {
    max-height: none;
  }
}
</style>
