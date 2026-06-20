<template>
  <svg class="plan-region-svg" viewBox="0 0 1 1" preserveAspectRatio="none">
    <g v-for="s in spaces" :key="s.id">
      <polygon
        v-if="regionOf(s)?.shape === 'polygon'"
        :points="svgPoints(regionOf(s).points)"
        class="plan-region-hit"
        @click="$emit('select', s)"
      />
      <rect
        v-else-if="regionOf(s)"
        :x="regionOf(s).x"
        :y="regionOf(s).y"
        :width="regionOf(s).w"
        :height="regionOf(s).h"
        :transform="rectTransform(regionOf(s))"
        class="plan-region-hit"
        @click="$emit('select', s)"
      />
      <text
        v-if="regionOf(s)"
        :x="regionCenter(regionOf(s))[0]"
        :y="regionCenter(regionOf(s))[1]"
        :font-size="labelFontSize(regionOf(s))"
        text-anchor="middle"
        dominant-baseline="middle"
        class="plan-region-label"
        pointer-events="none"
      >{{ labelDisplayName(s.name, regionOf(s)) }}</text>
    </g>
  </svg>
</template>

<script setup>
import { parseRegion, regionCenter, pointsToSvg, rotatePoint, labelFontSize, labelDisplayName } from "../utils/regionGeometry";

defineProps({
  spaces: { type: Array, default: () => [] },
});

defineEmits(["select"]);

function regionOf(s) {
  return parseRegion(s.region_json);
}

function svgPoints(points) {
  return pointsToSvg(points);
}

function rectTransform(region) {
  if (!region.rotation) return "";
  const [cx, cy] = regionCenter(region);
  return `rotate(${region.rotation} ${cx} ${cy})`;
}
</script>

<style scoped>
.plan-region-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}
.plan-region-hit {
  fill: rgba(255, 107, 53, 0.22);
  stroke: #ff6b35;
  stroke-width: 0.004;
  vector-effect: non-scaling-stroke;
  cursor: pointer;
  transition: fill 0.12s;
}
.plan-region-hit:hover {
  fill: rgba(255, 107, 53, 0.45);
}
.plan-region-label {
  font-weight: 600;
  fill: rgba(13, 13, 13, 0.88);
  pointer-events: none;
}
</style>
