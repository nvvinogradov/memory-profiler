var analyzePathInput = document.getElementById("analyzePath");
var browseBtn = document.getElementById("browseBtn");
var analyzeFileInput = document.getElementById("analyzeFile");
var analyzeBtn = document.getElementById("analyzeBtn");
var statsNode = document.getElementById("stats");
var stepRange = document.getElementById("stepRange");
var stepValue = document.getElementById("stepValue");
var playBtn = document.getElementById("playBtn");
var playPeriodInput = document.getElementById("playPeriod");
var sharedXAxisToggle = document.getElementById("sharedXAxisToggle");
var logFilterInput = document.getElementById("logFilter");
var logViewer = document.getElementById("logViewer");
var fileStatsNode = document.getElementById("fileStats");
var taskStatsNode = document.getElementById("taskStats");
var rangeLabel = document.getElementById("rangeLabel");
var hoverInfo = document.getElementById("hoverInfo");
var canvas = document.getElementById("fragmentationCanvas");
var ctx = canvas.getContext("2d");
var stackCanvas = document.getElementById("stackCanvas");
var stackCtx = stackCanvas.getContext("2d");
var stackHoverInfo = document.getElementById("stackHoverInfo");
var taskFilterButtons = document.getElementById("taskFilterButtons");
var taskGraphTabStack = document.getElementById("taskGraphTabStack");
var taskGraphTabLoad = document.getElementById("taskGraphTabLoad");
var tabFragmentation = document.getElementById("tabFragmentation");
var tabStack = document.getElementById("tabStack");
var tabLogErrors = document.getElementById("tabLogErrors");
var fileStatsPanel = document.getElementById("fileStatsPanel");
var taskStatsPanel = document.getElementById("taskStatsPanel");
var logErrorsStatsPanel = document.getElementById("logErrorsStatsPanel");
var logPanel = document.getElementById("logPanel");
var fragmentationPanel = document.getElementById("fragmentationPanel");
var stackPanel = document.getElementById("stackPanel");
var appTitle = document.getElementById("appTitle");
var appTitleTooltip = document.getElementById("appTitleTooltip");
var buildInfoTooltipText = "Loading build information...";

var fragCanvasMetrics = { cssW: 0, cssH: 0, dpr: 1 };
var stackCanvasMetrics = { cssW: 0, cssH: 0, dpr: 1 };

function fragW() { return fragCanvasMetrics.cssW || Math.round(canvas.getBoundingClientRect().width) || canvas.width; }
function fragH() { return fragCanvasMetrics.cssH || Math.round(canvas.getBoundingClientRect().height) || canvas.height; }
function stackW() { return stackCanvasMetrics.cssW || Math.round(stackCanvas.getBoundingClientRect().width) || stackCanvas.width; }
function stackH() { return stackCanvasMetrics.cssH || Math.round(stackCanvas.getBoundingClientRect().height) || stackCanvas.height; }

function resizeCanvasToDisplaySize(canvasNode) {
  if (!canvasNode) return;
  if (canvasNode === canvas) { resizeHiDPICanvas(canvas, ctx, fragCanvasMetrics); return; }
  if (canvasNode === stackCanvas) { resizeHiDPICanvas(stackCanvas, stackCtx, stackCanvasMetrics); return; }
  var rect = canvasNode.getBoundingClientRect();
  var nextWidth = Math.max(1, Math.round(rect.width || canvasNode.clientWidth || canvasNode.width || 1));
  var nextHeight = Math.max(1, Math.round(rect.height || canvasNode.clientHeight || canvasNode.height || 1));
  if (canvasNode.width !== nextWidth || canvasNode.height !== nextHeight) {
    canvasNode.width = nextWidth;
    canvasNode.height = nextHeight;
  }
}

var events = [];
var minAddress = 0;
var maxAddress = 0;
var currentStep = 0;
var currentAllocations = new Map();
var renderedBlocks = [];
var hoveredBlockIndex = -1;
var currentViewStart = 0;
var currentViewEnd = 0;
var logLines = [];
var highlightedLogLines = new Set();
var focusedLogLine = 0;
var suppressCanvasClickUntil = 0;
var counterSeries = [];
var tagMarkers = [];
var counterAxisMode = "time";
var fileStatsTimeline = [];
var selectedFileStatKey = "";
var taskEvents = [];
var taskStatsTimeline = [];
var selectedTaskName = "";
var currentMode = "fragmentation";
var taskGraphMode = "stack";
var taskAxisMode = "time";
var configuredLeftRange = 0;
var configuredRightRange = 0;
var hasConfiguredRange = false;
var counterViewMinX = null;
var counterViewMaxX = null;
var counterGraphScale = null;
var counterHitPoints = [];
var hoveredCounterPoint = -1;
var taskViewMinX = null;
var taskViewMaxX = null;
var taskGraphScale = null;
var taskHitPoints = [];
var hoveredTaskPoint = -1;
var isSelectingStackZoom = false;
var stackSelectionStartX = 0;
var stackSelectionCurrentX = 0;
var isPlaying = false;
var playTimer = null;
var droppedAnalyzeFile = null;
var isSelectingZoom = false;
var selectionStartX = 0;
var selectionCurrentX = 0;
var zoomSelectionTarget = "";

var BASE_X = 10;
var BAR_HEIGHT = 100;
var PADDING_X = 20;
var ZOOM_SELECTION_MIN_PX = 6;
var COUNTER_GRAPH_GAP = BASE_X;
var COUNTER_GRAPH_PADDING_BOTTOM = BASE_X;
var STACK_GRAPH_TOP_PADDING = BASE_X + 8;

function syncBuildInfoTooltip() {
  if (appTitleTooltip) appTitleTooltip.textContent = buildInfoTooltipText;
}

function showBuildInfoTooltip() {
  if (!appTitleTooltip) return;
  syncBuildInfoTooltip();
  appTitleTooltip.hidden = false;
}

function hideBuildInfoTooltip() {
  if (!appTitleTooltip) return;
  appTitleTooltip.hidden = true;
}

function formatBuildInfoTooltip(info) {
  if (!info || typeof info !== "object") return "Build information is unavailable.";
  return ["version: " + String(info.version || "unknown"), "commit: " + String(info.commit || "unknown"), "date: " + String(info.date || "unknown")].join("\n");
}

async function loadBuildInfoTooltip() {
  if (!appTitle) return;
  try {
    var response = await fetch("/api/version");
    if (!response.ok) throw new Error("status " + response.status);
    var payload = await response.json();
    buildInfoTooltipText = formatBuildInfoTooltip(payload);
    syncBuildInfoTooltip();
  } catch (error) {
    buildInfoTooltipText = "Build information is unavailable.";
    syncBuildInfoTooltip();
  }
}

function setSharedAxisMode(mode) {
  var nextMode = mode === "step" ? "step" : "time";
  counterAxisMode = nextMode;
  taskAxisMode = nextMode;
  if (sharedXAxisToggle) {
    sharedXAxisToggle.textContent = nextMode === "step" ? "\u0428\u0430\u0433" : "\u0412\u0440\u0435\u043c\u044f";
    sharedXAxisToggle.setAttribute("aria-label", "\u041e\u0441\u044c X: " + sharedXAxisToggle.textContent);
  }
}
setSharedAxisMode("time");

function buildErrorEntriesNode(entries) {
  var details = document.createElement("div");
  details.className = "error-lines";
  if (!Array.isArray(entries) || entries.length === 0) {
    var empty = document.createElement("div");
    empty.className = "error-lines-empty";
    empty.textContent = "\u0414\u043b\u044f \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u043e\u0433\u043e \u0442\u0438\u043f\u0430 \u043e\u0448\u0438\u0431\u043e\u043a \u0437\u0430\u043f\u0438\u0441\u0438 \u043e\u0442\u0441\u0443\u0442\u0441\u0442\u0432\u0443\u044e\u0442.";
    details.appendChild(empty);
    return details;
  }
  entries.forEach(function(entry) {
    var row = document.createElement("div");
    row.className = "error-line";
    var logLine = Number(entry && entry.logLine);
    var hasLogLine = Number.isInteger(logLine) && logLine > 0;
    var marker = document.createElement("span");
    marker.className = "error-line-marker";
    marker.textContent = hasLogLine ? "\u0421\u0442\u0440\u043e\u043a\u0430 " + logLine : "\u0421\u0442\u0440\u043e\u043a\u0430 ?";
    var message = document.createElement("code");
    message.className = "error-line-message";
    message.textContent = entry.message || "";
    if (hasLogLine) {
      row.classList.add("error-line-clickable");
      row.tabIndex = 0;
      row.title = "\u041f\u0435\u0440\u0435\u0439\u0442\u0438 \u043a \u0441\u0442\u0440\u043e\u043a\u0435 \u0432 \u043b\u043e\u0433\u0435";
      row.addEventListener("click", function() { scrollToLogLine(logLine); });
      row.addEventListener("keydown", function(e) {
        if (e.key !== "Enter" && e.key !== " ") return;
        e.preventDefault();
        scrollToLogLine(logLine);
      });
    }
    row.appendChild(marker);
    row.appendChild(message);
    details.appendChild(row);
  });
  return details;
}

function updateStats(errorStats, errorsByType) {
  statsNode.innerHTML = "";
  var preferredOrder = Object.keys(ERROR_LABELS);
  var statsKeys = Object.keys(errorStats);
  var orderedKnown = preferredOrder.filter(function(key) { return statsKeys.includes(key); });
  var orderedExtra = statsKeys.filter(function(key) { return !preferredOrder.includes(key); }).sort();
  var keys = orderedKnown.concat(orderedExtra);
  if (keys.length === 0) {
    var empty = document.createElement("div");
    empty.className = "item-empty";
    empty.textContent = "\u041d\u0435\u0442 \u0432\u043a\u043b\u044e\u0447\u0435\u043d\u043d\u044b\u0445 \u0442\u0438\u043f\u043e\u0432 \u043e\u0448\u0438\u0431\u043e\u043a \u0434\u043b\u044f \u043e\u0442\u043e\u0431\u0440\u0430\u0436\u0435\u043d\u0438\u044f.";
    statsNode.appendChild(empty);
    return;
  }
  var table = document.createElement("table");
  table.className = "file-stats-table error-stats-table";
  var thead = document.createElement("thead");
  var headRow = document.createElement("tr");
  ["\u0422\u0438\u043f", "\u041a\u043e\u043b-\u0432\u043e"].forEach(function(title) {
    var th = document.createElement("th");
    th.textContent = title;
    headRow.appendChild(th);
  });
  thead.appendChild(headRow);
  table.appendChild(thead);
  var tbody = document.createElement("tbody");
  var openedDetails = null;
  var openedRow = null;
  keys.forEach(function(key) {
    var row = document.createElement("tr");
    row.className = "file-stats-row file-stats-row-clickable";
    var label = document.createElement("td");
    label.className = "error-type-label";
    label.textContent = getErrorLabel(key);
    var count = document.createElement("td");
    count.className = "error-type-count";
    count.textContent = String(errorStats[key]);
    var det = buildErrorEntriesNode(errorsByType[key]);
    det.hidden = true;
    row.addEventListener("click", function() {
      var next = det.hidden;
      if (next && openedDetails && openedDetails !== det) {
        openedDetails.hidden = true;
        if (openedRow) openedRow.classList.remove("file-stats-row-active");
      }
      det.hidden = !next;
      row.classList.toggle("file-stats-row-active", next);
      if (next) { openedDetails = det; openedRow = row; }
      else if (openedDetails === det) { openedDetails = null; openedRow = null; }
    });
    row.appendChild(label);
    row.appendChild(count);
    tbody.appendChild(row);
    var detailsRow = document.createElement("tr");
    detailsRow.className = "file-stats-details-row";
    var detailsCell = document.createElement("td");
    detailsCell.className = "file-stats-details-cell";
    detailsCell.colSpan = 2;
    detailsCell.appendChild(det);
    detailsRow.appendChild(detailsCell);
    tbody.appendChild(detailsRow);
  });
  table.appendChild(tbody);
  statsNode.appendChild(table);
}

function renderLogLines() {
  if (!logViewer) return;
  logViewer.innerHTML = "";
  if (!Array.isArray(logLines) || logLines.length === 0) {
    var empty = document.createElement("div");
    empty.className = "log-empty";
    empty.textContent = "\u041b\u043e\u0433 \u043d\u0435 \u0437\u0430\u0433\u0440\u0443\u0436\u0435\u043d.";
    logViewer.appendChild(empty);
    return;
  }
  var filterValue = getInputValue(logFilterInput).toLowerCase();
  var renderedCount = 0;
  logLines.forEach(function(lineText, idx) {
    var lineNumber = idx + 1;
    var text = String(lineText != null ? lineText : "");
    if (filterValue && !text.toLowerCase().includes(filterValue)) return;
    var row = document.createElement("div");
    row.className = "log-line";
    row.dataset.logLine = String(lineNumber);
    if (highlightedLogLines.has(lineNumber)) row.classList.add("log-line-highlight");
    if (focusedLogLine === lineNumber) row.classList.add("log-line-focus");
    var number = document.createElement("div");
    number.className = "log-line-number";
    number.textContent = String(lineNumber);
    var content = document.createElement("div");
    content.className = "log-line-content";
    content.textContent = text;
    row.appendChild(number);
    row.appendChild(content);
    logViewer.appendChild(row);
    renderedCount++;
  });
  if (renderedCount === 0) {
    var emptyMsg = document.createElement("div");
    emptyMsg.className = "log-empty";
    emptyMsg.textContent = "\u041f\u043e \u0444\u0438\u043b\u044c\u0442\u0440\u0443 \u0441\u0442\u0440\u043e\u043a\u0438 \u043d\u0435 \u043d\u0430\u0439\u0434\u0435\u043d\u044b.";
    logViewer.appendChild(emptyMsg);
  }
}

function scrollToLogLine(line) {
  var logLine = Number(line);
  if (!Number.isInteger(logLine) || logLine <= 0 || !logViewer) return;
  focusedLogLine = logLine;
  renderLogLines();
  var target = logViewer.querySelector('[data-log-line="' + logLine + '"]');
  if (!target && logFilterInput && getInputValue(logFilterInput) !== "") {
    logFilterInput.value = "";
    renderLogLines();
    target = logViewer.querySelector('[data-log-line="' + logLine + '"]');
  }
  if (target) target.scrollIntoView({ behavior: "smooth", block: "center" });
}

function normalizeAnalyzeResult(payload) {
  if (payload && typeof payload.result === "object" && payload.result !== null) return payload.result;
  if (payload && typeof payload === "object") return payload;
  return {};
}

function collectHighlightedLogLines(errorsByType) {
  highlightedLogLines = new Set();
  if (!errorsByType || typeof errorsByType !== "object") return;
  Object.values(errorsByType).forEach(function(entries) {
    if (!Array.isArray(entries)) return;
    entries.forEach(function(entry) {
      var line = Number(entry && entry.logLine);
      if (Number.isInteger(line) && line > 0) highlightedLogLines.add(line);
    });
  });
}

function getFileStatsForStep(step) {
  if (!Array.isArray(fileStatsTimeline) || fileStatsTimeline.length === 0) return [];
  if (step >= 0 && step < fileStatsTimeline.length && Array.isArray(fileStatsTimeline[step])) return fileStatsTimeline[step];
  return fileStatsTimeline[fileStatsTimeline.length - 1] || [];
}

function getEventFileStatKey(event) {
  var sourceFile = String((event && event.sourceFile) || "").trim();
  if (sourceFile) return "source:" + sourceFile;
  var fileId = String((event && event.fileId) || "").trim();
  if (fileId) return "fi:" + fileId;
  return "unknown";
}

function getOutstandingMallocsForFile(step, fileKey) {
  if (!fileKey) return [];
  var allocated = buildAllocatedState(step);
  var list = [];
  allocated.forEach(function(event) {
    if (getEventFileStatKey(event) !== fileKey) return;
    list.push(event);
  });
  list.sort(function(a, b) {
    var aLine = Number(a && a.logLine) || Number.MAX_SAFE_INTEGER;
    var bLine = Number(b && b.logLine) || Number.MAX_SAFE_INTEGER;
    if (aLine !== bLine) return aLine - bLine;
    return (Number(a && a.timestamp) || 0) - (Number(b && b.timestamp) || 0);
  });
  return list;
}

function buildOpenMallocListNode(step, fileName, fileKey) {
  var container = document.createElement("div");
  container.className = "file-open-allocs";
  var entries = getOutstandingMallocsForFile(step, fileKey);
  if (entries.length === 0) {
    var empty = document.createElement("div");
    empty.className = "file-open-allocs-empty";
    empty.textContent = "\u0414\u043b\u044f \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u043e\u0433\u043e \u0448\u0430\u0433\u0430 \u043d\u0435\u0437\u0430\u043a\u0440\u044b\u0442\u044b\u0445 malloc \u043d\u0435 \u043d\u0430\u0439\u0434\u0435\u043d\u043e.";
    container.appendChild(empty);
    return container;
  }
  var list = document.createElement("div");
  list.className = "file-open-allocs-list";
  entries.forEach(function(event) {
    var row = document.createElement("div");
    row.className = "file-open-alloc-row";
    var line = Number(event && event.logLine);
    var lineNode = document.createElement("span");
    lineNode.className = "file-open-alloc-line";
    if (Number.isInteger(line) && line > 0) {
      lineNode.textContent = "\u0421\u0442\u0440\u043e\u043a\u0430 " + line;
      lineNode.tabIndex = 0;
      lineNode.title = "\u041f\u0435\u0440\u0435\u0439\u0442\u0438 \u043a \u0441\u0442\u0440\u043e\u043a\u0435 \u0432 \u043b\u043e\u0433\u0435";
      lineNode.addEventListener("click", function() { scrollToLogLine(line); });
      lineNode.addEventListener("keydown", function(e) {
        if (e.key !== "Enter" && e.key !== " ") return;
        e.preventDefault();
        scrollToLogLine(line);
      });
    } else {
      lineNode.textContent = "\u0421\u0442\u0440\u043e\u043a\u0430 ?";
      lineNode.classList.add("file-open-alloc-line-disabled");
    }
    var size = Number(event && event.size);
    var sizeSafe = Number.isFinite(size) && size > 0 ? Math.round(size) : 0;
    var sizeNode = document.createElement("span");
    sizeNode.className = "file-open-alloc-size";
    sizeNode.textContent = "\u0420\u0430\u0437\u043c\u0435\u0440: " + sizeSafe + " B";
    var functionName = String((event && event.sourceFunction) || "").trim();
    var functionNode = document.createElement("span");
    functionNode.className = "file-open-alloc-function";
    functionNode.textContent = functionName ? "\u0424\u0443\u043d\u043a\u0446\u0438\u044f: " + functionName : "\u0424\u0443\u043d\u043a\u0446\u0438\u044f: -";
    row.appendChild(lineNode);
    row.appendChild(sizeNode);
    row.appendChild(functionNode);
    list.appendChild(row);
  });
  container.appendChild(list);
  return container;
}

function renderFileStats(step) {
  if (!fileStatsNode) return;
  fileStatsNode.innerHTML = "";
  var stats = getFileStatsForStep(step);
  if (!Array.isArray(stats) || stats.length === 0) {
    var empty = document.createElement("div");
    empty.className = "file-stats-empty";
    empty.textContent = "\u0414\u043b\u044f \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u043e\u0433\u043e \u0448\u0430\u0433\u0430 \u0441\u0442\u0430\u0442\u0438\u0441\u0442\u0438\u043a\u0430 \u043e\u0442\u0441\u0443\u0442\u0441\u0442\u0432\u0443\u0435\u0442";
    fileStatsNode.appendChild(empty);
    return;
  }
  var table = document.createElement("table");
  table.className = "file-stats-table";
  var totalCurrentBytes = stats.reduce(function(acc, entry) {
    var currentBytes = Number(entry && entry.currentBytes);
    return acc + (Number.isFinite(currentBytes) && currentBytes > 0 ? Math.round(currentBytes) : 0);
  }, 0);
  var occupiedTitle = "\u0417\u0430\u043d\u044f\u0442\u043e " + formatBytes(totalCurrentBytes) + " (" + totalCurrentBytes + " B)";
  var thead = document.createElement("thead");
  var headRow = document.createElement("tr");
  ["\u0424\u0430\u0439\u043b", occupiedTitle, "malloc", "free"].forEach(function(title) {
    var th = document.createElement("th");
    th.textContent = title;
    headRow.appendChild(th);
  });
  thead.appendChild(headRow);
  table.appendChild(thead);
  var tbody = document.createElement("tbody");
  var selectedKeyExists = false;
  stats.forEach(function(entry) {
    var entryKey = String((entry && entry.key) || "");
    if (entryKey && selectedFileStatKey === entryKey) selectedKeyExists = true;
    var row = document.createElement("tr");
    row.className = "file-stats-row";
    var nameCell = document.createElement("td");
    var bytesCell = document.createElement("td");
    var mallocCell = document.createElement("td");
    var freeCell = document.createElement("td");
    var sourceName = String((entry && entry.name) || "").trim();
    var fileIdName = String((entry && entry.fileId) || "").trim();
    var displayName = sourceName || fileIdName || "unknown";
    nameCell.textContent = displayName;
    if (entryKey) {
      row.classList.add("file-stats-row-clickable");
      if (selectedFileStatKey === entryKey) row.classList.add("file-stats-row-active");
      row.addEventListener("click", function() {
        selectedFileStatKey = selectedFileStatKey === entryKey ? "" : entryKey;
        renderFileStats(step);
      });
    }
    var currentBytes = Number(entry && entry.currentBytes);
    var currentBytesSafe = Number.isFinite(currentBytes) && currentBytes > 0 ? Math.round(currentBytes) : 0;
    bytesCell.textContent = formatBytes(currentBytesSafe) + " (" + currentBytesSafe + " B)";
    var mallocCount = Number(entry && entry.mallocCount);
    mallocCell.textContent = String(Number.isFinite(mallocCount) && mallocCount > 0 ? Math.round(mallocCount) : 0);
    var freeCount = Number(entry && entry.freeCount);
    freeCell.textContent = String(Number.isFinite(freeCount) && freeCount > 0 ? Math.round(freeCount) : 0);
    row.appendChild(nameCell);
    row.appendChild(bytesCell);
    row.appendChild(mallocCell);
    row.appendChild(freeCell);
    tbody.appendChild(row);
    if (entryKey && selectedFileStatKey === entryKey) {
      var detailsRow = document.createElement("tr");
      detailsRow.className = "file-stats-details-row";
      var detailsCell = document.createElement("td");
      detailsCell.className = "file-stats-details-cell";
      detailsCell.colSpan = 4;
      detailsCell.appendChild(buildOpenMallocListNode(step, displayName, entryKey));
      detailsRow.appendChild(detailsCell);
      tbody.appendChild(detailsRow);
    }
  });
  table.appendChild(tbody);
  fileStatsNode.appendChild(table);
  if (selectedFileStatKey && !selectedKeyExists) selectedFileStatKey = "";
}

function getTaskStatsForStep(step) {
  if (!Array.isArray(taskStatsTimeline) || taskStatsTimeline.length === 0) return [];
  if (step >= 0 && step < taskStatsTimeline.length && Array.isArray(taskStatsTimeline[step])) return taskStatsTimeline[step];
  return taskStatsTimeline[taskStatsTimeline.length - 1] || [];
}

function ensureTaskSelection() {
  var names = getTaskFilterNames();
  if (selectedTaskName !== "__all__" && selectedTaskName && !names.includes(selectedTaskName)) selectedTaskName = "__all__";
  if (!selectedTaskName) selectedTaskName = names.length > 0 ? "__all__" : "";
  renderTaskFilterButtons(names);
}

function getTaskFilterNames() {
  return Array.from(new Set(taskEvents.map(function(e) { return String((e && e.name) || "").trim(); }).filter(Boolean))).sort();
}

function getTaskColorMap(taskNames) {
  var names = Array.isArray(taskNames) ? taskNames : [];
  var palette = ["#2563eb","#0ea5e9","#0891b2","#16a34a","#ca8a04","#ea580c","#dc2626","#475569","#1d4ed8","#0284c7","#15803d","#b45309"];
  var colorByTask = new Map();
  names.forEach(function(name, idx) {
    if (idx < palette.length) { colorByTask.set(name, palette[idx]); return; }
    var hue = Math.round((idx * 137.508) % 360);
    var sat = idx % 2 === 0 ? 72 : 62;
    var lit = idx % 3 === 0 ? 43 : 52;
    colorByTask.set(name, "hsl(" + hue + " " + sat + "% " + lit + "%)");
  });
  return colorByTask;
}

function renderTaskFilterButtons(names) {
  names = names || getTaskFilterNames();
  if (!taskFilterButtons) return;
  taskFilterButtons.innerHTML = "";
  if (!Array.isArray(names) || names.length === 0) {
    var empty = document.createElement("span");
    empty.className = "task-filter-empty";
    empty.textContent = "no tasks";
    taskFilterButtons.appendChild(empty);
    return;
  }
  var colorByTask = getTaskColorMap(names);
  names.forEach(function(name) {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "task-filter-btn";
    button.textContent = name;
    button.style.setProperty("--task-color", colorByTask.get(name) || "#1f77b4");
    var isActive = selectedTaskName === name;
    button.classList.toggle("task-filter-btn-active", isActive);
    button.setAttribute("aria-pressed", String(isActive));
    button.addEventListener("click", function() {
      selectedTaskName = selectedTaskName === name ? "__all__" : name;
      renderTaskFilterButtons(names);
      renderTaskStats(currentStep);
      taskViewMinX = null;
      taskViewMaxX = null;
      drawStackGraph();
    });
    taskFilterButtons.appendChild(button);
  });
}

function renderTaskStats(step) {
  if (!taskStatsNode) return;
  taskStatsNode.innerHTML = "";
  var stats = getTaskStatsForStep(step);
  if (!Array.isArray(stats) || stats.length === 0) {
    var empty = document.createElement("div");
    empty.className = "file-stats-empty";
    empty.textContent = "\u0414\u043b\u044f \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u043e\u0433\u043e \u0448\u0430\u0433\u0430 \u0441\u0442\u0430\u0442\u0438\u0441\u0442\u0438\u043a\u0430 \u043e\u0442\u0441\u0443\u0442\u0441\u0442\u0432\u0443\u0435\u0442";
    taskStatsNode.appendChild(empty);
    return;
  }
  var table = document.createElement("table");
  table.className = "file-stats-table";
  var thead = document.createElement("thead");
  var headRow = document.createElement("tr");
  ["\u0417\u0430\u0434\u0430\u0447\u0430", "\u0421\u0442\u0430\u0442\u0443\u0441", "\u0421\u0432\u043e\u0431\u043e\u0434\u043d\u044b\u0439 \u0441\u0442\u0435\u043a", "\u041c\u0430\u043a\u0441. \u0441\u0442\u0435\u043a", "\u0417\u0430\u0433\u0440\u0443\u0437\u043a\u0430"].forEach(function(title) {
    var th = document.createElement("th");
    th.textContent = title;
    headRow.appendChild(th);
  });
  thead.appendChild(headRow);
  table.appendChild(thead);
  var tbody = document.createElement("tbody");
  stats.forEach(function(entry) {
    var row = document.createElement("tr");
    row.className = "file-stats-row file-stats-row-clickable";
    var name = String((entry && entry.name) || "").trim();
    if (name && selectedTaskName === name) row.classList.add("file-stats-row-active");
    row.addEventListener("click", function() {
      if (!name) return;
      selectedTaskName = selectedTaskName === name ? "__all__" : name;
      renderTaskFilterButtons();
      renderTaskStats(step);
      taskViewMinX = null;
      taskViewMaxX = null;
      drawStackGraph();
    });
    var nameCell = document.createElement("td");
    nameCell.textContent = name || "unknown";
    var statusCell = document.createElement("td");
    statusCell.textContent = String((entry && entry.status) || "-");
    var freeCell = document.createElement("td");
    var freeStackBytes = Number(entry && entry.freeStackBytes);
    var maxStackBytes = Number(entry && entry.maxStackBytes);
    var freeSafe = Number.isFinite(freeStackBytes) ? Math.round(freeStackBytes) : 0;
    var maxSafe = Number.isFinite(maxStackBytes) && maxStackBytes > 0 ? Math.round(maxStackBytes) : 0;
    var freePercent = maxSafe > 0 ? (freeSafe / maxSafe) * 100 : NaN;
    freeCell.textContent = freeSafe + " B (" + formatPercent(freePercent) + ")";
    var maxCell = document.createElement("td");
    maxCell.textContent = maxSafe > 0 ? maxSafe + " B" : "-";
    var loadCell = document.createElement("td");
    var loadPercent = Number(entry && entry.loadPercent);
    loadCell.textContent = (Number.isFinite(loadPercent) ? Math.round(loadPercent) : 0) + "%";
    row.appendChild(nameCell);
    row.appendChild(statusCell);
    row.appendChild(freeCell);
    row.appendChild(maxCell);
    row.appendChild(loadCell);
    tbody.appendChild(row);
  });
  table.appendChild(tbody);
  taskStatsNode.appendChild(table);
}

function getCurrentStepLogLine(step) {
  if (!Array.isArray(events) || events.length === 0) return Number.MAX_SAFE_INTEGER;
  if (step <= 0) return 0;
  var index = Math.min(events.length, step) - 1;
  var event = events[index];
  var logLine = Number(event && event.logLine);
  return (Number.isInteger(logLine) && logLine > 0) ? logLine : 0;
}

function getTaskEventTimestamp(logLine) {
  var targetLine = Number(logLine);
  if (!Number.isInteger(targetLine) || targetLine <= 0 || !Array.isArray(events) || events.length === 0) return targetLine;
  var last = Number(events[0] && events[0].timestamp) || 0;
  for (var i = 0; i < events.length; i++) {
    var eventLine = Number(events[i] && events[i].logLine);
    if (!Number.isInteger(eventLine) || eventLine <= 0) continue;
    if (eventLine > targetLine) break;
    var ts = Number(events[i] && events[i].timestamp);
    if (Number.isFinite(ts)) last = ts;
  }
  return last;
}

function resolveTaskX(event) {
  if (taskAxisMode === "time") return getTaskEventTimestamp(event && event.logLine);
  var line = Number(event && event.logLine);
  return Number.isFinite(line) && line > 0 ? line : 0;
}

function isInsideStackGraph(x, y) {
  if (!taskGraphScale) return false;
  var b = taskGraphScale.bounds;
  return x >= b.x && x <= b.x + b.width && y >= b.y && y <= b.y + b.height;
}

function stackCanvasXToValue(x) {
  if (!taskGraphScale) return null;
  var b = taskGraphScale.bounds;
  var clamped = Math.max(b.x, Math.min(x, b.x + b.width));
  var ratio = (clamped - b.x) / b.width;
  return taskGraphScale.minX + ratio * (taskGraphScale.maxX - taskGraphScale.minX);
}

function panStackViewport(deltaRatio) {
  if (!Array.isArray(taskEvents) || taskEvents.length === 0) return;
  var points = taskEvents.map(resolveTaskX).filter(Number.isFinite);
  if (points.length === 0) return;
  var fullMin = Math.min.apply(null, points);
  var fullMax = Math.max.apply(null, points);
  var span = Math.max(1, taskViewMaxX - taskViewMinX);
  var shift = span * deltaRatio;
  var nextMin = taskViewMinX + shift;
  var nextMax = taskViewMaxX + shift;
  if (nextMin < fullMin) { nextMax += fullMin - nextMin; nextMin = fullMin; }
  if (nextMax > fullMax) { nextMin -= nextMax - fullMax; nextMax = fullMax; }
  taskViewMinX = nextMin;
  taskViewMaxX = nextMax;
}

function renderTaskHoverInfo(point) {
  if (!stackHoverInfo) return;
  if (!point || !point.event) {
    stackHoverInfo.textContent = "\u041d\u0430\u0432\u0435\u0434\u0438\u0442\u0435 \u043a\u0443\u0440\u0441\u043e\u0440 \u043d\u0430 \u0442\u043e\u0447\u043a\u0443 \u0433\u0440\u0430\u0444\u0438\u043a\u0430, \u0447\u0442\u043e\u0431\u044b \u0443\u0432\u0438\u0434\u0435\u0442\u044c \u0434\u0435\u0442\u0430\u043b\u0438";
    return;
  }
  var e = point.event;
  var free = Number(e.freeStackBytes);
  var max = Number(e.maxStackBytes);
  var freePercent = Number.isFinite(max) && max > 0 ? (free / max) * 100 : NaN;
  var timestampHms = formatTimestampMs(getTaskEventTimestamp(e.logLine)).split(".")[0];
  var stackBytes = Math.round(Number.isFinite(free) ? free : 0);
  var lp = Math.round(Number(e.loadPercent) || 0);
  stackHoverInfo.textContent = "[" + timestampHms + "] " + (e.name || "unknown") + " (" + (e.status || "-") + ") | stack: " + stackBytes + "B | free: " + formatPercent(freePercent) + " | load: " + lp + "%";
}

function drawStackGraph() {
  if (!stackCtx || !stackCanvas) return;
  resizeCanvasToDisplaySize(stackCanvas);
  taskHitPoints = [];
  stackCtx.clearRect(0, 0, stackW(), stackH());
  stackCtx.fillStyle = "#ffffff";
  stackCtx.fillRect(0, 0, stackW(), stackH());
  var bounds = getStackGraphBounds();
  var emptyBounds = getStackGraphBounds(true);

  if (!Array.isArray(taskEvents) || taskEvents.length === 0) {
    setStackPanelEmptyState(true);
    drawEmptyGraph(stackCtx, emptyBounds);
    if (stackHoverInfo) stackHoverInfo.textContent = NO_DATA_TEXT;
    return;
  }

  var showAllTasks = selectedTaskName === "__all__" || !selectedTaskName;
  var filtered = taskEvents.filter(function(e) {
    var name = String((e && e.name) || "").trim();
    if (!name) return false;
    return showAllTasks || name === selectedTaskName;
  });

  if (filtered.length === 0) {
    setStackPanelEmptyState(true);
    drawEmptyGraph(stackCtx, emptyBounds);
    if (stackHoverInfo) stackHoverInfo.textContent = "\u0414\u043b\u044f \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u043e\u0439 \u0437\u0430\u0434\u0430\u0447\u0438 \u043d\u0435\u0442 \u043e\u0431\u043d\u043e\u0432\u043b\u0435\u043d\u0438\u0439.";
    return;
  }
  setStackPanelEmptyState(false);

  var minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
  var prepared = filtered.map(function(e) {
    var x = resolveTaskX(e);
    var y = taskGraphMode === "load" ? Number(e.loadPercent) : Number(e.freeStackBytes);
    var ms = Number(e.maxStackBytes);
    return { event: e, x: x, y: y, maxStack: ms };
  }).filter(function(p) { return Number.isFinite(p.x) && Number.isFinite(p.y); });

  if (taskAxisMode === "time") prepared.sort(function(a, b) { return (a.x - b.x) || (Number(a.event.logLine) - Number(b.event.logLine)); });
  prepared.forEach(function(p) {
    minX = Math.min(minX, p.x); maxX = Math.max(maxX, p.x);
    minY = Math.min(minY, p.y); maxY = Math.max(maxY, p.y);
  });

  if (!Number.isFinite(minX) || !Number.isFinite(maxX) || !Number.isFinite(minY) || !Number.isFinite(maxY)) {
    setStackPanelEmptyState(true);
    drawEmptyGraph(stackCtx, emptyBounds);
    if (stackHoverInfo) stackHoverInfo.textContent = NO_DATA_TEXT;
    return;
  }

  var dataMinX = minX, dataMaxX = maxX;
  if (!Number.isFinite(taskViewMinX) || !Number.isFinite(taskViewMaxX) || taskViewMinX >= taskViewMaxX) {
    taskViewMinX = minX; taskViewMaxX = maxX;
  }
  taskViewMinX = Math.max(dataMinX, Math.min(taskViewMinX, dataMaxX));
  taskViewMaxX = Math.max(dataMinX, Math.min(taskViewMaxX, dataMaxX));
  if (taskViewMaxX - taskViewMinX < 1) { taskViewMaxX = Math.min(dataMaxX, taskViewMinX + 1); if (taskViewMaxX - taskViewMinX < 1) { taskViewMinX = dataMinX; taskViewMaxX = dataMaxX; } }
  minX = taskViewMinX; maxX = taskViewMaxX;
  if (minX === maxX) maxX = minX + 1;

  if (taskGraphMode === "load") { minY = 0; maxY = 100; }
  else {
    minY = 0;
    var targetMaxY = maxY;
    if (!showAllTasks) {
      var selectedMaxStack = prepared.reduce(function(acc, p) { return Number.isFinite(p.maxStack) && p.maxStack > 0 ? Math.max(acc, p.maxStack) : acc; }, 0);
      targetMaxY = Math.max(selectedMaxStack, targetMaxY);
    }
    if (!Number.isFinite(targetMaxY) || targetMaxY <= 0) targetMaxY = 1;
    maxY = targetMaxY + Math.max(1, targetMaxY * 0.1);
  }

  var yStep;
  if (taskGraphMode === "load") { minY = 0; maxY = 100; yStep = 25; }
  else { var ny = calculateNiceYAxis(maxY); minY = 0; maxY = ny.max; yStep = ny.step; }

  var helpers = drawGraphGrid(stackCtx, bounds, {
    minX: minX, maxX: maxX, minY: minY, maxY: maxY, yStep: yStep,
    axisMode: taskAxisMode, tagMarkers: tagMarkers
  });
  var xToCanvas = helpers.xToCanvas;
  var yToCanvas = helpers.yToCanvas;
  taskGraphScale = { minX: minX, maxX: maxX, minY: minY, maxY: maxY, bounds: bounds };

  var grouped = new Map();
  prepared.forEach(function(p) {
    var taskName = String((p.event && p.event.name) || "unknown");
    if (!grouped.has(taskName)) grouped.set(taskName, []);
    grouped.get(taskName).push(p);
  });
  var taskNames = Array.from(grouped.keys()).sort(function(a, b) { return a.localeCompare(b, "ru"); });
  var colorByTask = getTaskColorMap(taskNames);
  var currentLogLine = getCurrentStepLogLine(currentStep);

  taskNames.forEach(function(name) {
    var taskPoints = grouped.get(name);
    if (!Array.isArray(taskPoints) || taskPoints.length === 0) return;
    var color = colorByTask.get(name) || "#1f77b4";
    stackCtx.strokeStyle = color;
    stackCtx.lineWidth = 1.8;
    stackCtx.beginPath();
    var started = false;
    taskPoints.forEach(function(p) {
      var line = Number(p.event && p.event.logLine);
      if (Number.isInteger(line) && line > currentLogLine) return;
      if (p.x < minX || p.x > maxX) return;
      var x = xToCanvas(p.x);
      var y = yToCanvas(p.y);
      if (!started) { stackCtx.moveTo(x, y); started = true; } else { stackCtx.lineTo(x, y); }
      taskHitPoints.push({ x: x, y: y, radius: (showAllTasks ? 2.2 : 3.2) + 4, event: p.event, yValue: p.y });
    });
    if (started) stackCtx.stroke();
  });
  stackCtx.lineWidth = 1;

  if (taskGraphMode === "stack" && !showAllTasks) {
    var selPts = prepared.filter(function(p) { return String((p.event && p.event.name) || "").trim() === selectedTaskName; });
    var ms2 = selPts.reduce(function(acc, p) { var v = Number(p.event && p.event.maxStackBytes); return Number.isFinite(v) ? Math.max(acc, v) : acc; }, 0);
    if (ms2 > 0) {
      var y2 = yToCanvas(ms2);
      stackCtx.strokeStyle = "#ef4444";
      stackCtx.setLineDash([6, 4]);
      stackCtx.beginPath();
      stackCtx.moveTo(bounds.x, y2);
      stackCtx.lineTo(bounds.x + bounds.width, y2);
      stackCtx.stroke();
      stackCtx.setLineDash([]);
      stackCtx.fillStyle = "#b91c1c";
      stackCtx.fillText("\u041c\u0430\u043a\u0441. \u0441\u0442\u0435\u043a: " + Math.round(ms2) + " B", bounds.x + 6, Math.max(bounds.y + 12, y2 - 6));
    }
  }

  if (isSelectingStackZoom) drawZoomSelection(stackCtx, bounds, stackSelectionStartX, stackSelectionCurrentX);
  if (hoveredTaskPoint >= taskHitPoints.length) hoveredTaskPoint = -1;
  if (hoveredTaskPoint >= 0 && taskHitPoints[hoveredTaskPoint]) {
    var hov = taskHitPoints[hoveredTaskPoint];
    stackCtx.strokeStyle = "#111827";
    stackCtx.beginPath();
    stackCtx.arc(hov.x, hov.y, 5, 0, Math.PI * 2);
    stackCtx.stroke();
    renderTaskHoverInfo(hov);
  } else {
    renderTaskHoverInfo(null);
  }
}

function updateModePanels() {
  var sm = currentMode === "stack";
  var lm = currentMode === "logErrors";
  if (fileStatsPanel) fileStatsPanel.classList.toggle("hidden-panel", sm || lm);
  if (fragmentationPanel) fragmentationPanel.classList.toggle("hidden-panel", sm || lm);
  if (taskStatsPanel) taskStatsPanel.classList.toggle("hidden-panel", !sm);
  if (stackPanel) stackPanel.classList.toggle("hidden-panel", !sm);
  if (logErrorsStatsPanel) logErrorsStatsPanel.classList.toggle("hidden-panel", !lm);
  if (logPanel) logPanel.classList.toggle("log-panel-side", lm);
  if (tabFragmentation) tabFragmentation.classList.toggle("mode-tab-active", !sm && !lm);
  if (tabStack) tabStack.classList.toggle("mode-tab-active", sm);
  if (tabLogErrors) tabLogErrors.classList.toggle("mode-tab-active", lm);
}

function findAddressBounds(list) {
  var min = Number.MAX_SAFE_INTEGER;
  var max = 0;
  list.forEach(function(e) {
    if (!e.address || !e.size || e.size <= 0) return;
    min = Math.min(min, e.address);
    max = Math.max(max, e.address + e.size);
  });
  if (min === Number.MAX_SAFE_INTEGER) min = 0;
  if (hasConfiguredRange && Number.isFinite(configuredLeftRange) && Number.isFinite(configuredRightRange) && configuredLeftRange <= configuredRightRange) {
    return [configuredLeftRange, configuredRightRange];
  }
  return [min, max];
}

function buildAllocatedState(step) {
  var allocated = new Map();
  for (var i = 0; i < step; i++) {
    var ev = events[i];
    if (!ev) continue;
    if (ev.type === 1 && ev.address && ev.size > 0) allocated.set(ev.address, ev);
    else if (ev.type === 2) allocated.delete(ev.address);
  }
  return allocated;
}

function getCanvasWidth() { return fragW() - PADDING_X; }
function getBarY() { return BASE_X; }

function getCounterGraphBounds() {
  var top = getBarY() + BAR_HEIGHT + COUNTER_GRAPH_GAP;
  var left = BASE_X;
  var height = Math.max(96, fragH() - top - COUNTER_GRAPH_PADDING_BOTTOM);
  return { x: left, y: top, width: Math.max(100, fragW() - left - BASE_X), height: height };
}

function getStackGraphBounds(isEmptyState) {
  var top = isEmptyState ? BASE_X : STACK_GRAPH_TOP_PADDING;
  var height = Math.max(96, stackH() - top - BASE_X);
  return { x: BASE_X, y: top, width: Math.max(100, stackW() - BASE_X * 2), height: height };
}

function setStackPanelEmptyState(isEmptyState) {
  if (!stackPanel) return;
  stackPanel.classList.toggle("stack-panel-empty", Boolean(isEmptyState));
}

function resolveCounterX(point) {
  return counterAxisMode === "step" ? point.step : point.timestamp;
}

function drawCounterGraph() {
  var bounds = getCounterGraphBounds();
  counterGraphScale = null;
  counterHitPoints = [];
  hoveredCounterPoint = -1;

  if (!Array.isArray(counterSeries) || counterSeries.length === 0) {
    drawEmptyGraph(ctx, bounds, NO_DATA_TEXT);
    return;
  }

  var orderedSeries = counterSeries.slice();
  if (counterAxisMode === "time") orderedSeries.sort(function(a, b) { return (a.timestamp - b.timestamp) || (a.step - b.step); });

  var minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
  orderedSeries.forEach(function(p) {
    var xv = resolveCounterX(p);
    minX = Math.min(minX, xv); maxX = Math.max(maxX, xv);
    minY = Math.min(minY, p.counter); maxY = Math.max(maxY, p.counter);
  });

  if (!Number.isFinite(minX) || !Number.isFinite(maxX) || !Number.isFinite(minY) || !Number.isFinite(maxY)) return;
  if (minX === maxX) maxX = minX + 1;
  minY = 0;
  var niceY = calculateNiceYAxis(maxY);
  maxY = niceY.max;
  var counterYStep = niceY.step;
  var dataMinX = minX, dataMaxX = maxX;
  if (!Number.isFinite(counterViewMinX) || !Number.isFinite(counterViewMaxX) || counterViewMinX >= counterViewMaxX) {
    counterViewMinX = minX; counterViewMaxX = maxX;
  }
  counterViewMinX = Math.max(dataMinX, Math.min(counterViewMinX, dataMaxX));
  counterViewMaxX = Math.max(dataMinX, Math.min(counterViewMaxX, dataMaxX));
  if (counterViewMaxX - counterViewMinX < 1) { counterViewMaxX = Math.min(dataMaxX, counterViewMinX + 1); if (counterViewMaxX - counterViewMinX < 1) { counterViewMinX = dataMinX; counterViewMaxX = dataMaxX; } }
  minX = counterViewMinX; maxX = counterViewMaxX;
  if (minX === maxX) maxX = minX + 1;

  var helpers = drawGraphGrid(ctx, bounds, {
    minX: minX, maxX: maxX, minY: minY, maxY: maxY, yStep: counterYStep,
    axisMode: counterAxisMode, tagMarkers: tagMarkers,
    title: "\u041a\u043e\u043b\u0438\u0447\u0435\u0441\u0442\u0432\u043e malloc \u0431\u0435\u0437 free"
  });
  var xToCanvas = helpers.xToCanvas;
  var yToCanvas = helpers.yToCanvas;
  counterGraphScale = { minX: minX, maxX: maxX, minY: minY, maxY: maxY, bounds: bounds };

  var visibleSeries = orderedSeries.filter(function(p) { var xv = resolveCounterX(p); return xv >= minX && xv <= maxX; });
  ctx.strokeStyle = "#9ca3af";
  ctx.beginPath();
  visibleSeries.forEach(function(p, idx) {
    var x = xToCanvas(resolveCounterX(p));
    var y = yToCanvas(p.counter);
    if (idx === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
  });
  ctx.stroke();

  var activePoints = visibleSeries.filter(function(p) { return p.step <= currentStep; });
  if (activePoints.length > 0) {
    ctx.strokeStyle = "#2563eb";
    ctx.lineWidth = 2;
    ctx.beginPath();
    activePoints.forEach(function(p, idx) {
      var x = xToCanvas(resolveCounterX(p));
      var y = yToCanvas(p.counter);
      if (idx === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
    });
    ctx.stroke();
    ctx.lineWidth = 1;
    var cp = activePoints[activePoints.length - 1];
    ctx.fillStyle = "#1d4ed8";
    ctx.beginPath();
    ctx.arc(xToCanvas(resolveCounterX(cp)), yToCanvas(cp.counter), 3, 0, Math.PI * 2);
    ctx.fill();
  }

  visibleSeries.forEach(function(p) {
    counterHitPoints.push({
      x: xToCanvas(resolveCounterX(p)), y: yToCanvas(p.counter),
      radius: 6, logLine: Number(p.logLine) || 0,
      counter: p.counter, timestamp: p.timestamp, step: p.step
    });
  });

  if (hoveredCounterPoint >= 0 && counterHitPoints[hoveredCounterPoint]) {
    var h = counterHitPoints[hoveredCounterPoint];
    ctx.strokeStyle = "#1d4ed8";
    ctx.beginPath();
    ctx.arc(h.x, h.y, 5, 0, Math.PI * 2);
    ctx.stroke();
    hoverInfo.textContent = [
      "\u041a\u043e\u043b\u0438\u0447\u0435\u0441\u0442\u0432\u043e malloc \u0431\u0435\u0437 free: " + h.counter,
      "\u0412\u0440\u0435\u043c\u044f: " + formatTimestampMs(h.timestamp) + " (" + h.timestamp + " ms)",
      "\u0428\u0430\u0433: " + h.step,
      "\u0421\u0442\u0440\u043e\u043a\u0430 \u043b\u043e\u0433\u0430: " + (h.logLine || "-"),
    ].join(" | ");
  }

  if (isSelectingZoom && zoomSelectionTarget === "counter") drawZoomSelection(ctx, bounds, selectionStartX, selectionCurrentX);
}

function getViewSize() { return Math.max(1, currentViewEnd - currentViewStart); }

function setViewport(start, end) {
  var fullRange = Math.max(1, maxAddress - minAddress);
  var boundedStart = Math.max(minAddress, Math.min(start, maxAddress));
  var boundedEnd = Math.max(minAddress, Math.min(end, maxAddress));
  var nextStart = Math.min(boundedStart, boundedEnd);
  var nextEnd = Math.max(boundedStart, boundedEnd);
  if (nextEnd - nextStart < 1) nextEnd = Math.min(maxAddress, nextStart + 1);
  if (nextEnd - nextStart > fullRange) { nextStart = minAddress; nextEnd = maxAddress; }
  currentViewStart = nextStart;
  currentViewEnd = nextEnd;
}

function resetViewport() { currentViewStart = minAddress; currentViewEnd = maxAddress; }

function panViewport(deltaAddress) {
  if (maxAddress <= minAddress) return;
  var size = getViewSize();
  var maxStart = Math.max(minAddress, maxAddress - size);
  var nextStart = Math.max(minAddress, Math.min(currentViewStart + deltaAddress, maxStart));
  currentViewStart = nextStart;
  currentViewEnd = Math.min(maxAddress, currentViewStart + size);
}

function xToAddress(x) {
  var width = getCanvasWidth();
  var clampedX = Math.max(BASE_X, Math.min(x, BASE_X + width));
  var ratio = (clampedX - BASE_X) / width;
  return Math.floor(currentViewStart + ratio * getViewSize());
}

function isInsideCounterGraph(x, y) {
  var b = getCounterGraphBounds();
  return x >= b.x && x <= b.x + b.width && y >= b.y && y <= b.y + b.height;
}

function counterCanvasXToValue(x) {
  if (!counterGraphScale) return null;
  var b = counterGraphScale.bounds;
  var clamped = Math.max(b.x, Math.min(x, b.x + b.width));
  var ratio = (clamped - b.x) / b.width;
  return counterGraphScale.minX + ratio * (counterGraphScale.maxX - counterGraphScale.minX);
}

function panCounterViewport(deltaRatio) {
  if (!counterGraphScale || !Array.isArray(counterSeries) || counterSeries.length === 0) return;
  var allX = counterSeries.map(resolveCounterX);
  var fullMin = Math.min.apply(null, allX);
  var fullMax = Math.max.apply(null, allX);
  var viewSpan = Math.max(1, counterViewMaxX - counterViewMinX);
  var shift = viewSpan * deltaRatio;
  var nextMin = counterViewMinX + shift;
  var nextMax = counterViewMaxX + shift;
  if (nextMin < fullMin) { nextMax += fullMin - nextMin; nextMin = fullMin; }
  if (nextMax > fullMax) { nextMin -= nextMax - fullMax; nextMax = fullMax; }
  counterViewMinX = nextMin;
  counterViewMaxX = nextMax;
}

function drawStep() {
  resizeCanvasToDisplaySize(canvas);
  var barY = getBarY();
  ctx.clearRect(0, 0, fragW(), fragH());
  ctx.fillStyle = "#ffffff";
  ctx.fillRect(0, 0, fragW(), fragH());

  if (!events.length || maxAddress <= minAddress) {
    renderedBlocks = [];
    rangeLabel.textContent = "\u0414\u0438\u0430\u043f\u0430\u0437\u043e\u043d: -";
    hoverInfo.textContent = NO_DATA_TEXT;
    counterGraphScale = null; counterHitPoints = []; hoveredCounterPoint = -1;
    drawEmptyGraph(ctx, { x: BASE_X, y: BASE_X, width: Math.max(100, fragW() - BASE_X * 2), height: Math.max(96, fragH() - BASE_X * 2) });
    return;
  }

  var width = getCanvasWidth();
  renderedBlocks = [];
  rangeLabel.textContent = "\u0414\u0438\u0430\u043f\u0430\u0437\u043e\u043d: " + toHexAddress(currentViewStart) + " - " + toHexAddress(currentViewEnd) + " (" + formatBytes(currentViewEnd - currentViewStart) + ")";
  ctx.strokeStyle = "#111827";
  ctx.strokeRect(BASE_X, barY, width, BAR_HEIGHT);
  ctx.font = "12px 'Segoe UI', Arial, sans-serif";
  ctx.fillStyle = "#374151";

  var viewRangeSize = getViewSize();
  currentAllocations.forEach(function(ev, address) {
    if (!ev.size || ev.size <= 0) return;
    var blockStart = Math.max(address, currentViewStart);
    var blockEnd = Math.min(address + ev.size, currentViewEnd);
    if (blockEnd <= blockStart) return;
    var xRel = (blockStart - currentViewStart) / viewRangeSize;
    var wRel = (blockEnd - blockStart) / viewRangeSize;
    var x = BASE_X + Math.max(0, Math.floor(xRel * width));
    var w = Math.max(1, Math.floor(wRel * width));
    ctx.fillStyle = "#ef4444";
    ctx.fillRect(x, barY, w, BAR_HEIGHT);
    renderedBlocks.push({
      x: x, y: barY, w: w, h: BAR_HEIGHT,
      address: address, size: ev.size,
      fileId: ev.fileId || "-", line: ev.line || 0,
      sourceFile: ev.sourceFile || "", sourceFunction: ev.sourceFunction || "",
      sourceAmbiguous: Boolean(ev.sourceAmbiguous),
      sourceCandidates: Array.isArray(ev.sourceCandidates) ? ev.sourceCandidates : [],
      logLine: ev.logLine || 0, callId: ev.callId || 0, timestamp: ev.timestamp || 0, raw: ev.raw || ""
    });
  });

  drawCounterGraph();

  var hovered = renderedBlocks[hoveredBlockIndex];
  if (hovered) {
    ctx.strokeStyle = "#1d4ed8"; ctx.lineWidth = 2;
    ctx.strokeRect(hovered.x - 1, hovered.y - 1, hovered.w + 2, hovered.h + 2);
    ctx.lineWidth = 1;
  }

  if (isSelectingZoom && zoomSelectionTarget === "memory") {
    var left = Math.max(BASE_X, Math.min(selectionStartX, selectionCurrentX));
    var right = Math.min(BASE_X + width, Math.max(selectionStartX, selectionCurrentX));
    if (right > left) {
      ctx.fillStyle = "rgba(37, 99, 235, 0.2)";
      ctx.fillRect(left, barY, right - left, BAR_HEIGHT);
      ctx.strokeStyle = "#2563eb";
      ctx.strokeRect(left, barY, right - left, BAR_HEIGHT);
    }
  }
}

function renderHoverInfo(index) {
  if (!events.length || maxAddress <= minAddress) { hoverInfo.textContent = NO_DATA_TEXT; return; }
  if (index < 0 || !renderedBlocks[index]) {
    hoverInfo.textContent = "\u041d\u0430\u0432\u0435\u0434\u0438\u0442\u0435 \u043a\u0443\u0440\u0441\u043e\u0440 \u043d\u0430 \u043a\u0440\u0430\u0441\u043d\u044b\u0439 \u0431\u043b\u043e\u043a, \u0447\u0442\u043e\u0431\u044b \u0443\u0432\u0438\u0434\u0435\u0442\u044c \u0434\u0435\u0442\u0430\u043b\u0438";
    return;
  }
  var b = renderedBlocks[index];
  var timestampHms = formatTimestampMs(b.timestamp).split(".")[0];
  var sf = String(b.sourceFile || "?").split(/[\\/]/).pop() || "?";
  var sfn = String(b.sourceFunction || "?");
  hoverInfo.textContent = "[" + timestampHms + "] " + toHexAddress(b.address) + " (" + b.size + "B) | " + b.fileId + ":" + b.line + " (" + sf + ":" + sfn + ")";
}

function getCanvasMousePosition(event) {
  var rect = canvas.getBoundingClientRect();
  return { x: event.clientX - rect.left, y: event.clientY - rect.top };
}

function setStep(step) {
  currentStep = step;
  currentAllocations = buildAllocatedState(step);
  hoveredBlockIndex = -1;
  stepRange.value = String(currentStep);
  stepValue.textContent = currentStep + "/" + events.length;
  renderFileStats(currentStep);
  renderTaskStats(currentStep);
  drawStep();
  drawStackGraph();
  renderHoverInfo(-1);
}

function updatePlayButton() { playBtn.textContent = isPlaying ? "Pause" : "Play"; }
function stopPlayback() {
  if (playTimer !== null) { clearInterval(playTimer); playTimer = null; }
  isPlaying = false; updatePlayButton();
}
function startPlayback() {
  if (!events.length) return;
  var periodSec = Number(playPeriodInput.value);
  if (!Number.isFinite(periodSec) || periodSec <= 0) { alert("\u041f\u0435\u0440\u0438\u043e\u0434 \u0434\u043e\u043b\u0436\u0435\u043d \u0431\u044b\u0442\u044c \u043f\u043e\u043b\u043e\u0436\u0438\u0442\u0435\u043b\u044c\u043d\u044b\u043c \u0447\u0438\u0441\u043b\u043e\u043c."); return; }
  if (currentStep >= events.length) setStep(0);
  stopPlayback();
  isPlaying = true; updatePlayButton();
  playTimer = setInterval(function() { if (currentStep >= events.length) { stopPlayback(); return; } setStep(currentStep + 1); }, Math.round(periodSec * 1000));
}
function togglePlayback() { if (isPlaying) stopPlayback(); else startPlayback(); }

function isInsideMemoryBar(x, y) {
  var barY = getBarY();
  var width = getCanvasWidth();
  return x >= BASE_X && x <= BASE_X + width && y >= barY && y <= barY + BAR_HEIGHT;
}

function getSelectedAnalyzeFile() {
  if (droppedAnalyzeFile) return droppedAnalyzeFile;
  if (!analyzeFileInput || !analyzeFileInput.files || analyzeFileInput.files.length === 0) return null;
  return analyzeFileInput.files[0];
}
function setSelectedAnalyzeFile(file) {
  droppedAnalyzeFile = file || null;
  if (analyzePathInput) {
    analyzePathInput.placeholder = droppedAnalyzeFile ? "\u0412\u044b\u0431\u0440\u0430\u043d \u0444\u0430\u0439\u043b: " + droppedAnalyzeFile.name : DEFAULT_ANALYZE_PATH_PLACEHOLDER;
  }
}
function resetSelectedAnalyzeFile() {
  setSelectedAnalyzeFile(null);
  if (analyzeFileInput) analyzeFileInput.value = "";
}

function parseInputPath(rawValue) {
  var value = String(rawValue != null ? rawValue : "").trim();
  if (!value) return { inputPath: "", profilerConfig: "" };
  if (value.startsWith("@")) return { inputPath: "", profilerConfig: value.slice(1).trim() };
  return { inputPath: value, profilerConfig: "" };
}

async function analyze() {
  stopPlayback();
  var parsedPath = parseInputPath(getInputValue(analyzePathInput));
  var inputPath = parsedPath.inputPath;
  var profilerConfig = parsedPath.profilerConfig;
  var hasManualPath = Boolean(inputPath || profilerConfig);
  var selectedFile = getSelectedAnalyzeFile();
  if (!hasManualPath && !selectedFile) {
    alert("\u0423\u043a\u0430\u0436\u0438\u0442\u0435 \u043f\u0443\u0442\u044c \u043a \u043b\u043e\u0433\u0443/profiler config \u0438\u043b\u0438 \u0432\u044b\u0431\u0435\u0440\u0438\u0442\u0435 \u0444\u0430\u0439\u043b.");
    return;
  }
  logLines = []; highlightedLogLines = new Set(); fileStatsTimeline = []; taskStatsTimeline = [];
  taskEvents = []; tagMarkers = []; selectedTaskName = ""; selectedFileStatKey = "";
  counterViewMinX = null; counterViewMaxX = null; taskViewMinX = null; taskViewMaxX = null;
  configuredLeftRange = 0; configuredRightRange = 0; hasConfiguredRange = false;
  renderLogLines(); renderFileStats(0); renderTaskStats(0); drawStackGraph();

  var response;
  if (selectedFile && !hasManualPath) {
    var formData = new FormData();
    formData.append("inputFile", selectedFile, selectedFile.name);
    response = await fetch("/api/analyze", { method: "POST", body: formData });
  } else {
    var params = new URLSearchParams();
    if (inputPath) params.set("inputPath", inputPath);
    if (profilerConfig) params.set("profilerConfig", profilerConfig);
    response = await fetch("/api/analyze?" + params.toString(), { method: "POST" });
  }

  if (!response.ok) { var msg = await response.text(); alert("\u041e\u0448\u0438\u0431\u043a\u0430 \u0430\u043d\u0430\u043b\u0438\u0437\u0430: " + msg); return; }
  var payload = await response.json();
  var result = normalizeAnalyzeResult(payload);

  events = result.events || [];
  logLines = Array.isArray(result.logLines) ? result.logLines : (Array.isArray(payload.logLines) ? payload.logLines : []);
  counterSeries = Array.isArray(result.counterSeries) ? result.counterSeries : [];

  var parsedTagEvents = Array.isArray(result.tagEvents) ? result.tagEvents : [];
  tagMarkers = parsedTagEvents.map(function(e) {
    return { timestamp: Number(e.timestamp), logLine: Number(e.logLine), text: String(e.text || "TAG"), step: Number(e.step) || 0 };
  }).filter(function(e) { return Number.isFinite(e.timestamp); });

  collectHighlightedLogLines(result.errorsByType || {});
  fileStatsTimeline = Array.isArray(result.fileStatsTimeline) ? result.fileStatsTimeline : [];
  taskStatsTimeline = Array.isArray(result.taskStatsTimeline) ? result.taskStatsTimeline : [];
  taskEvents = Array.isArray(result.taskEvents) ? result.taskEvents : [];
  configuredLeftRange = Number(payload.leftRange);
  configuredRightRange = Number(payload.rightRange);
  hasConfiguredRange = Boolean(payload.rangeConfigured) && Number.isFinite(configuredLeftRange) && Number.isFinite(configuredRightRange) && configuredLeftRange <= configuredRightRange;
  ensureTaskSelection();
  updateStats(result.errorStats || {}, result.errorsByType || {});
  renderLogLines();
  var bounds = findAddressBounds(events);
  minAddress = bounds[0]; maxAddress = bounds[1];
  resetViewport();
  stepRange.min = "0"; stepRange.max = String(events.length); stepRange.value = "0";
  setStep(0);
}

analyzeBtn.addEventListener("click", function() { analyze().catch(function(err) { alert("\u041e\u0448\u0438\u0431\u043a\u0430: " + err.message); }); });
if (browseBtn && analyzeFileInput) browseBtn.addEventListener("click", function() { analyzeFileInput.click(); });
if (analyzeFileInput) {
  analyzeFileInput.addEventListener("change", function() {
    droppedAnalyzeFile = null;
    var selected = getSelectedAnalyzeFile();
    setSelectedAnalyzeFile(selected || null);
  });
}
if (analyzePathInput) {
  analyzePathInput.addEventListener("input", function() { resetSelectedAnalyzeFile(); });
  analyzePathInput.addEventListener("dragenter", function(e) { e.preventDefault(); analyzePathInput.classList.add("drag-over"); });
  analyzePathInput.addEventListener("dragover", function(e) { e.preventDefault(); analyzePathInput.classList.add("drag-over"); });
  analyzePathInput.addEventListener("dragleave", function() { analyzePathInput.classList.remove("drag-over"); });
  analyzePathInput.addEventListener("drop", function(e) {
    e.preventDefault(); analyzePathInput.classList.remove("drag-over");
    var files = e.dataTransfer && e.dataTransfer.files;
    if (!files || files.length === 0) return;
    setSelectedAnalyzeFile(files[0]);
    analyzePathInput.value = "";
  });
}

playBtn.addEventListener("click", togglePlayback);
stepRange.addEventListener("input", function() { setStep(Number(stepRange.value)); });

if (sharedXAxisToggle) {
  sharedXAxisToggle.addEventListener("click", function() {
    setSharedAxisMode(counterAxisMode === "time" ? "step" : "time");
    counterViewMinX = null; counterViewMaxX = null; taskViewMinX = null; taskViewMaxX = null;
    drawStep(); renderHoverInfo(hoveredBlockIndex); drawStackGraph();
  });
}
if (taskGraphTabStack) taskGraphTabStack.addEventListener("click", function() {
  taskGraphMode = "stack"; taskGraphTabStack.classList.add("mode-tab-active");
  if (taskGraphTabLoad) taskGraphTabLoad.classList.remove("mode-tab-active"); drawStackGraph();
});
if (taskGraphTabLoad) taskGraphTabLoad.addEventListener("click", function() {
  taskGraphMode = "load"; taskGraphTabLoad.classList.add("mode-tab-active");
  if (taskGraphTabStack) taskGraphTabStack.classList.remove("mode-tab-active"); drawStackGraph();
});
if (tabFragmentation) tabFragmentation.addEventListener("click", function() { currentMode = "fragmentation"; updateModePanels(); drawStep(); });
if (tabStack) tabStack.addEventListener("click", function() { currentMode = "stack"; updateModePanels(); drawStackGraph(); });
if (tabLogErrors) tabLogErrors.addEventListener("click", function() { currentMode = "logErrors"; updateModePanels(); });
if (logFilterInput) logFilterInput.addEventListener("input", function() { renderLogLines(); });
if (appTitle) {
  appTitle.addEventListener("mouseenter", showBuildInfoTooltip);
  appTitle.addEventListener("mouseleave", hideBuildInfoTooltip);
  appTitle.addEventListener("focus", showBuildInfoTooltip);
  appTitle.addEventListener("blur", hideBuildInfoTooltip);
}

renderLogLines(); updateModePanels(); drawStep(); drawStackGraph();
loadBuildInfoTooltip();

canvas.addEventListener("wheel", function(event) {
  if (!events.length || maxAddress <= minAddress) return;
  event.preventDefault();
  var pos = getCanvasMousePosition(event);
  if (isInsideCounterGraph(pos.x, pos.y) && counterGraphScale) {
    if (event.ctrlKey || event.metaKey) {
      var zf = event.deltaY > 0 ? 1.1 : 0.9;
      var cv = counterCanvasXToValue(pos.x);
      if (Number.isFinite(cv)) { var span = Math.max(1, counterViewMaxX - counterViewMinX); var ns = Math.max(1, span * zf); var r = (cv - counterViewMinX) / span; counterViewMinX = cv - r * ns; counterViewMaxX = counterViewMinX + ns; }
    } else { panCounterViewport(event.deltaY / 600); }
    drawStep(); return;
  }
  var delta = event.deltaY;
  if (delta === 0) return;
  var shift = Math.round(getViewSize() * (delta / 1000));
  panViewport(shift === 0 ? (delta > 0 ? 1 : -1) : shift);
  hoveredBlockIndex = -1; drawStep(); renderHoverInfo(-1);
}, { passive: false });

canvas.addEventListener("dblclick", function() {
  if (!events.length || maxAddress <= minAddress) return;
  resetViewport(); counterViewMinX = null; counterViewMaxX = null;
  hoveredBlockIndex = -1; drawStep(); renderHoverInfo(-1);
});

canvas.addEventListener("mousedown", function(event) {
  if (event.button !== 0 || !events.length) return;
  var pos = getCanvasMousePosition(event);
  if (!isInsideMemoryBar(pos.x, pos.y) && !isInsideCounterGraph(pos.x, pos.y)) return;
  isSelectingZoom = true;
  zoomSelectionTarget = isInsideCounterGraph(pos.x, pos.y) ? "counter" : "memory";
  selectionStartX = pos.x; selectionCurrentX = pos.x;
  hoveredBlockIndex = -1; drawStep(); renderHoverInfo(-1);
});

canvas.addEventListener("mousemove", function(event) {
  var pos = getCanvasMousePosition(event);
  if (isSelectingZoom) { selectionCurrentX = pos.x; drawStep(); return; }
  if (isInsideCounterGraph(pos.x, pos.y) && counterHitPoints.length > 0) {
    var nextPoint = -1, bestDist = Infinity;
    counterHitPoints.forEach(function(p, idx) { var d = Math.hypot(p.x - pos.x, p.y - pos.y); if (d <= p.radius && d < bestDist) { bestDist = d; nextPoint = idx; } });
    if (nextPoint !== hoveredCounterPoint) { hoveredCounterPoint = nextPoint; drawStep(); if (nextPoint < 0) renderHoverInfo(hoveredBlockIndex); }
    return;
  }
  var nextIndex = -1;
  for (var i = renderedBlocks.length - 1; i >= 0; i--) {
    var b = renderedBlocks[i];
    if (pos.x >= b.x && pos.x <= b.x + b.w && pos.y >= b.y && pos.y <= b.y + b.h) { nextIndex = i; break; }
  }
  if (nextIndex !== hoveredBlockIndex) { hoveredBlockIndex = nextIndex; drawStep(); renderHoverInfo(hoveredBlockIndex); }
});

canvas.addEventListener("click", function(event) {
  if (Date.now() < suppressCanvasClickUntil) return;
  var pos = getCanvasMousePosition(event);
  if (isInsideCounterGraph(pos.x, pos.y) && counterHitPoints.length > 0) {
    for (var i = 0; i < counterHitPoints.length; i++) { var p = counterHitPoints[i]; if (Math.hypot(p.x - pos.x, p.y - pos.y) <= p.radius && p.logLine > 0) { scrollToLogLine(p.logLine); return; } }
  }
  for (var j = renderedBlocks.length - 1; j >= 0; j--) {
    var b = renderedBlocks[j];
    if (pos.x >= b.x && pos.x <= b.x + b.w && pos.y >= b.y && pos.y <= b.y + b.h) { if (b.logLine > 0) scrollToLogLine(b.logLine); return; }
  }
});

window.addEventListener("mouseup", function() {
  if (!isSelectingZoom) return;
  isSelectingZoom = false;
  var w = Math.abs(selectionCurrentX - selectionStartX);
  if (w >= ZOOM_SELECTION_MIN_PX) {
    if (zoomSelectionTarget === "counter") {
      var sx = counterCanvasXToValue(Math.min(selectionStartX, selectionCurrentX));
      var ex = counterCanvasXToValue(Math.max(selectionStartX, selectionCurrentX));
      if (Number.isFinite(sx) && Number.isFinite(ex) && ex > sx) { counterViewMinX = sx; counterViewMaxX = ex; }
    } else {
      setViewport(xToAddress(Math.min(selectionStartX, selectionCurrentX)), xToAddress(Math.max(selectionStartX, selectionCurrentX)));
      suppressCanvasClickUntil = Date.now() + 250;
    }
  }
  drawStep(); renderHoverInfo(-1); zoomSelectionTarget = "";
});

canvas.addEventListener("mouseleave", function() {
  if (isSelectingZoom) return;
  if (hoveredCounterPoint !== -1) hoveredCounterPoint = -1;
  hoveredBlockIndex = -1; drawStep(); renderHoverInfo(-1);
});

function getStackMousePosition(event) {
  var rect = stackCanvas.getBoundingClientRect();
  return { x: event.clientX - rect.left, y: event.clientY - rect.top };
}

stackCanvas.addEventListener("wheel", function(event) {
  if (!taskGraphScale) return;
  event.preventDefault();
  var pos = getStackMousePosition(event);
  if (!isInsideStackGraph(pos.x, pos.y)) return;
  if (event.ctrlKey || event.metaKey) {
    var zf = event.deltaY > 0 ? 1.1 : 0.9;
    var center = stackCanvasXToValue(pos.x);
    if (Number.isFinite(center)) { var span = Math.max(1, taskViewMaxX - taskViewMinX); var ns = Math.max(1, span * zf); var r = (center - taskViewMinX) / span; taskViewMinX = center - r * ns; taskViewMaxX = taskViewMinX + ns; }
  } else { panStackViewport(event.deltaY / 600); }
  drawStackGraph();
}, { passive: false });

stackCanvas.addEventListener("dblclick", function() { taskViewMinX = null; taskViewMaxX = null; drawStackGraph(); });

stackCanvas.addEventListener("mousedown", function(event) {
  if (event.button !== 0 || !taskGraphScale) return;
  var pos = getStackMousePosition(event);
  if (!isInsideStackGraph(pos.x, pos.y)) return;
  isSelectingStackZoom = true; stackSelectionStartX = pos.x; stackSelectionCurrentX = pos.x; drawStackGraph();
});

stackCanvas.addEventListener("mousemove", function(event) {
  var pos = getStackMousePosition(event);
  if (isSelectingStackZoom) { stackSelectionCurrentX = pos.x; drawStackGraph(); return; }
  var next = -1, best = Infinity;
  for (var i = 0; i < taskHitPoints.length; i++) {
    var d = Math.hypot(taskHitPoints[i].x - pos.x, taskHitPoints[i].y - pos.y);
    if (d <= taskHitPoints[i].radius && d < best) { best = d; next = i; }
  }
  if (next !== hoveredTaskPoint) { hoveredTaskPoint = next; drawStackGraph(); }
});

stackCanvas.addEventListener("click", function(event) {
  var pos = getStackMousePosition(event);
  if (!isInsideStackGraph(pos.x, pos.y)) return;
  for (var i = 0; i < taskHitPoints.length; i++) {
    if (Math.hypot(taskHitPoints[i].x - pos.x, taskHitPoints[i].y - pos.y) <= taskHitPoints[i].radius) {
      var ll = Number(taskHitPoints[i].event && taskHitPoints[i].event.logLine);
      if (ll > 0) scrollToLogLine(ll); return;
    }
  }
});

stackCanvas.addEventListener("mouseleave", function() {
  if (isSelectingStackZoom) return;
  if (hoveredTaskPoint !== -1) { hoveredTaskPoint = -1; drawStackGraph(); }
});

window.addEventListener("mouseup", function() {
  if (!isSelectingStackZoom) return;
  isSelectingStackZoom = false;
  var w = Math.abs(stackSelectionCurrentX - stackSelectionStartX);
  if (w >= ZOOM_SELECTION_MIN_PX) {
    var s = stackCanvasXToValue(Math.min(stackSelectionStartX, stackSelectionCurrentX));
    var e = stackCanvasXToValue(Math.max(stackSelectionStartX, stackSelectionCurrentX));
    if (Number.isFinite(s) && Number.isFinite(e) && e > s) { taskViewMinX = s; taskViewMaxX = e; }
  }
  drawStackGraph();
});

window.addEventListener("resize", function() { drawStep(); drawStackGraph(); });







