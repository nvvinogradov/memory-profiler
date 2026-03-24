package core

import (
	"strconv"
	"strings"
)

// TaskEventParser парсит строки телеметрии задач в структурированные события.
type TaskEventParser interface {
	ParseLine(line string, logLine int) (TaskEvent, bool)
}

// NewDefaultTaskEventParser возвращает парсер событий задач по умолчанию.
func NewDefaultTaskEventParser() TaskEventParser {
	return &taskParser{}
}

type taskParser struct{}

func (p *taskParser) ParseLine(line string, logLine int) (TaskEvent, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "[TASK]") {
		return TaskEvent{}, false
	}
	payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "[TASK]"))
	parts := strings.Split(payload, ";")
	if len(parts) != 4 && len(parts) != 5 {
		return TaskEvent{}, false
	}

	freeStackBytes, err := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
	if err != nil {
		return TaskEvent{}, false
	}

	maxStackBytes := int64(0)
	loadIdx := 3
	if len(parts) == 5 {
		parsedMaxStackBytes, maxErr := strconv.ParseInt(strings.TrimSpace(parts[3]), 10, 64)
		if maxErr != nil {
			return TaskEvent{}, false
		}
		maxStackBytes = parsedMaxStackBytes
		loadIdx = 4
	}
	loadPercent, err := strconv.ParseInt(strings.TrimSpace(parts[loadIdx]), 10, 64)
	if err != nil {
		return TaskEvent{}, false
	}

	return TaskEvent{
		Name:           strings.TrimSpace(parts[0]),
		Status:         strings.TrimSpace(parts[1]),
		FreeStackBytes: freeStackBytes,
		MaxStackBytes:  maxStackBytes,
		LoadPercent:    loadPercent,
		LogLine:        logLine,
		Raw:            line,
	}, true
}
