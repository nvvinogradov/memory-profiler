// Package core реализует парсинг и анализ логов профайлера памяти.
package core

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// Analyzer парсит лог-файлы памяти и вычисляет метрики анализа.
type Analyzer struct {
	LeftRange      uint64
	RightRange     uint64
	enabledChecks  map[string]bool
	parseTasks     bool
	parser         MemoryEventParser
	taskParser     TaskEventParser
	tagParser      TagEventParser
	sourceResolver *SourceResolver
}

type allocationOwner struct {
	fileKey string
	size    int64
}

type mutableFileStepStat struct {
	Key          string
	Name         string
	FileID       string
	SourceFile   string
	CurrentBytes int64
	MallocCount  int64
	FreeCount    int64
}

type mutableTaskStepStat struct {
	Name           string
	Status         string
	FreeStackBytes int64
	MaxStackBytes  int64
	LoadPercent    int64
	LogLine        int
}

// NewAnalyzer создает Analyzer с заданными проверками диапазона адресов и парсерами.
func NewAnalyzer(leftRange uint64, rightRange uint64, errorChecks []string, parser MemoryEventParser, parseTasks bool, sourceResolvers ...*SourceResolver) *Analyzer {
	if parser == nil {
		parser = NewDefaultMemoryEventParser()
	}
	analyzer := &Analyzer{
		LeftRange:     leftRange,
		RightRange:    rightRange,
		enabledChecks: BuildEnabledErrorChecks(errorChecks),
		parseTasks:    parseTasks,
		parser:        parser,
		taskParser:    NewDefaultTaskEventParser(),
		tagParser:     NewDefaultTagEventParser(),
	}
	if len(sourceResolvers) > 0 {
		analyzer.sourceResolver = sourceResolvers[0]
	}
	return analyzer
}

// ParseFile читает лог-файл и возвращает события памяти/задач/тегов и невалидные строки.
func (a *Analyzer) ParseFile(path string) ([]MemoryFunction, []TaskEvent, []TagEvent, []ErrorEntry, []string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	defer func() {
		_ = file.Close()
	}()

	parsed := make([]MemoryFunction, 0, 256)
	taskEvents := make([]TaskEvent, 0, 256)
	tagEvents := make([]TagEvent, 0, 64)
	badLines := make([]ErrorEntry, 0)
	logLines := make([]string, 0, 256)

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		logLines = append(logLines, line)
		fn, ok := a.parser.ParseLine(line, lineNumber)
		if !ok {
			if a.parseTasks && a.taskParser != nil {
				if taskEvent, taskOk := a.taskParser.ParseLine(line, lineNumber); taskOk {
					taskEvents = append(taskEvents, taskEvent)
					continue
				}
			}
			if a.tagParser != nil {
				if tagEvent, tagOk := a.tagParser.ParseLine(line, lineNumber); tagOk {
					tagEvents = append(tagEvents, tagEvent)
					continue
				}
			}
			badLines = append(badLines, ErrorEntry{
				LogLine: lineNumber,
				Message: line,
			})
			continue
		}
		shouldResolveSource := fn.FileID != "0" || fn.Line != 0
		if a.sourceResolver != nil && shouldResolveSource {
			if sourceFile, sourceFunction, sourceCandidates, sourceAmbiguous, resolved := a.sourceResolver.ResolveDetailed(fn.FileID, fn.Line); resolved {
				fn.SourceFile = sourceFile
				fn.SourceFunction = sourceFunction
				fn.SourceAmbiguous = sourceAmbiguous
				fn.SourceCandidates = sourceCandidates
			}
		}
		parsed = append(parsed, fn)
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, nil, nil, nil, err
	}
	return parsed, taskEvents, tagEvents, badLines, logLines, nil
}

// Analyze проверяет распарсенные события и строит агрегированные таймлайны и отчеты об ошибках.
func (a *Analyzer) Analyze(events []MemoryFunction, taskEvents []TaskEvent, tagEvents []TagEvent, badLines []ErrorEntry, logLines []string) AnalyzeResult {
	errorsByType := make(map[string][]ErrorEntry)
	for _, key := range AllErrorTypes() {
		if !a.isCheckEnabled(key) {
			continue
		}
		if key == ErrorInvalidLines {
			errorsByType[key] = append([]ErrorEntry(nil), badLines...)
			continue
		}
		errorsByType[key] = []ErrorEntry{}
	}

	byAddress := make(map[uint64][]MemoryFunction)
	for _, event := range events {
		byAddress[event.Address] = append(byAddress[event.Address], event)
	}

	recalculated := make([]MemoryFunction, len(events))
	copy(recalculated, events)
	for i := range recalculated {
		if recalculated[i].Type != FunctionFree {
			continue
		}
		seq := byAddress[recalculated[i].Address]
		seqIndex := indexInAddressSequence(recalculated[i], seq)
		if seqIndex <= 0 {
			a.appendError(errorsByType, ErrorFreeSizeUnknown, ErrorEntry{
				LogLine: recalculated[i].LogLine,
				Message: recalculated[i].String(),
			})
			continue
		}
		prev := seq[seqIndex-1]
		if prev.Type != FunctionMalloc {
			a.appendError(errorsByType, ErrorFreeSizeUnknown, ErrorEntry{
				LogLine: recalculated[i].LogLine,
				Message: recalculated[i].String(),
			})
			continue
		}
		recalculated[i].Size = prev.Size
	}

	addressTimeline := make(map[uint64][]int)
	currentAllocations := make(map[uint64]MemorySlot)
	fileStats := make(map[string]*mutableFileStepStat)
	allocatedOwners := make(map[uint64]allocationOwner)
	fileStatsTimeline := make([][]FileStepStat, 0, len(recalculated)+1)
	fileStatsTimeline = append(fileStatsTimeline, snapshotFileStats(fileStats))

	for _, event := range recalculated {
		fileStat := ensureFileStat(fileStats, event)

		if event.Type == FunctionFree && event.Address == 0 {
			a.appendError(errorsByType, ErrorFreeNull, ErrorEntry{
				LogLine: event.LogLine,
				Message: event.String(),
			})
		}
		if event.Type == FunctionMalloc && event.Address == 0 {
			a.appendError(errorsByType, ErrorMallocNull, ErrorEntry{
				LogLine: event.LogLine,
				Message: event.String(),
			})
		}
		if event.Type == FunctionFree && (event.Address < a.LeftRange || event.Address > a.RightRange) {
			a.appendError(errorsByType, ErrorFreeOutOfBounds, ErrorEntry{
				LogLine: event.LogLine,
				Message: event.String(),
			})
		}

		if event.Type == FunctionMalloc {
			fileStat.MallocCount++
			if _, exists := currentAllocations[event.Address]; exists && event.Address != 0 {
				a.appendError(errorsByType, ErrorDoubleMalloc, ErrorEntry{
					LogLine: event.LogLine,
					Message: event.String(),
				})
			}

			if event.Address != 0 {
				if prevOwner, exists := allocatedOwners[event.Address]; exists {
					if prevStat, ok := fileStats[prevOwner.fileKey]; ok {
						prevStat.CurrentBytes -= prevOwner.size
						if prevStat.CurrentBytes < 0 {
							prevStat.CurrentBytes = 0
						}
					}
				}
			}

			currentAllocations[event.Address] = MemorySlot{Address: event.Address, Size: event.Size}
			addressTimeline[event.Address] = append(addressTimeline[event.Address], 1)

			if event.Address != 0 && event.Size > 0 {
				fileStat.CurrentBytes += event.Size
				allocatedOwners[event.Address] = allocationOwner{fileKey: fileStat.Key, size: event.Size}
			}
		} else {
			fileStat.FreeCount++
			if _, exists := currentAllocations[event.Address]; !exists {
				a.appendError(errorsByType, ErrorFreeNoAlloc, ErrorEntry{
					LogLine: event.LogLine,
					Message: event.String(),
				})
				if countOpenByTimeline(addressTimeline[event.Address]) <= 0 {
					a.appendError(errorsByType, ErrorDoubleFree, ErrorEntry{
						LogLine: event.LogLine,
						Message: event.String(),
					})
				}
			} else {
				delete(currentAllocations, event.Address)
			}
			addressTimeline[event.Address] = append(addressTimeline[event.Address], -1)

			if prevOwner, exists := allocatedOwners[event.Address]; exists {
				if prevStat, ok := fileStats[prevOwner.fileKey]; ok {
					prevStat.CurrentBytes -= prevOwner.size
					if prevStat.CurrentBytes < 0 {
						prevStat.CurrentBytes = 0
					}
				}
				delete(allocatedOwners, event.Address)
			}
		}

		fileStatsTimeline = append(fileStatsTimeline, snapshotFileStats(fileStats))
	}
	taskStatsTimeline := buildTaskStatsTimeline(recalculated, taskEvents)

	stats := make(map[string]int, len(errorsByType))
	for k, v := range errorsByType {
		stats[k] = len(v)
	}

	blocks := make([]MemorySlot, 0, len(currentAllocations))
	for _, slot := range currentAllocations {
		if slot.Address == 0 || slot.Size <= 0 {
			continue
		}
		blocks = append(blocks, slot)
	}
	sort.Slice(blocks, func(i, j int) bool {
		return blocks[i].Address < blocks[j].Address
	})

	counterSeries := buildCounterSeries(recalculated)
	computeTagSteps(recalculated, tagEvents)

	return AnalyzeResult{
		Events:              recalculated,
		TaskEvents:          taskEvents,
		TagEvents:           tagEvents,
		ErrorsByType:        errorsByType,
		ErrorStats:          stats,
		LogLines:            logLines,
		AddressTimeline:     addressTimeline,
		CurrentAllocations:  currentAllocations,
		FragmentationBlocks: blocks,
		FileStatsTimeline:   fileStatsTimeline,
		TaskStatsTimeline:   taskStatsTimeline,
		CounterSeries:       counterSeries,
	}
}

func buildCounterSeries(events []MemoryFunction) []CounterPoint {
	points := make([]CounterPoint, 0, len(events))
	for i, e := range events {
		points = append(points, CounterPoint{
			Step:      i + 1,
			Timestamp: e.Timestamp,
			Counter:   e.CallID,
			LogLine:   e.LogLine,
		})
	}
	return points
}

func computeTagSteps(events []MemoryFunction, tags []TagEvent) {
	eventLogLines := make([]int, len(events))
	for i, e := range events {
		eventLogLines[i] = e.LogLine
	}
	for i := range tags {
		tags[i].Step = findStepForLogLine(tags[i].LogLine, eventLogLines)
	}
}

func findStepForLogLine(logLine int, eventLogLines []int) int {
	if logLine <= 0 || len(eventLogLines) == 0 {
		return 0
	}
	left, right := 0, len(eventLogLines)-1
	answer := len(eventLogLines)
	for left <= right {
		mid := left + (right-left)/2
		if eventLogLines[mid] >= logLine {
			answer = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return answer + 1
}

func ensureFileStat(fileStats map[string]*mutableFileStepStat, event MemoryFunction) *mutableFileStepStat {
	key, name, fileID, sourceFile := fileStatIdentity(event)
	if existing, ok := fileStats[key]; ok {
		return existing
	}
	next := &mutableFileStepStat{
		Key:        key,
		Name:       name,
		FileID:     fileID,
		SourceFile: sourceFile,
	}
	fileStats[key] = next
	return next
}

func fileStatIdentity(event MemoryFunction) (key string, name string, fileID string, sourceFile string) {
	trimmedFileID := event.FileID
	if event.SourceFile != "" {
		return "source:" + event.SourceFile, event.SourceFile, trimmedFileID, event.SourceFile
	}
	if trimmedFileID != "" {
		return "fi:" + trimmedFileID, trimmedFileID, trimmedFileID, ""
	}
	return "unknown", "unknown", "", ""
}

func snapshotFileStats(fileStats map[string]*mutableFileStepStat) []FileStepStat {
	if len(fileStats) == 0 {
		return []FileStepStat{}
	}

	snapshot := make([]FileStepStat, 0, len(fileStats))
	for _, entry := range fileStats {
		if entry.CurrentBytes == 0 && entry.MallocCount == 0 && entry.FreeCount == 0 {
			continue
		}
		snapshot = append(snapshot, FileStepStat{
			Key:          entry.Key,
			Name:         entry.Name,
			FileID:       entry.FileID,
			SourceFile:   entry.SourceFile,
			CurrentBytes: entry.CurrentBytes,
			MallocCount:  entry.MallocCount,
			FreeCount:    entry.FreeCount,
		})
	}

	sort.Slice(snapshot, func(i, j int) bool {
		if snapshot[i].CurrentBytes != snapshot[j].CurrentBytes {
			return snapshot[i].CurrentBytes > snapshot[j].CurrentBytes
		}
		if snapshot[i].MallocCount != snapshot[j].MallocCount {
			return snapshot[i].MallocCount > snapshot[j].MallocCount
		}
		return snapshot[i].Name < snapshot[j].Name
	})
	return snapshot
}

func buildTaskStatsTimeline(events []MemoryFunction, taskEvents []TaskEvent) [][]TaskStepStat {
	timeline := make([][]TaskStepStat, 0, len(events)+1)
	taskStats := make(map[string]*mutableTaskStepStat)
	taskIdx := 0

	timeline = append(timeline, snapshotTaskStats(taskStats))

	for _, event := range events {
		for taskIdx < len(taskEvents) && taskEvents[taskIdx].LogLine <= event.LogLine {
			applyTaskEvent(taskStats, taskEvents[taskIdx])
			taskIdx++
		}
		timeline = append(timeline, snapshotTaskStats(taskStats))
	}

	if taskIdx < len(taskEvents) && len(timeline) > 0 {
		for ; taskIdx < len(taskEvents); taskIdx++ {
			applyTaskEvent(taskStats, taskEvents[taskIdx])
		}
		timeline[len(timeline)-1] = snapshotTaskStats(taskStats)
	}

	return timeline
}

func applyTaskEvent(taskStats map[string]*mutableTaskStepStat, event TaskEvent) {
	name := event.Name
	if name == "" {
		name = "unknown"
	}

	entry, exists := taskStats[name]
	if !exists {
		entry = &mutableTaskStepStat{Name: name}
		taskStats[name] = entry
	}

	entry.Status = event.Status
	entry.FreeStackBytes = event.FreeStackBytes
	if event.MaxStackBytes > 0 {
		entry.MaxStackBytes = event.MaxStackBytes
	}
	entry.LoadPercent = event.LoadPercent
	entry.LogLine = event.LogLine
}

func snapshotTaskStats(taskStats map[string]*mutableTaskStepStat) []TaskStepStat {
	if len(taskStats) == 0 {
		return []TaskStepStat{}
	}

	snapshot := make([]TaskStepStat, 0, len(taskStats))
	for _, entry := range taskStats {
		snapshot = append(snapshot, TaskStepStat{
			Name:           entry.Name,
			Status:         entry.Status,
			FreeStackBytes: entry.FreeStackBytes,
			MaxStackBytes:  entry.MaxStackBytes,
			LoadPercent:    entry.LoadPercent,
			LogLine:        entry.LogLine,
		})
	}

	sort.Slice(snapshot, func(i, j int) bool {
		if snapshot[i].FreeStackBytes != snapshot[j].FreeStackBytes {
			return snapshot[i].FreeStackBytes < snapshot[j].FreeStackBytes
		}
		return snapshot[i].Name < snapshot[j].Name
	})
	return snapshot
}

func indexInAddressSequence(target MemoryFunction, seq []MemoryFunction) int {
	for i, current := range seq {
		if current.Timestamp == target.Timestamp &&
			current.CallID == target.CallID &&
			current.FileID == target.FileID &&
			current.Line == target.Line &&
			current.LogLine == target.LogLine &&
			current.Address == target.Address &&
			current.Type == target.Type {
			return i
		}
	}
	return -1
}

func countOpenByTimeline(steps []int) int {
	total := 0
	for _, value := range steps {
		total += value
	}
	return total
}

// FormatErrorsForCLI преобразует сгруппированные ошибки анализа в читаемый CLI-отчет.
func FormatErrorsForCLI(result AnalyzeResult) string {
	order := AllErrorTypes()

	out := ""
	for _, key := range order {
		items := result.ErrorsByType[key]
		if len(items) == 0 {
			continue
		}
		out += fmt.Sprintf("\n=== %s (%d) ===\n", key, len(items))
		for _, line := range items {
			if line.LogLine > 0 {
				out += fmt.Sprintf("[log:%d] %s\n", line.LogLine, line.Message)
				continue
			}
			out += line.Message + "\n"
		}
	}
	if out == "" {
		return "No errors found.\n"
	}
	return out
}

func (a *Analyzer) isCheckEnabled(check string) bool {
	return a.enabledChecks[check]
}

func (a *Analyzer) appendError(errorsByType map[string][]ErrorEntry, key string, entry ErrorEntry) {
	if !a.isCheckEnabled(key) {
		return
	}
	errorsByType[key] = append(errorsByType[key], entry)
}
