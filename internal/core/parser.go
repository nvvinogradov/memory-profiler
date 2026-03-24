package core

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// ParserFormatMem задает формат парсера по умолчанию для строк [MEM].
const ParserFormatMem = "mem"

// MemoryEventParser парсит сырую строку лога в событие памяти.
type MemoryEventParser interface {
	ParseLine(line string, logLine int) (MemoryFunction, bool)
}

// NewDefaultMemoryEventParser возвращает парсер событий памяти по умолчанию.
func NewDefaultMemoryEventParser() MemoryEventParser {
	return &memParser{}
}

// NewMemoryEventParser создает парсер для запрошенного формата.
func NewMemoryEventParser(format string) (MemoryEventParser, error) {
	switch normalizeParserFormat(format) {
	case ParserFormatMem:
		return &memParser{}, nil
	default:
		return nil, errors.New("unsupported parser format: " + format)
	}
}

// IsSupportedParserFormat сообщает, поддерживается ли указанный формат парсера.
func IsSupportedParserFormat(format string) bool {
	return normalizeParserFormat(format) == ParserFormatMem
}

func normalizeParserFormat(format string) string {
	key := strings.TrimSpace(strings.ToLower(format))
	if key == "" || key == "mem" {
		return ParserFormatMem
	}
	return key
}

var (
	memMallocPattern = regexp.MustCompile(`^\[MEM\]\s+(\d+);M;(\d+);((?:0x)?[0-9A-Fa-f]+);(\d+);([^;]+);(\d+)$`)
	memFreePattern   = regexp.MustCompile(`^\[MEM\]\s+(\d+);F;(\d+);((?:0x)?[0-9A-Fa-f]+);([^;]+);(\d+)$`)
)

type memParser struct{}

func (p *memParser) ParseLine(line string, logLine int) (MemoryFunction, bool) {
	if match := memMallocPattern.FindStringSubmatch(line); match != nil {
		timestamp, err1 := strconv.ParseInt(match[1], 10, 64)
		callID, err2 := strconv.ParseInt(match[2], 10, 64)
		address, err3 := parseHexAddress(match[3])
		size, err4 := strconv.ParseInt(match[4], 10, 64)
		lineNo, err5 := strconv.ParseInt(match[6], 10, 64)
		if err := errors.Join(err1, err2, err3, err4, err5); err != nil {
			return MemoryFunction{}, false
		}
		return MemoryFunction{
			Type:      FunctionMalloc,
			Timestamp: timestamp,
			CallID:    callID,
			FileID:    strings.TrimSpace(match[5]),
			Line:      lineNo,
			LogLine:   logLine,
			Address:   address,
			Size:      size,
			Raw:       line,
		}, true
	}

	if match := memFreePattern.FindStringSubmatch(line); match != nil {
		timestamp, err1 := strconv.ParseInt(match[1], 10, 64)
		callID, err2 := strconv.ParseInt(match[2], 10, 64)
		address, err3 := parseHexAddress(match[3])
		lineNo, err4 := strconv.ParseInt(match[5], 10, 64)
		if err := errors.Join(err1, err2, err3, err4); err != nil {
			return MemoryFunction{}, false
		}
		return MemoryFunction{
			Type:      FunctionFree,
			Timestamp: timestamp,
			CallID:    callID,
			FileID:    strings.TrimSpace(match[4]),
			Line:      lineNo,
			LogLine:   logLine,
			Address:   address,
			Size:      0,
			Raw:       line,
		}, true
	}

	return MemoryFunction{}, false
}

func parseHexAddress(value string) (uint64, error) {
	trimmed := strings.TrimSpace(value)
	trimmed = strings.TrimPrefix(trimmed, "0x")
	trimmed = strings.TrimPrefix(trimmed, "0X")
	return strconv.ParseUint(trimmed, 16, 64)
}
