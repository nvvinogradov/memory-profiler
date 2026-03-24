package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func applyRangeFromMapFile(cfg *ProfilerConfig) error {
	if cfg == nil || strings.TrimSpace(cfg.MapFile) == "" {
		return nil
	}

	left, right, found, err := extractHeapRangeFromMap(cfg.MapFile, cfg.HeapSymbols)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	cfg.Params.LeftRange = left
	cfg.Params.RightRange = right
	return nil
}

func extractHeapRangeFromMap(path string, symbols []string) (start uint64, right uint64, ok bool, err error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, false, fmt.Errorf("map_file open failed: %w", err)
	}
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	needles := normalizeHeapSymbols(symbols)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		section := fields[0]
		if !matchesHeapSymbol(section, needles) {
			continue
		}

		s, perr := strconv.ParseUint(fields[1], 0, 64)
		if perr != nil {
			continue
		}
		sz, perr := strconv.ParseUint(fields[2], 0, 64)
		if perr != nil {
			continue
		}

		r := s + sz
		if r < s {
			return 0, 0, false, fmt.Errorf("map_file range overflow for section %q", section)
		}
		return s, r, true, nil
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, false, fmt.Errorf("map_file read failed: %w", err)
	}

	return 0, 0, false, nil
}

func normalizeHeapSymbols(symbols []string) []string {
	result := make([]string, 0, len(symbols))
	seen := make(map[string]bool, len(symbols))
	for _, symbol := range symbols {
		normalized := normalizeHeapSymbol(symbol)
		if normalized == "" || seen[normalized] {
			continue
		}
		seen[normalized] = true
		result = append(result, normalized)
	}
	if len(result) == 0 {
		return []string{"heap_main"}
	}
	return result
}

func normalizeHeapSymbol(value string) string {
	s := strings.TrimSpace(strings.ToLower(value))
	s = strings.TrimLeft(s, ".")
	return s
}

func matchesHeapSymbol(section string, symbols []string) bool {
	normalizedSection := normalizeHeapSymbol(section)
	if normalizedSection == "" {
		return false
	}
	for _, symbol := range symbols {
		if strings.Contains(normalizedSection, symbol) {
			return true
		}
	}
	return false
}
