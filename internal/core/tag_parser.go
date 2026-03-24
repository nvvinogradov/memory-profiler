package core

import (
	"strconv"
	"strings"
)

// TagEventParser парсит строки тегов в структурированные события тегов.
type TagEventParser interface {
	ParseLine(line string, logLine int) (TagEvent, bool)
}

type tagParser struct{}

// NewDefaultTagEventParser возвращает парсер тегов по умолчанию.
func NewDefaultTagEventParser() TagEventParser {
	return &tagParser{}
}

func (p *tagParser) ParseLine(line string, logLine int) (TagEvent, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "[TAG]") {
		return TagEvent{}, false
	}
	payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "[TAG]"))
	parts := strings.SplitN(payload, ";", 2)
	if len(parts) != 2 {
		return TagEvent{}, false
	}

	timestamp, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if err != nil {
		return TagEvent{}, false
	}

	return TagEvent{
		Timestamp: timestamp,
		Text:      strings.TrimSpace(parts[1]),
		LogLine:   logLine,
	}, true
}
