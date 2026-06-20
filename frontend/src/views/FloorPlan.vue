<template>
  <section @click="handleGlobalClick">
    <Breadcrumb />
    <header class="page-header">
      <h2>{{ t('admin.floorPlan.title', { name: space?.name || '…' }) }}</h2>
      <div style="display: flex; gap: 12px">
        <button class="btn-primary" @click="saveLayout">{{ t('admin.floorPlan.saveLayout') }}</button>
        <button class="btn-ghost" @click="clearLayout">{{ t('admin.floorPlan.clearLayout') }}</button>
        <button class="btn-ghost" @click="$router.back()">{{ t('admin.floorPlan.back') }}</button>
      </div>
    </header>

    <div class="floor-grid">
      <!-- Asset sidebar: grouped by category, collapsible, searchable -->
      <div class="card asset-sidebar">
        <h3>Assets</h3>
        <input v-model="searchQuery" type="text" class="search-input" placeholder="Search assets..." @focus.prevent />
        <p style="font-size: 12px; color: #666; margin-bottom: 12px">Drag onto canvas</p>

        <div v-for="group in filteredSidebarGroups" :key="group.name" class="sidebar-group">
          <div class="sidebar-group-header" @click="toggleGroup(group.name)">
            <span class="group-arrow">{{ openGroups[group.name] ? "▼" : "▶" }}</span>
            <strong>{{ group.name }}</strong>
            <span class="group-count">{{ group.items.length }}</span>
          </div>
          <div v-show="openGroups[group.name]" class="sidebar-group-body">
            <div
              v-for="asset in group.items"
              :key="asset.id"
              class="asset-drag-item"
              :class="{
                shake: shakeId === asset.id,
                'out-of-stock': availableCount(asset) <= 0,
              }"
              :draggable="availableCount(asset) > 0"
              @dragstart="onDragStart($event, asset)"
            >
              <span class="asset-icon">{{ getSidebarIcon(asset) }}</span>
              <div class="asset-info">
                <strong>{{ asset.name }}</strong>
                <div class="asset-count">
                  <span :class="badgeClass(asset)">{{ badgeLabel(asset) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div v-if="filteredSidebarGroups.length === 0" style="color: #999; font-size: 13px">No assets found</div>
      </div>

      <!-- Canvas -->
      <div
        class="card canvas-wrapper"
        tabindex="0"
        @drop="onDrop"
        @dragover.prevent
        @mousedown="onCanvasMouseDown"
        @mousemove="onCanvasMouseMove"
        @mouseup="onCanvasMouseUp"
        @mouseleave="onCanvasMouseUp"
        @contextmenu.prevent="onCanvasContextMenu"
      >
        <canvas ref="canvasEl" :width="canvasW" :height="canvasH"></canvas>
      </div>
    </div>

  <p class="shortcuts-hint muted small">{{ t('layoutEditor.shortcutsHint') }}</p>
  <p v-if="pasteMessage" class="paste-msg muted small">{{ pasteMessage }}</p>

    <!-- Right-click context menu -->
    <div v-if="contextMenu.visible" class="context-menu" :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }">
      <div v-if="selectionCount === 1" class="context-item" @click="showAssetInfoFromMenu">{{ t('layoutEditor.editDetails') }}</div>
      <div class="context-item" @click="copyFromContextMenu">{{ t('layoutEditor.copy') }}</div>
      <div class="context-item" @click="pasteFromContextMenu">{{ t('layoutEditor.paste') }}</div>
      <div class="context-item" @click="selectAllFromContextMenu">{{ t('layoutEditor.selectAll') }}</div>
      <div class="context-item" @click="removeFromContextMenu">{{ t('layoutEditor.remove') }}</div>
      <div class="context-item" @click="duplicateFromContextMenu">{{ t('layoutEditor.duplicate') }}</div>
    </div>

    <!-- Asset info popup -->
    <div v-if="selectionCount > 0 && infoPopup.visible" class="asset-popup" :style="{ left: infoPopup.x + 'px', top: infoPopup.y + 'px' }">
      <div class="popup-header">
        <span v-if="selectionCount === 1">{{ primaryAsset?.name }}</span>
        <span v-else>{{ t('layoutEditor.itemsSelected', { n: selectionCount }) }}</span>
      </div>
      <div v-if="selectionCount === 1 && primaryAsset" class="popup-body">
        <div class="popup-row"><span class="popup-label">Category:</span> {{ primaryAsset.category }}</div>
        <div class="popup-row"><span class="popup-label">Position:</span> ({{ primaryAsset.x }}, {{ primaryAsset.y }})</div>
        <div class="form-group">
          <label>{{ t('layoutEditor.quantity') }}</label>
          <input v-model.number="editQuantity" type="number" min="1" class="field-input" @blur="autoSaveQuantity" @keyup.enter="autoSaveQuantity" />
        </div>
        <div class="form-group">
          <label>{{ t('layoutEditor.notes') }}</label>
          <textarea v-model="editNotes" rows="2" placeholder="Notes..." class="field-input" @blur="autoSaveNotes"></textarea>
        </div>
      </div>
      <button class="btn-ghost btn-sm" @click="removeSelected">{{ t('layoutEditor.remove') }}</button>
    </div>

    <!-- Bottom bar -->
    <div class="bottom-bar card">
      <span
        >Placed: <strong>{{ placedAssets.length }}</strong> items</span
      >
      <span v-for="cat in categorySummary" :key="cat.name" style="margin-left: 12px"> {{ cat.icon }} {{ cat.count }} </span>
      <div style="flex: 1"></div>
      <button class="btn-primary" @click="saveLayout">Save Layout</button>
      <button class="btn-ghost" @click="clearLayout">Clear All</button>
      <button class="btn-ghost" @click="exportPdf">Export Floor Plan as PDF</button>
    </div>
  </section>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, nextTick } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useSpaceStore } from "../stores/spaces";
import { useAssetStore } from "../stores/assets";
import axios from "axios";
import Breadcrumb from "../components/Breadcrumb.vue";
import { useLayoutCanvasSelection } from "../composables/useLayoutCanvasSelection.js";

const { t } = useI18n();

// ── Stores & Route ──────────────────────────────────────────────────
const route = useRoute();
const spaceStore = useSpaceStore();
const assetStore = useAssetStore();

const space = computed(() => spaceStore.items.find((s) => s.id === Number(route.params.id)));

// ── Canvas refs & dimensions ────────────────────────────────────────
const canvasEl = ref(null);
const canvasW = ref(800);
const canvasH = ref(500);

// ── Placed assets state ─────────────────────────────────────────────
const placedAssets = reactive([]);
let nextId = 1;
function genId() {
  return nextId++;
}

// ── Selection (multi-select, marquee, clipboard) ────────────────────
const editQuantity = ref(1);
const editNotes = ref("");
const pasteMessage = ref("");

const selection = useLayoutCanvasSelection({
  placedAssets,
  getCanvasW: () => canvasW.value,
  getCanvasH: () => canvasH.value,
  genId,
  getAvailableCount: (assetId) => {
    const asset = assetStore.items.find((a) => a.id === assetId);
    if (!asset) return 0;
    return (asset.available || 0) - placedAssets.filter((p) => p.assetId === assetId).length;
  },
  onLayoutChange: () => {},
  onRedraw: () => draw(),
  onPasteSkipped: (skipped) => {
    pasteMessage.value = t("layoutEditor.pasteSkipped", { items: skipped.join(", ") });
    setTimeout(() => { pasteMessage.value = ""; }, 4000);
  },
});

const {
  primaryAsset,
  selectionCount,
  showSelectedPanel,
  isSelected,
  clearSelection,
  hitTestAsset,
  onCanvasMouseDown: selectionMouseDown,
  onCanvasMouseMove: selectionMouseMove,
  onCanvasMouseUp: selectionMouseUp,
  copySelection,
  pasteClipboard,
  duplicateSelection,
  removeSelection,
  drawMarquee,
  selectHitForContext,
  selectAll,
  mount: mountSelection,
  unmount: unmountSelection,
} = selection;

// ── Info popup state ────────────────────────────────────────────────
const infoPopup = reactive({ visible: false, x: 0, y: 0 });

// ── Context menu state ──────────────────────────────────────────────
const contextMenu = reactive({ visible: false, x: 0, y: 0, asset: null });

// ── Sidebar state ───────────────────────────────────────────────────
const searchQuery = ref("");
const openGroups = reactive({
  Seating: true,
  Tables: true,
  "AV Equipment": true,
  Presentation: true,
  Other: true,
});
const shakeId = ref(null);

// ── Category colors for canvas icons ────────────────────────────────
const CATEGORY_COLORS = {
  furniture: "#D4A574",
  audio: "#6B5CE7",
  visual: "#2D9CDB",
  lighting: "#F2C94C",
  cables: "#828282",
  office: "#27AE60",
  electronics: "#EB5757",
};

function categoryColor(cat) {
  return CATEGORY_COLORS[cat] || "#888888";
}

// ── Sidebar icon (emoji fallback) ───────────────────────────────────
const SIDEBAR_ICONS = {
  furniture: "🪑",
  audio: "🎤",
  visual: "📺",
  lighting: "💡",
  cables: "🔌",
  office: "📋",
  electronics: "💻",
};
function getSidebarIcon(asset) {
  return SIDEBAR_ICONS[asset.category] || "📦";
}

// ── Sidebar grouping ────────────────────────────────────────────────
function getSidebarGroup(asset) {
  const name = (asset.name || "").toLowerCase();
  const cat = (asset.category || "").toLowerCase();
  if (cat === "furniture" && (name.includes("chair") || name.includes("stool") || name.includes("seat") || name.includes("bench"))) return "Seating";
  if (cat === "furniture" && (name.includes("table") || name.includes("desk"))) return "Tables";
  if (cat === "furniture") return "Seating"; // default furniture → Seating
  if (cat === "audio") return "AV Equipment";
  if (cat === "visual") return "Presentation";
  return "Other";
}

// ── Filtered sidebar groups ─────────────────────────────────────────
const sidebarGroups = computed(() => {
  const groups = {
    Seating: [],
    Tables: [],
    "AV Equipment": [],
    Presentation: [],
    Other: [],
  };
  assetStore.items.forEach((asset) => {
    const group = getSidebarGroup(asset);
    if (groups[group]) groups[group].push(asset);
  });
  return groups;
});

const filteredSidebarGroups = computed(() => {
  const q = searchQuery.value.toLowerCase();
  const result = [];
  const order = ["Seating", "Tables", "AV Equipment", "Presentation", "Other"];
  for (const name of order) {
    const items = (sidebarGroups.value[name] || []).filter((a) => {
      if (!q) return true;
      return a.name.toLowerCase().includes(q) || a.category.toLowerCase().includes(q);
    });
    if (items.length > 0) {
      result.push({ name, items });
    }
  }
  return result;
});

function toggleGroup(name) {
  openGroups[name] = !openGroups[name];
}

// ── Availability helpers ────────────────────────────────────────────
function availableCount(asset) {
  return (asset.available || 0) - placedCount(asset.id);
}
function placedCount(assetId) {
  return placedAssets.filter((p) => p.assetId === assetId).length;
}
function badgeLabel(asset) {
  const avail = availableCount(asset);
  if (avail <= 0) return "Out of stock";
  return `${avail} avail`;
}
function badgeClass(asset) {
  const avail = availableCount(asset);
  if (avail <= 0) return "badge-gray";
  if (avail < 5) return "badge-red";
  if (avail <= 10) return "badge-orange";
  return "badge-green";
}

// ── Drag from sidebar ───────────────────────────────────────────────
let dragAsset = null;
function onDragStart(e, asset) {
  if (availableCount(asset) <= 0) {
    e.preventDefault();
    shakeId.value = asset.id;
    setTimeout(() => (shakeId.value = null), 500);
    return;
  }
  dragAsset = asset;
  e.dataTransfer.setData("text/plain", asset.id.toString());
  e.dataTransfer.effectAllowed = "move";
}

function onDrop(e) {
  if (!dragAsset) return;
  const rect = canvasEl.value.parentElement.getBoundingClientRect();
  const x = Math.round((e.clientX - rect.left - 20) / 20) * 20;
  const y = Math.round((e.clientY - rect.top - 20) / 20) * 20;
  const id = genId();
  placedAssets.push({
    id,
    assetId: dragAsset.id,
    name: dragAsset.name,
    category: dragAsset.category,
    x: Math.max(5, Math.min(x, canvasW.value - 50)),
    y: Math.max(5, Math.min(y, canvasH.value - 50)),
    notes: "",
    quantity: 1,
  });
  dragAsset = null;
  draw();
}

// ── Canvas mouse handlers ───────────────────────────────────────────
function getCanvasPos(e) {
  const canvas = canvasEl.value;
  if (!canvas) return { x: 0, y: 0 };
  const rect = canvas.getBoundingClientRect();
  const scaleX = canvas.width / rect.width;
  const scaleY = canvas.height / rect.height;
  return {
    x: (e.clientX - rect.left) * scaleX,
    y: (e.clientY - rect.top) * scaleY,
  };
}

function onCanvasMouseDown(e) {
  if (e.button !== 0) return;
  contextMenu.visible = false;
  infoPopup.visible = false;
  selectionMouseDown(e, getCanvasPos);
  if (primaryAsset.value) syncSelectedFields(primaryAsset.value);
}

let animFrame = null;
function onCanvasMouseMove(e) {
  if (animFrame) return;
  animFrame = requestAnimationFrame(() => {
    selectionMouseMove(e, getCanvasPos);
    animFrame = null;
  });
}

function onCanvasMouseUp(e) {
  selectionMouseUp();
  if (showSelectedPanel.value && selectionCount.value > 0) {
    if (e) positionInfoPopup(e);
    infoPopup.visible = true;
  }
}

function syncSelectedFields(asset) {
  editQuantity.value = asset?.quantity || 1;
  editNotes.value = asset?.notes || "";
}

function positionInfoPopup(e) {
  if (e?.clientX != null) {
    infoPopup.x = Math.min(e.clientX + 15, window.innerWidth - 230);
    infoPopup.y = Math.min(e.clientY - 30, window.innerHeight - 260);
  } else if (primaryAsset.value && canvasEl.value) {
    const rect = canvasEl.value.getBoundingClientRect();
    infoPopup.x = rect.left + primaryAsset.value.x + 45;
    infoPopup.y = rect.top + primaryAsset.value.y;
  }
}

// ── Context menu ────────────────────────────────────────────────────
function onCanvasContextMenu(e) {
  const pos = getCanvasPos(e);
  const hit = hitTestAsset(pos.x, pos.y);
  if (hit) {
    selectHitForContext(hit);
    contextMenu.asset = hit;
    contextMenu.x = e.clientX;
    contextMenu.y = e.clientY;
    contextMenu.visible = true;
    syncSelectedFields(hit);
  } else {
    contextMenu.visible = false;
  }
  draw();
}

function handleGlobalClick() {
  // Close context menu when clicking outside its div
  contextMenu.visible = false;
}

function showAssetInfoFromMenu() {
  if (contextMenu.asset) {
    selectHitForContext(contextMenu.asset);
    syncSelectedFields(contextMenu.asset);
    positionInfoPopup({ clientX: contextMenu.x, clientY: contextMenu.y });
    infoPopup.visible = true;
    showSelectedPanel.value = true;
  }
  contextMenu.visible = false;
  draw();
}

function copyFromContextMenu() {
  copySelection();
  contextMenu.visible = false;
}

function pasteFromContextMenu() {
  pasteClipboard();
  contextMenu.visible = false;
}

function selectAllFromContextMenu() {
  selectAll();
  contextMenu.visible = false;
  draw();
}

function removeFromContextMenu() {
  removeSelection();
  infoPopup.visible = false;
  contextMenu.visible = false;
}

function duplicateFromContextMenu() {
  duplicateSelection();
  contextMenu.visible = false;
}

// ── Info popup helpers ──────────────────────────────────────────────
function autoSaveQuantity() {
  if (primaryAsset.value) {
    const item = placedAssets.find((p) => p.id === primaryAsset.value.id);
    if (item) item.quantity = Math.max(1, parseInt(editQuantity.value) || 1);
  }
}

function autoSaveNotes() {
  if (primaryAsset.value) {
    const item = placedAssets.find((p) => p.id === primaryAsset.value.id);
    if (item) item.notes = editNotes.value;
  }
}

function removeSelected() {
  removeSelection();
  infoPopup.visible = false;
  contextMenu.visible = false;
  draw();
}

// ── Category summary for bottom bar ─────────────────────────────────
const categorySummary = computed(() => {
  const cats = {};
  placedAssets.forEach((p) => {
    if (!cats[p.category]) cats[p.category] = { icon: getSidebarIcon({ category: p.category }), count: 0 };
    cats[p.category].count++;
  });
  return Object.values(cats);
});

// ── Canvas drawing ──────────────────────────────────────────────────
function drawAssetIcon(ctx, asset, x, y, fillColor) {
  const cat = (asset.category || "").toLowerCase();
  const cx = x; // top-left of the 40x40 icon area
  const cy = y;
  const boxCenterX = cx + 20;
  const boxCenterY = cy + 20;

  ctx.fillStyle = fillColor;
  ctx.strokeStyle = "#000";
  ctx.lineWidth = 1.5;

  if (asset.name) {
    const n = asset.name.toLowerCase();
    if (n.includes("chair") || n.includes("stool") || n.includes("seat") || n.includes("bench")) {
      // Chair: small rect 20x20 centered
      ctx.fillRect(boxCenterX - 10, boxCenterY - 10, 20, 20);
      ctx.strokeRect(boxCenterX - 10, boxCenterY - 10, 20, 20);
    } else if (n.includes("table") || n.includes("desk")) {
      // Table: larger rect 30x20
      ctx.fillRect(boxCenterX - 15, boxCenterY - 10, 30, 20);
      ctx.strokeRect(boxCenterX - 15, boxCenterY - 10, 30, 20);
    } else if (n.includes("mic") || n.includes("microphone")) {
      // Microphone: circle on a line
      ctx.beginPath();
      ctx.moveTo(boxCenterX, cy + 8);
      ctx.lineTo(boxCenterX, boxCenterY + 2);
      ctx.stroke();
      ctx.beginPath();
      ctx.arc(boxCenterX, cy + 6, 5, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    } else if (n.includes("screen") || n.includes("monitor") || n.includes("display")) {
      // Screen: wide rect 30x15 with stand
      ctx.fillRect(boxCenterX - 15, boxCenterY - 8, 30, 15);
      ctx.strokeRect(boxCenterX - 15, boxCenterY - 8, 30, 15);
      ctx.fillStyle = "#555";
      ctx.fillRect(boxCenterX - 2, boxCenterY + 7, 4, 10);
      ctx.strokeStyle = "#000";
      ctx.strokeRect(boxCenterX - 2, boxCenterY + 7, 4, 10);
    } else if (n.includes("projector")) {
      // Projector: rect 20x15 with small circle (lens)
      ctx.fillRect(boxCenterX - 10, boxCenterY - 8, 20, 15);
      ctx.strokeRect(boxCenterX - 10, boxCenterY - 8, 20, 15);
      ctx.fillStyle = "#fff";
      ctx.beginPath();
      ctx.arc(boxCenterX + 10, boxCenterY, 3, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    } else if (n.includes("laptop") || n.includes("computer") || n.includes("notebook")) {
      // Laptop: two stacked rects
      ctx.fillRect(boxCenterX - 12, boxCenterY - 6, 24, 4);
      ctx.strokeRect(boxCenterX - 12, boxCenterY - 6, 24, 4);
      ctx.fillRect(boxCenterX - 10, boxCenterY + 2, 20, 12);
      ctx.strokeRect(boxCenterX - 10, boxCenterY + 2, 20, 12);
    } else if (n.includes("whiteboard") || n.includes("board")) {
      // Whiteboard: tall rect 12x30
      ctx.fillStyle = "#fff";
      ctx.fillRect(boxCenterX - 6, boxCenterY - 15, 12, 30);
      ctx.strokeStyle = "#000";
      ctx.strokeRect(boxCenterX - 6, boxCenterY - 15, 12, 30);
    } else if (n.includes("speaker")) {
      // Speaker: triangle-ish
      ctx.beginPath();
      ctx.moveTo(boxCenterX - 12, boxCenterY - 10);
      ctx.lineTo(boxCenterX + 12, boxCenterY);
      ctx.lineTo(boxCenterX - 12, boxCenterY + 10);
      ctx.closePath();
      ctx.fill();
      ctx.stroke();
    } else if (cat === "lighting" || n.includes("light") || n.includes("lamp")) {
      // Lighting: circle with rays
      ctx.beginPath();
      ctx.arc(boxCenterX, boxCenterY, 10, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
      ctx.strokeStyle = "#FFD700";
      ctx.lineWidth = 0.5;
      for (let i = 0; i < 4; i++) {
        const angle = (i / 4) * Math.PI * 2;
        ctx.beginPath();
        ctx.moveTo(boxCenterX + Math.cos(angle) * 10, boxCenterY + Math.sin(angle) * 10);
        ctx.lineTo(boxCenterX + Math.cos(angle) * 16, boxCenterY + Math.sin(angle) * 16);
        ctx.stroke();
      }
    } else {
      // Default: rect 24x24
      ctx.fillRect(boxCenterX - 12, boxCenterY - 12, 24, 24);
      ctx.strokeRect(boxCenterX - 12, boxCenterY - 12, 24, 24);
    }
  }
}

// Trace the room outline for a given shape on the [m, w-m] x [m, h-m] box.
function roomPath(ctx, w, h, shape) {
  const m = 4;
  const x0 = m, y0 = m, x1 = w - m, y1 = h - m;
  ctx.beginPath();
  if (shape === "circle") {
    ctx.ellipse((x0 + x1) / 2, (y0 + y1) / 2, (x1 - x0) / 2, (y1 - y0) / 2, 0, 0, Math.PI * 2);
  } else if (shape === "trapezoid") {
    const inset = (x1 - x0) * 0.18;
    ctx.moveTo(x0 + inset, y0);
    ctx.lineTo(x1 - inset, y0);
    ctx.lineTo(x1, y1);
    ctx.lineTo(x0, y1);
    ctx.closePath();
  } else if (shape === "l_shape") {
    const cx = x0 + (x1 - x0) * 0.55;
    const cy = y0 + (y1 - y0) * 0.45;
    ctx.moveTo(x0, y0);
    ctx.lineTo(cx, y0);
    ctx.lineTo(cx, cy);
    ctx.lineTo(x1, cy);
    ctx.lineTo(x1, y1);
    ctx.lineTo(x0, y1);
    ctx.closePath();
  } else {
    ctx.rect(x0, y0, x1 - x0, y1 - y0);
  }
}

function drawRoomShape(ctx, w, h, shape) {
  roomPath(ctx, w, h, shape);
  ctx.fillStyle = "#fff";
  ctx.fill();
  ctx.strokeStyle = "#000";
  ctx.lineWidth = 3;
  ctx.stroke();
}

function draw() {
  nextTick(() => {
    const canvas = canvasEl.value;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    const w = canvas.width;
    const h = canvas.height;

    // Background
    ctx.fillStyle = "var(--color-surface)";
    ctx.fillRect(0, 0, w, h);

    // Grid lines (20px spacing, light gray)
    ctx.strokeStyle = "#ddd";
    ctx.lineWidth = 0.5;
    for (let x = 0; x < w; x += 20) {
      ctx.beginPath();
      ctx.moveTo(x, 0);
      ctx.lineTo(x, h);
      ctx.stroke();
    }
    for (let y = 0; y < h; y += 20) {
      ctx.beginPath();
      ctx.moveTo(0, y);
      ctx.lineTo(w, y);
      ctx.stroke();
    }

    // Room outline — shape depends on the configured space.shape
    drawRoomShape(ctx, w, h, space.value?.shape || "rect");

    // Room label
    ctx.fillStyle = "#000";
    ctx.font = "bold 14px Inter, sans-serif";
    ctx.fillText(space.value?.name || "Room", 12, 24);
    ctx.font = "11px Inter, sans-serif";
    const floorInfo = space.value?.floor ? `Floor ${space.value.floor}` : "";
    const capInfo = space.value?.capacity ? ` · Cap ${space.value.capacity}` : "";
    ctx.fillText(`${floorInfo}${capInfo}`, 12, 40);

    // Draw placed assets
    placedAssets.forEach((asset) => {
      const x = asset.x;
      const y = asset.y;
      const isSel = isSelected(asset.id);
      const color = categoryColor(asset.category);

      // Dashed selection highlight (2px dashed blue)
      if (isSel) {
        ctx.save();
        ctx.strokeStyle = "#2563EB";
        ctx.lineWidth = 2;
        ctx.setLineDash([6, 3]);
        ctx.strokeRect(x - 3, y - 3, 46, 50);
        ctx.setLineDash([]);
        ctx.restore();
      }

      // White box background
      ctx.fillStyle = "#fff";
      ctx.strokeStyle = "#000";
      ctx.lineWidth = 2;
      ctx.fillRect(x, y, 40, 40);
      ctx.strokeRect(x, y, 40, 40);

      // Draw icon
      drawAssetIcon(ctx, asset, x, y, color);

      // Notes indicator
      if (asset.notes && asset.notes.trim()) {
        ctx.fillStyle = "var(--color-brand)";
        ctx.beginPath();
        ctx.arc(x + 38, y + 2, 4, 0, Math.PI * 2);
        ctx.fill();
      }

      // Quantity badge
      if (asset.quantity && asset.quantity > 1) {
        ctx.fillStyle = "var(--color-brand)";
        ctx.font = "bold 12px Inter, sans-serif";
        ctx.fillText(String(asset.quantity), x + 33, y + 38);
      }

      // Label below box
      ctx.fillStyle = "#000";
      ctx.font = "9px Inter, sans-serif";
      const label = (asset.name || "").substring(0, 10);
      ctx.fillText(label, x, y + 53);
    });

    drawMarquee(ctx);
  });
}

// ── Save / Load / Clear ─────────────────────────────────────────────
async function saveLayout() {
  const layout = JSON.stringify(
    placedAssets.map((p) => ({
      assetId: p.assetId,
      name: p.name,
      category: p.category,
      x: p.x,
      y: p.y,
      notes: p.notes || "",
      quantity: p.quantity || 1,
    })),
  );
  await axios.put(`/api/spaces/${route.params.id}/layout`, { layout_json: layout });
  alert("Layout saved!");
}

function clearLayout() {
  placedAssets.splice(0, placedAssets.length);
  clearSelection();
  infoPopup.visible = false;
  contextMenu.visible = false;
  draw();
}

function exportPdf() {
  const canvas = canvasEl.value;
  if (!canvas) return;
  const dataUrl = canvas.toDataURL("image/png");
  const link = document.createElement("a");
  link.download = `floor-plan-${space.value?.name || "room"}.png`;
  link.href = dataUrl;
  link.click();
}

// ── Lifecycle ───────────────────────────────────────────────────────
onMounted(async () => {
  await spaceStore.fetchAll();
  await assetStore.fetchAll();
  const sp = space.value;
  nextId = Date.now();
  if (sp?.layout_json && sp.layout_json !== "{}") {
    try {
      const items = JSON.parse(sp.layout_json);
      items.forEach((item) => {
        placedAssets.push({
          id: genId(),
          assetId: item.assetId,
          name: item.name,
          category: item.category,
          x: item.x || 10,
          y: item.y || 10,
          notes: item.notes || item.condition || "",
          quantity: item.quantity || 1,
        });
      });
    } catch (e) {
      // ignore parse errors
    }
  }
  draw();
  mountSelection();
});

onUnmounted(() => {
  if (animFrame) cancelAnimationFrame(animFrame);
  unmountSelection();
});
</script>

<style scoped>
/* ── Layout ──────────────────────────────────────────────── */
.floor-grid {
  display: grid;
  grid-template-columns: 240px 1fr;
  gap: 20px;
  margin-bottom: 20px;
}

/* ── Neo-brutalist card ─────────────────────────────────── */
.card {
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 16px;
}

/* ── Buttons ─────────────────────────────────────────────── */
.btn-primary {
  background: var(--color-brand);
  color: #fff;
  border: 1px solid var(--color-header);
  box-shadow: 3px 3px 0 var(--color-brand);
  padding: 8px 20px;
  font-family: Inter, sans-serif;
  font-weight: 700;
  font-size: 13px;
  cursor: pointer;
}
.btn-primary:hover {
  transform: translate(1px, 1px);
  box-shadow: 2px 2px 0 var(--color-brand);
}
.btn-primary:active {
  transform: translate(2px, 2px);
  box-shadow: 1px 1px 0 #000;
}
.btn-ghost {
  background: var(--color-surface);
  color: var(--color-text);
  border: 1px solid var(--color-header);
  box-shadow: 3px 3px 0 var(--color-brand);
  padding: 8px 20px;
  font-family: Inter, sans-serif;
  font-weight: 600;
  font-size: 13px;
  cursor: pointer;
}
.btn-ghost:hover {
  background: var(--color-surface);
}
.btn-ghost:active {
  transform: translate(2px, 2px);
  box-shadow: 1px 1px 0 #000;
}
.btn-sm {
  padding: 5px 14px;
  font-size: 12px;
}

/* ── Sidebar ─────────────────────────────────────────────── */
.asset-sidebar h3 {
  font-size: 14px;
  font-weight: 800;
  margin: 0 0 8px;
}

.search-input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--color-header);
  font-family: Inter, sans-serif;
  font-size: 12px;
  margin-bottom: 8px;
  box-sizing: border-box;
  outline: none;
}
.search-input:focus {
  border-color: var(--color-brand);
}

.sidebar-group {
  margin-bottom: 2px;
}
.sidebar-group-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 6px;
  background: var(--color-surface);
  border: 1px solid #ccc;
  cursor: pointer;
  user-select: none;
  font-size: 12px;
}
.sidebar-group-header:hover {
  background: var(--color-brand-dim);
}
.group-arrow {
  font-size: 10px;
  width: 14px;
  display: inline-block;
  color: #666;
}
.group-count {
  margin-left: auto;
  font-size: 10px;
  color: var(--color-muted);
  background: #ddd;
  padding: 1px 6px;
  border-radius: 8px;
}
.sidebar-group-body {
  border: 1px solid #ccc;
  border-top: none;
}

.asset-drag-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-bottom: 1px solid #eee;
  cursor: grab;
  background: var(--color-surface);
  font-size: 12px;
  transition: background 0.15s;
}
.asset-drag-item:last-child {
  border-bottom: none;
}
.asset-drag-item:hover {
  background: var(--color-brand-dim);
}
.asset-drag-item:active {
  cursor: grabbing;
}
.asset-drag-item.out-of-stock {
  opacity: 0.4;
  cursor: not-allowed;
  pointer-events: none;
}
.asset-icon {
  font-size: 18px;
}
.asset-info {
  flex: 1;
  min-width: 0;
}
.asset-info strong {
  display: block;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.asset-count {
  font-size: 10px;
  margin-top: 2px;
}

/* Badges */
.badge-green {
  color: #166534;
  background: #dcfce7;
  padding: 1px 6px;
  font-weight: 700;
  font-size: 9px;
}
.badge-orange {
  color: #9a3412;
  background: #ffedd5;
  padding: 1px 6px;
  font-weight: 700;
  font-size: 9px;
}
.badge-red {
  color: #991b1b;
  background: #fee2e2;
  padding: 1px 6px;
  font-weight: 700;
  font-size: 9px;
}
.badge-gray {
  color: #555;
  background: #e5e5e5;
  padding: 1px 6px;
  font-weight: 700;
  font-size: 9px;
}

.shake {
  animation: shake 0.3s ease;
  border-color: #ff3b3b !important;
}
@keyframes shake {
  0%,
  100% {
    transform: translateX(0);
  }
  25% {
    transform: translateX(-4px);
  }
  75% {
    transform: translateX(4px);
  }
}

/* ── Canvas ──────────────────────────────────────────────── */
.canvas-wrapper {
  padding: 0;
  overflow: hidden;
}
.canvas-wrapper canvas {
  display: block;
  cursor: crosshair;
}

/* ── Context menu ────────────────────────────────────────── */
.context-menu {
  position: fixed;
  z-index: 300;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  min-width: 140px;
  font-family: Inter, sans-serif;
}
.context-item {
  padding: 8px 14px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  border-bottom: 1px solid #eee;
}
.context-item:last-child {
  border-bottom: none;
}
.context-item:hover {
  background: var(--color-brand-dim);
}

/* ── Info popup ──────────────────────────────────────────── */
.asset-popup {
  position: fixed;
  z-index: 200;
  width: 220px;
  background: var(--color-surface);
  border: 1px solid var(--color-header);
  box-shadow: 4px 4px 0 var(--color-brand);
  padding: 14px;
  font-size: 12px;
  font-family: Inter, sans-serif;
}
.popup-header {
  font-weight: 800;
  font-size: 13px;
  margin-bottom: 10px;
  border-bottom: 1px solid var(--color-header);
  padding-bottom: 6px;
}
.popup-body {
  margin-bottom: 10px;
}
.popup-row {
  margin-bottom: 4px;
}
.popup-label {
  font-weight: 700;
  color: #555;
}
.form-group {
  margin-top: 8px;
}
.form-group label {
  display: block;
  font-weight: 700;
  margin-bottom: 3px;
  font-size: 11px;
}
.field-input {
  width: 100%;
  padding: 6px 8px;
  border: 1px solid var(--color-header);
  font-family: Inter, sans-serif;
  font-size: 12px;
  box-sizing: border-box;
  outline: none;
  resize: vertical;
}
.field-input:focus {
  border-color: var(--color-brand);
}

.shortcuts-hint,
.paste-msg {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.4;
}

/* ── Bottom bar ──────────────────────────────────────────── */
.bottom-bar {
  display: flex;
  align-items: center;
  padding: 16px 24px;
  font-size: 13px;
  gap: 16px;
  flex-wrap: wrap;
}

/* ── Page header ─────────────────────────────────────────── */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-header h2 {
  font-size: 20px;
  font-weight: 800;
  margin: 0;
}
</style>
