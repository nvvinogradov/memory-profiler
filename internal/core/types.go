package core

import "fmt"

// FunctionType определяет тип операции с памятью в логе.
type FunctionType int

const (
	// FunctionMalloc обозначает событие выделения памяти.
	FunctionMalloc FunctionType = iota + 1
	// FunctionFree обозначает событие освобождения памяти.
	FunctionFree
)

// MemoryFunction описывает распарсенную операцию с памятью из лога.
type MemoryFunction struct {
	Type             FunctionType `json:"type"`
	Timestamp        int64        `json:"timestamp"`
	CallID           int64        `json:"callId"`
	FileID           string       `json:"fileId"`
	Line             int64        `json:"line"`
	SourceFile       string       `json:"sourceFile,omitempty"`
	SourceFunction   string       `json:"sourceFunction,omitempty"`
	SourceAmbiguous  bool         `json:"sourceAmbiguous,omitempty"`
	SourceCandidates []string     `json:"sourceCandidates,omitempty"`
	LogLine          int          `json:"logLine"`
	Address          uint64       `json:"address"`
	Size             int64        `json:"size"`
	Raw              string       `json:"raw"`
}

func (m MemoryFunction) String() string {
	loc := m.locationString()
	switch m.Type {
	case FunctionMalloc:
		return fmt.Sprintf("[MEM] [%08d] malloc C:%d, %s, S:%d, A:0x%08X",
			m.Timestamp, m.CallID, loc, m.Size, m.Address)
	case FunctionFree:
		return fmt.Sprintf("[MEM] [%08d] free C:%d, %s, A:0x%08X",
			m.Timestamp, m.CallID, loc, m.Address)
	default:
		return m.Raw
	}
}

func (m MemoryFunction) locationString() string {
	if m.SourceFile != "" {
		base := fmt.Sprintf("%s:%d", m.SourceFile, m.Line)
		if m.SourceFunction != "" {
			base = fmt.Sprintf("%s:%d (%s)", m.SourceFile, m.Line, m.SourceFunction)
		}
		if m.SourceAmbiguous {
			return "[AMBIGUOUS] " + base
		}
		return base
	}
	return fmt.Sprintf("FI:%s L:%d", m.FileID, m.Line)
}

// AnalyzeResult содержит все данные, полученные в результате анализа.
type AnalyzeResult struct {
	Events              []MemoryFunction        `json:"events"`
	TaskEvents          []TaskEvent             `json:"taskEvents"`
	TagEvents           []TagEvent              `json:"tagEvents"`
	ErrorsByType        map[string][]ErrorEntry `json:"errorsByType"`
	ErrorStats          map[string]int          `json:"errorStats"`
	LogLines            []string                `json:"logLines"`
	AddressTimeline     map[uint64][]int        `json:"addressTimeline"`
	CurrentAllocations  map[uint64]MemorySlot   `json:"currentAllocations"`
	FragmentationBlocks []MemorySlot            `json:"fragmentationBlocks"`
	FileStatsTimeline   [][]FileStepStat        `json:"fileStatsTimeline"`
	TaskStatsTimeline   [][]TaskStepStat        `json:"taskStatsTimeline"`
	CounterSeries       []CounterPoint          `json:"counterSeries"`
}

// ErrorEntry представляет проблемную строку лога, обнаруженную при анализе.
type ErrorEntry struct {
	LogLine int    `json:"logLine"`
	Message string `json:"message"`
}

// MemorySlot представляет выделенный блок памяти.
type MemorySlot struct {
	Address uint64 `json:"address"`
	Size    int64  `json:"size"`
}

// CounterPoint связывает порядок события со значениями счетчика и времени.
type CounterPoint struct {
	Step      int   `json:"step"`
	Timestamp int64 `json:"timestamp"`
	Counter   int64 `json:"counter"`
	LogLine   int   `json:"logLine"`
}

// FileStepStat хранит счетчики памяти по файлу на шаге таймлайна.
type FileStepStat struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	FileID       string `json:"fileId,omitempty"`
	SourceFile   string `json:"sourceFile,omitempty"`
	CurrentBytes int64  `json:"currentBytes"`
	MallocCount  int64  `json:"mallocCount"`
	FreeCount    int64  `json:"freeCount"`
}

// TaskEvent представляет распарсенную запись [TASK] из потока лога.
type TaskEvent struct {
	Name           string `json:"name"`
	Status         string `json:"status"`
	FreeStackBytes int64  `json:"freeStackBytes"`
	MaxStackBytes  int64  `json:"maxStackBytes"`
	LoadPercent    int64  `json:"loadPercent"`
	LogLine        int    `json:"logLine"`
	Raw            string `json:"raw"`
}

// TaskStepStat хранит метрики задачи на шаге таймлайна.
type TaskStepStat struct {
	Name           string `json:"name"`
	Status         string `json:"status"`
	FreeStackBytes int64  `json:"freeStackBytes"`
	MaxStackBytes  int64  `json:"maxStackBytes"`
	LoadPercent    int64  `json:"loadPercent"`
	LogLine        int    `json:"logLine"`
}

// TagEvent представляет распарсенный маркер [TAG], связанный со строкой лога.
type TagEvent struct {
	Timestamp int64  `json:"timestamp"`
	Text      string `json:"text"`
	LogLine   int    `json:"logLine"`
	Step      int    `json:"step"`
}
