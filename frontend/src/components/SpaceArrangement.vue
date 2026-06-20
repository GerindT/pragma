<template>
  <div class="arrangement" :class="{ compact }">
    <canvas ref="canvasEl" :width="width" :height="height"></canvas>
    <p v-if="!hasItems && !compact" class="empty">No arrangement configured for this space yet.</p>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch, nextTick } from "vue";

const props = defineProps({
  layoutJson: { type: String, default: "" },
  shape: { type: String, default: "rect" },
  name: { type: String, default: "Room" },
  width: { type: Number, default: 520 },
  height: { type: Number, default: 340 },
  compact: { type: Boolean, default: false },
});

const canvasEl = ref(null);

const items = computed(() => {
  if (!props.layoutJson || props.layoutJson === "{}") return [];
  try {
    const v = JSON.parse(props.layoutJson);
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
});
const hasItems = computed(() => items.value.length > 0);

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
  return CATEGORY_COLORS[(cat || "").toLowerCase()] || "#888888";
}

// Source canvas is 800x500 (matches the manager editor); scale to props size.
const SRC_W = 800;
const SRC_H = 500;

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

function draw() {
  nextTick(() => {
    const canvas = canvasEl.value;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    const w = canvas.width;
    const h = canvas.height;
    ctx.clearRect(0, 0, w, h);

    // Light grid background
    ctx.fillStyle = "#faf7f1";
    ctx.fillRect(0, 0, w, h);

    // Room outline (scaled-independent; uses the display size)
    roomPath(ctx, w, h, props.shape || "rect");
    ctx.fillStyle = "#fff";
    ctx.fill();
    ctx.strokeStyle = "#000";
    ctx.lineWidth = 2.5;
    ctx.stroke();

    ctx.save();
    roomPath(ctx, w, h, props.shape || "rect");
    ctx.clip();

    const sx = w / SRC_W;
    const sy = h / SRC_H;

    items.value.forEach((it) => {
      const x = (it.x || 0) * sx;
      const y = (it.y || 0) * sy;
      const bw = 36 * sx;
      const bh = 36 * sy;
      ctx.fillStyle = "#fff";
      ctx.strokeStyle = "#000";
      ctx.lineWidth = 1.5;
      ctx.fillRect(x, y, bw, bh);
      ctx.strokeRect(x, y, bw, bh);
      ctx.fillStyle = categoryColor(it.category);
      ctx.fillRect(x + bw * 0.2, y + bh * 0.2, bw * 0.6, bh * 0.6);
      ctx.strokeRect(x + bw * 0.2, y + bh * 0.2, bw * 0.6, bh * 0.6);
      if (!props.compact && it.name) {
        ctx.fillStyle = "#000";
        ctx.font = `bold ${Math.max(8, Math.round(9 * sy))}px Inter, sans-serif`;
        const label = it.name.length > 10 ? it.name.slice(0, 9) + "…" : it.name;
        ctx.fillText(label, x + 2, y + bh - 4);
      }
      if (it.quantity && it.quantity > 1) {
        ctx.fillStyle = "#ff6b35";
        ctx.font = `bold ${Math.round(11 * sy)}px Inter, sans-serif`;
        ctx.fillText(String(it.quantity), x + bw - 8, y + 12);
      }
    });
    ctx.restore();

    if (!props.compact) {
      ctx.fillStyle = "#000";
      ctx.font = "bold 13px Inter, sans-serif";
      ctx.fillText(props.name || "Room", 12, 22);
    }
  });
}

onMounted(draw);
watch(() => [props.layoutJson, props.shape, props.width, props.height, props.compact], draw);
</script>

<style scoped>
.arrangement {
  position: relative;
}
.arrangement canvas {
  display: block;
  max-width: 100%;
  border: 2px solid #000;
  background: #fff;
}
.arrangement.compact canvas {
  border: none;
  width: 100%;
  height: auto;
}
.empty {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  color: #888;
  text-align: center;
  padding: 20px;
}
</style>
