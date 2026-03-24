/* reusable canvas/chart utilities for Memory Profiler GUI */

function resizeHiDPICanvas(targetCanvas, targetCtx, metrics) {
  var rect = targetCanvas.getBoundingClientRect();
  var rawW = rect.width || targetCanvas.clientWidth || 0;
  var rawH = rect.height || targetCanvas.clientHeight || 0;
  if (!rawW || !rawH) return;
  var cssW = Math.max(1, Math.round(rawW));
  var cssH = Math.max(1, Math.round(rawH));
  var dpr = window.devicePixelRatio || 1;
  if (metrics.cssW === cssW && metrics.cssH === cssH && metrics.dpr === dpr) return;
  metrics.cssW = cssW;
  metrics.cssH = cssH;
  metrics.dpr = dpr;
  targetCanvas.width = Math.round(cssW * dpr);
  targetCanvas.height = Math.round(cssH * dpr);
  targetCtx.setTransform(dpr, 0, 0, dpr, 0, 0);
}

function resolveTagX(marker, axisMode) {
  if (!marker) return null;
  return axisMode === "step" ? Number(marker.step) : Number(marker.timestamp);
}

function drawTagMarkersOnGraph(targetCtx, markers, axisMode, bounds, minX, maxX, xToCanvas, topPadding) {
  if (!Array.isArray(markers) || markers.length === 0) return;
  topPadding = topPadding || 18;
  var top = bounds.y;
  var bottom = bounds.y + bounds.height;
  var right = bounds.x + bounds.width;
  var labelTop = top + Math.max(18, topPadding);
  targetCtx.save();
  targetCtx.beginPath();
  targetCtx.rect(bounds.x, bounds.y, bounds.width, bounds.height);
  targetCtx.clip();
  targetCtx.lineWidth = 1;
  targetCtx.font = "11px 'Segoe UI', Arial, sans-serif";
  markers.forEach(function(marker) {
    var xValue = resolveTagX(marker, axisMode);
    if (!Number.isFinite(xValue) || xValue < minX || xValue > maxX) return;
    var x = xToCanvas(xValue);
    targetCtx.strokeStyle = "rgba(220, 38, 38, 0.85)";
    targetCtx.beginPath();
    targetCtx.moveTo(x, top);
    targetCtx.lineTo(x, bottom);
    targetCtx.stroke();
    var label = String(marker.text || "TAG");
    targetCtx.fillStyle = "rgba(153, 27, 27, 0.95)";
    targetCtx.textAlign = "left";
    targetCtx.textBaseline = "top";
    targetCtx.save();
    targetCtx.translate(Math.min(right - 4, x + 4), bottom - Math.max(6, labelTop - top));
    targetCtx.rotate(-Math.PI / 2);
    targetCtx.fillText(label, 0, 0);
    targetCtx.restore();
  });
  targetCtx.restore();
}

function drawGraphBackground(ctx, bounds) {
  ctx.fillStyle = "#f8fafc";
  ctx.fillRect(bounds.x, bounds.y, bounds.width, bounds.height);
  ctx.strokeStyle = "#d1d5db";
  ctx.strokeRect(bounds.x, bounds.y, bounds.width, bounds.height);
}

function drawEmptyGraph(ctx, bounds, text) {
  drawGraphBackground(ctx, bounds);
  ctx.font = "12px 'Segoe UI', Arial, sans-serif";
  ctx.fillStyle = "#374151";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(text || NO_DATA_TEXT, bounds.x + bounds.width / 2, bounds.y + bounds.height / 2);
  ctx.textAlign = "left";
  ctx.textBaseline = "alphabetic";
}

function drawYGridLines(ctx, bounds, minY, maxY, yStep) {
  ctx.strokeStyle = "#e5e7eb";
  for (var i = 0; i <= 4; i++) {
    var tick = i * yStep;
    var y = bounds.y + bounds.height - ((tick - minY) / (maxY - minY)) * bounds.height;
    ctx.beginPath();
    ctx.moveTo(bounds.x, y);
    ctx.lineTo(bounds.x + bounds.width, y);
    ctx.stroke();
    ctx.fillStyle = "#4b5563";
    ctx.textAlign = "left";
    var labelY = Math.max(bounds.y + 12, Math.min(bounds.y + bounds.height - 4, y + 4));
    ctx.fillText(formatAxisNumber(tick), bounds.x + 6, labelY);
  }
  ctx.textAlign = "left";
}

function drawXGridLines(ctx, bounds, minX, maxX, axisMode, xToCanvas) {
  var xTicks, timeTickStepMs = 1000;
  if (axisMode === "time") {
    var tt = getTimeTickValues(minX, maxX, 7);
    xTicks = tt.ticks;
    timeTickStepMs = tt.stepMs;
  } else {
    xTicks = getTickValues(minX, maxX, 7, { integerOnly: true });
  }
  ctx.strokeStyle = "#e5e7eb";
  xTicks.forEach(function(tick) {
    var x = xToCanvas(tick);
    ctx.beginPath();
    ctx.moveTo(x, bounds.y);
    ctx.lineTo(x, bounds.y + bounds.height);
    ctx.stroke();
    var label = axisMode === "time" ? formatTimeAxisLabel(tick, timeTickStepMs) : formatAxisNumber(tick);
    ctx.fillStyle = "#4b5563";
    var tw = ctx.measureText(label).width;
    var half = tw / 2;
    var lx = x;
    if (tw + 4 > bounds.width) {
      lx = bounds.x + bounds.width / 2;
    } else {
      lx = Math.max(bounds.x + 2 + half, Math.min(bounds.x + bounds.width - 2 - half, x));
    }
    ctx.textAlign = "center";
    ctx.fillText(label, lx, bounds.y + bounds.height - 6);
  });
  ctx.textAlign = "left";
}

function drawZoomSelection(ctx, bounds, startX, currentX) {
  var left = Math.max(bounds.x, Math.min(startX, currentX));
  var right = Math.min(bounds.x + bounds.width, Math.max(startX, currentX));
  if (right > left) {
    ctx.fillStyle = "rgba(37, 99, 235, 0.2)";
    ctx.fillRect(left, bounds.y, right - left, bounds.height);
    ctx.strokeStyle = "#2563eb";
    ctx.strokeRect(left, bounds.y, right - left, bounds.height);
  }
}

function drawGraphGrid(ctx, bounds, options) {
  drawGraphBackground(ctx, bounds);
  ctx.font = "12px 'Segoe UI', Arial, sans-serif";
  ctx.fillStyle = "#374151";
  if (options.title) {
    ctx.textAlign = "center";
    ctx.fillText(options.title, bounds.x + bounds.width / 2, bounds.y + 14);
    ctx.textAlign = "left";
  }
  drawYGridLines(ctx, bounds, options.minY, options.maxY, options.yStep);
  var xToCanvas = function(value) {
    return bounds.x + ((value - options.minX) / (options.maxX - options.minX)) * bounds.width;
  };
  var yToCanvas = function(value) {
    return bounds.y + bounds.height - ((value - options.minY) / (options.maxY - options.minY)) * bounds.height;
  };
  drawXGridLines(ctx, bounds, options.minX, options.maxX, options.axisMode, xToCanvas);
  if (options.tagMarkers) {
    drawTagMarkersOnGraph(ctx, options.tagMarkers, options.axisMode, bounds, options.minX, options.maxX, xToCanvas, 20);
  }
  return { xToCanvas: xToCanvas, yToCanvas: yToCanvas };
}
