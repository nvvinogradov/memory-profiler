/* exported utility functions for Memory Profiler GUI */

var NO_DATA_TEXT = "\u041d\u0435\u0442 \u0434\u0430\u043d\u043d\u044b\u0445 \u0434\u043b\u044f \u043e\u0442\u043e\u0431\u0440\u0430\u0436\u0435\u043d\u0438\u044f";
var DEFAULT_ANALYZE_PATH_PLACEHOLDER = "\u041f\u0443\u0442\u044c \u043a \u043b\u043e\u0433\u0443 \u0438\u043b\u0438 profiler config";

var ERROR_LABELS = {
  invalid_lines: "\u041d\u0435\u043a\u043e\u0440\u0440\u0435\u043a\u0442\u043d\u044b\u0435 \u0441\u0442\u0440\u043e\u043a\u0438",
  free_null: "\u041e\u0441\u0432\u043e\u0431\u043e\u0436\u0434\u0435\u043d\u0438\u0435 null-\u0443\u043a\u0430\u0437\u0430\u0442\u0435\u043b\u044f",
  free_oob: "\u041e\u0441\u0432\u043e\u0431\u043e\u0436\u0434\u0435\u043d\u0438\u0435 \u0432\u043d\u0435 \u0434\u0438\u0430\u043f\u0430\u0437\u043e\u043d\u0430",
  free_size_unknown: "\u041d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u043e\u043f\u0440\u0435\u0434\u0435\u043b\u0438\u0442\u044c \u0440\u0430\u0437\u043c\u0435\u0440 \u043f\u0440\u0438 free",
  double_free: "\u041f\u043e\u0432\u0442\u043e\u0440\u043d\u043e\u0435 \u043e\u0441\u0432\u043e\u0431\u043e\u0436\u0434\u0435\u043d\u0438\u0435 (double free)",
  free_no_alloc: "\u041e\u0441\u0432\u043e\u0431\u043e\u0436\u0434\u0435\u043d\u0438\u0435 \u0431\u0435\u0437 malloc",
  malloc_null: "malloc \u0432\u0435\u0440\u043d\u0443\u043b null-\u0443\u043a\u0430\u0437\u0430\u0442\u0435\u043b\u044c",
  double_malloc: "\u041f\u043e\u0432\u0442\u043e\u0440\u043d\u043e\u0435 \u0432\u044b\u0434\u0435\u043b\u0435\u043d\u0438\u0435 (double malloc)",
};

function getErrorLabel(key) {
  return ERROR_LABELS[key] || key;
}

function getInputValue(inputNode) {
  if (!inputNode || typeof inputNode.value !== "string") return "";
  return inputNode.value.trim();
}

function toHexAddress(value) {
  return "0x" + value.toString(16).toUpperCase();
}

function formatBytes(size) {
  if (!size || size <= 0) return "0 B";
  var units = ["B", "KB", "MB", "GB"];
  var unitIdx = 0;
  var val = size;
  while (val >= 1024 && unitIdx < units.length - 1) {
    val /= 1024;
    unitIdx++;
  }
  return val.toFixed(unitIdx === 0 ? 0 : 2) + " " + units[unitIdx];
}

function formatTimestampMs(value) {
  var totalMs = Number(value);
  if (!Number.isFinite(totalMs)) return "-";
  var sign = totalMs < 0 ? "-" : "";
  var safe = Math.max(0, Math.round(Math.abs(totalMs)));
  var hours = Math.floor(safe / 3600000);
  var minutes = Math.floor((safe % 3600000) / 60000);
  var seconds = Math.floor((safe % 60000) / 1000);
  var millis = safe % 1000;
  return sign +
    String(hours).padStart(2, "0") + ":" +
    String(minutes).padStart(2, "0") + ":" +
    String(seconds).padStart(2, "0") + "." +
    String(millis).padStart(3, "0");
}

function formatPercent(value) {
  if (!Number.isFinite(value)) return "-";
  return value.toFixed(1) + "%";
}

function formatAxisNumber(value) {
  if (!Number.isFinite(value)) return "-";
  if (Math.abs(value) >= 1000) return Math.round(value).toLocaleString("ru-RU");
  if (Number.isInteger(value)) return String(value);
  return value.toFixed(2);
}

function calculateNiceYAxis(maxValue) {
  if (!Number.isFinite(maxValue) || maxValue <= 0) return { max: 1, step: 1 };
  var rawStep = maxValue / 4;
  var magnitudePow = Math.floor(Math.log10(rawStep));
  var magnitude = Math.pow(10, magnitudePow);
  var normalized = rawStep / magnitude;
  var multipliers = [1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10];
  var multiplier = multipliers.find(function(v) { return normalized <= v; }) || 10;
  var step = Number((multiplier * magnitude).toPrecision(12));
  var max = Number((step * 4).toPrecision(12));
  if (max <= 0) return { max: 4, step: 1 };
  return { max: max, step: step };
}

function getNiceNumber(value) {
  if (!Number.isFinite(value) || value <= 0) return 1;
  var exponent = Math.floor(Math.log10(value));
  var fraction = value / Math.pow(10, exponent);
  var niceFraction = 1;
  if (fraction <= 1) niceFraction = 1;
  else if (fraction <= 2) niceFraction = 2;
  else if (fraction <= 5) niceFraction = 5;
  else niceFraction = 10;
  return niceFraction * Math.pow(10, exponent);
}

function getTickValues(minValue, maxValue, desiredCount, options) {
  desiredCount = desiredCount || 5;
  options = options || {};
  if (!Number.isFinite(minValue) || !Number.isFinite(maxValue)) return [];
  var integerOnly = Boolean(options.integerOnly);
  if (maxValue <= minValue) {
    return [integerOnly ? Math.round(minValue) : minValue];
  }
  var safeCount = Math.max(2, Math.min(12, desiredCount));
  var range = maxValue - minValue;
  var targetStep = range / (safeCount - 1);
  var step = getNiceNumber(targetStep);
  if (integerOnly) step = Math.max(1, Math.ceil(step));
  var start = Math.ceil(minValue / step) * step;
  var end = Math.floor(maxValue / step) * step;
  var ticks = [];
  if (start <= end) {
    for (var tick = start; tick <= end + step * 0.5; tick += step) {
      ticks.push(integerOnly ? Math.round(tick) : tick);
    }
  }
  if (ticks.length < 2) {
    if (integerOnly) {
      var left = Math.floor(minValue);
      var right = Math.max(left + 1, Math.ceil(maxValue));
      return [left, right];
    }
    return [minValue, maxValue];
  }
  return Array.from(new Set(ticks));
}

function getNiceTimeTickStep(spanMs, desiredCount) {
  desiredCount = desiredCount || 7;
  if (!Number.isFinite(spanMs) || spanMs <= 0) return 1000;
  var safeCount = Math.max(3, Math.min(12, desiredCount));
  var targetStep = spanMs / (safeCount - 1);
  var candidates = [
    1000, 2000, 5000, 10000, 15000, 20000, 30000,
    60000, 120000, 300000, 600000, 900000, 1200000, 1800000,
    3600000, 7200000, 10800000, 21600000, 43200000,
  ];
  for (var i = 0; i < candidates.length; i++) {
    if (candidates[i] >= targetStep) return candidates[i];
  }
  return candidates[candidates.length - 1];
}

function getTimeTickValues(minValue, maxValue, desiredCount) {
  desiredCount = desiredCount || 7;
  if (!Number.isFinite(minValue) || !Number.isFinite(maxValue)) {
    return { ticks: [], stepMs: 1000 };
  }
  if (maxValue <= minValue) {
    return { ticks: [minValue], stepMs: 1000 };
  }
  var stepMs = getNiceTimeTickStep(maxValue - minValue, desiredCount);
  var firstTick = Math.ceil(minValue / stepMs) * stepMs;
  var lastTick = Math.floor(maxValue / stepMs) * stepMs;
  var ticks = [];
  if (firstTick <= lastTick) {
    for (var tick = firstTick; tick <= lastTick; tick += stepMs) {
      ticks.push(tick);
    }
  }
  if (ticks.length < 2) {
    return { ticks: [minValue, maxValue], stepMs: maxValue - minValue };
  }
  return { ticks: ticks, stepMs: stepMs };
}

function formatTimeAxisLabel(value, stepMs) {
  stepMs = stepMs || 1000;
  var rounded = Math.round(Number(value));
  if (!Number.isFinite(rounded)) return "-";
  if (!Number.isFinite(stepMs) || stepMs < 1000) return formatTimestampMs(rounded);
  var total = Math.max(0, rounded);
  var hours = Math.floor(total / 3600000);
  var minutes = Math.floor((total % 3600000) / 60000);
  var seconds = Math.floor((total % 60000) / 1000);
  return String(hours).padStart(2, "0") + ":" +
    String(minutes).padStart(2, "0") + ":" +
    String(seconds).padStart(2, "0");
}
