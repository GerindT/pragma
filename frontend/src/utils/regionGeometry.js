/** Normalized floor-plan region geometry (coordinates 0..1). */

export function round(n) {
  return Math.round(n * 10000) / 10000;
}

export function clamp01(n) {
  return Math.min(1, Math.max(0, n));
}

/** Parse region_json into a working region object. */
export function parseRegion(regionJson) {
  if (!regionJson) return null;
  try {
    const r = JSON.parse(regionJson);
    if (r.shape === "polygon" && Array.isArray(r.points) && r.points.length >= 3) {
      return {
        shape: "polygon",
        points: r.points.map(([x, y]) => [clamp01(x), clamp01(y)]),
      };
    }
    if (typeof r.x === "number" && typeof r.w === "number") {
      return {
        shape: "rect",
        x: r.x,
        y: r.y,
        w: r.w,
        h: r.h,
        rotation: typeof r.rotation === "number" ? r.rotation : 0,
      };
    }
  } catch {
    /* ignore */
  }
  return null;
}

/** Serialize a region object back to JSON string. */
export function serializeRegion(region) {
  if (!region) return "";
  if (region.shape === "polygon") {
    return JSON.stringify({
      shape: "polygon",
      points: region.points.map(([x, y]) => [round(x), round(y)]),
    });
  }
  const payload = {
    shape: "rect",
    x: round(region.x),
    y: round(region.y),
    w: round(region.w),
    h: round(region.h),
  };
  if (region.rotation) payload.rotation = round(region.rotation);
  return JSON.stringify(payload);
}

/** Area-weighted centroid for a simple polygon (shoelace). Falls back to AABB center. */
export function polygonCentroid(points) {
  if (!points?.length) return [0.5, 0.5];
  let area = 0;
  let cx = 0;
  let cy = 0;
  for (let i = 0, j = points.length - 1; i < points.length; j = i++) {
    const [x0, y0] = points[j];
    const [x1, y1] = points[i];
    const cross = x0 * y1 - x1 * y0;
    area += cross;
    cx += (x0 + x1) * cross;
    cy += (y0 + y1) * cross;
  }
  area *= 0.5;
  if (Math.abs(area) < 1e-10) {
    const xs = points.map((p) => p[0]);
    const ys = points.map((p) => p[1]);
    return [(Math.min(...xs) + Math.max(...xs)) / 2, (Math.min(...ys) + Math.max(...ys)) / 2];
  }
  return [cx / (6 * area), cy / (6 * area)];
}

export function regionCenter(region) {
  if (!region) return [0.5, 0.5];
  if (region.shape === "polygon") return polygonCentroid(region.points);
  return [region.x + region.w / 2, region.y + region.h / 2];
}

/** Midpoint of each edge: [[x, y, edgeIndex], ...]. */
export function edgeMidpoints(region) {
  const pts = region.shape === "polygon" ? region.points : rectCorners(region);
  return pts.map(([x1, y1], i) => {
    const [x2, y2] = pts[(i + 1) % pts.length];
    return [(x1 + x2) / 2, (y1 + y2) / 2, i];
  });
}

/** Move both vertices of an edge by (dx, dy). */
export function moveEdge(region, edgeIndex, dx, dy) {
  if (region.shape !== "polygon") return region;
  const pts = region.points.map(([x, y]) => [x, y]);
  const i = edgeIndex;
  const j = (edgeIndex + 1) % pts.length;
  pts[i] = [clamp01(pts[i][0] + dx), clamp01(pts[i][1] + dy)];
  pts[j] = [clamp01(pts[j][0] + dx), clamp01(pts[j][1] + dy)];
  return { shape: "polygon", points: pts };
}

export function regionBBox(region) {
  if (!region) return null;
  if (region.shape === "polygon") {
    const xs = region.points.map((p) => p[0]);
    const ys = region.points.map((p) => p[1]);
    const minX = Math.min(...xs);
    const minY = Math.min(...ys);
    return { x: minX, y: minY, w: Math.max(...xs) - minX, h: Math.max(...ys) - minY };
  }
  const corners = rectCorners(region);
  const xs = corners.map((p) => p[0]);
  const ys = corners.map((p) => p[1]);
  const minX = Math.min(...xs);
  const minY = Math.min(...ys);
  return { x: minX, y: minY, w: Math.max(...xs) - minX, h: Math.max(...ys) - minY };
}

export function rotatePoint(x, y, cx, cy, rad) {
  const dx = x - cx;
  const dy = y - cy;
  const cos = Math.cos(rad);
  const sin = Math.sin(rad);
  return [cx + dx * cos - dy * sin, cy + dx * sin + dy * cos];
}

export function rectCorners(region) {
  const { x, y, w, h, rotation = 0 } = region;
  const corners = [
    [x, y],
    [x + w, y],
    [x + w, y + h],
    [x, y + h],
  ];
  if (!rotation) return corners;
  const [cx, cy] = regionCenter(region);
  const rad = (rotation * Math.PI) / 180;
  return corners.map(([px, py]) => rotatePoint(px, py, cx, cy, rad));
}

export function pointsToSvg(points) {
  return points.map(([x, y]) => `${x},${y}`).join(" ");
}

export function rectToPolygon(region) {
  return { shape: "polygon", points: rectCorners(region) };
}

export function translateRegion(region, dx, dy) {
  if (region.shape === "polygon") {
    return {
      shape: "polygon",
      points: region.points.map(([x, y]) => [clamp01(x + dx), clamp01(y + dy)]),
    };
  }
  const bb = regionBBox(region);
  let nx = region.x + dx;
  let ny = region.y + dy;
  if (bb) {
    nx = Math.min(1 - bb.w, Math.max(0, nx));
    ny = Math.min(1 - bb.h, Math.max(0, ny));
  }
  return { ...region, x: nx, y: ny };
}

export function pointInPolygon(px, py, points) {
  let inside = false;
  for (let i = 0, j = points.length - 1; i < points.length; j = i++) {
    const [xi, yi] = points[i];
    const [xj, yj] = points[j];
    const intersect = yi > py !== yj > py && px < ((xj - xi) * (py - yi)) / (yj - yi) + xi;
    if (intersect) inside = !inside;
  }
  return inside;
}

export function hitTestRegion(region, px, py) {
  if (!region) return false;
  if (region.shape === "polygon") return pointInPolygon(px, py, region.points);
  const [cx, cy] = regionCenter(region);
  const rad = (-(region.rotation || 0) * Math.PI) / 180;
  const [lx, ly] = rotatePoint(px, py, cx, cy, rad);
  return lx >= region.x && lx <= region.x + region.w && ly >= region.y && ly <= region.y + region.h;
}

/** Distance from point to line segment (normalized coords). */
export function distToSegment(px, py, x1, y1, x2, y2) {
  const dx = x2 - x1;
  const dy = y2 - y1;
  const lenSq = dx * dx + dy * dy;
  if (lenSq === 0) return Math.hypot(px - x1, py - y1);
  let t = ((px - x1) * dx + (py - y1) * dy) / lenSq;
  t = Math.max(0, Math.min(1, t));
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy));
}

export function nearestEdgeIndex(region, px, py, threshold = 0.02) {
  const pts = region.shape === "polygon" ? region.points : rectCorners(region);
  let best = -1;
  let bestDist = threshold;
  for (let i = 0; i < pts.length; i++) {
    const [x1, y1] = pts[i];
    const [x2, y2] = pts[(i + 1) % pts.length];
    const d = distToSegment(px, py, x1, y1, x2, y2);
    if (d < bestDist) {
      bestDist = d;
      best = i;
    }
  }
  return best;
}

export function insertVertex(region, edgeIndex, px, py) {
  const pts = [...region.points];
  pts.splice(edgeIndex + 1, 0, [clamp01(px), clamp01(py)]);
  return { shape: "polygon", points: pts };
}

export function removeVertex(region, index) {
  if (region.points.length <= 3) return region;
  const pts = region.points.filter((_, i) => i !== index);
  return { shape: "polygon", points: pts };
}

export function angleDeg(cx, cy, px, py) {
  return (Math.atan2(py - cy, px - cx) * 180) / Math.PI;
}

/** Font size in SVG user units (viewBox 0..1) scaled to region size. */
export function labelFontSize(region) {
  const bb = regionBBox(region);
  if (!bb) return 0.008;
  const minDim = Math.min(bb.w, bb.h);
  return Math.min(0.011, Math.max(0.0055, minDim * 0.14));
}

/** Short label for tight regions on the plan. */
export function labelDisplayName(name, region) {
  if (!name) return "";
  const bb = regionBBox(region);
  const minDim = bb ? Math.min(bb.w, bb.h) : 0.1;
  const maxLen = minDim < 0.05 ? 3 : minDim < 0.08 ? 5 : 10;
  if (name.length <= maxLen) return name;
  return `${name.slice(0, Math.max(1, maxLen - 1))}…`;
}
