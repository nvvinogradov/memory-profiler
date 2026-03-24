package core

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	fileIDPattern      = regexp.MustCompile(`^\s*#\s*define\s+__FILE_ID__\s+(\d+)\b`)
	controlKeywordsMap = map[string]bool{
		"if": true, "for": true, "while": true, "switch": true, "catch": true,
	}
)

// SourceResolver сопоставляет файловые идентификаторы из лога с путями исходников и именами функций.
type SourceResolver struct {
	rootDir        string
	fileIDToPaths  map[string][]string
	fileFuncRanges map[string][]functionRange
}

type functionRange struct {
	startLine int64
	endLine   int64
	name      string
}

type pendingFunction struct {
	name string
}

type openFunction struct {
	name            string
	startLine       int64
	startBraceDepth int
}

// NewSourceResolver индексирует исходники под rootDir для резолвинга FI/L.
func NewSourceResolver(rootDir string) (*SourceResolver, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve source root path: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("stat source root: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("source root is not a directory: %s", absRoot)
	}

	resolver := &SourceResolver{
		rootDir:        absRoot,
		fileIDToPaths:  make(map[string][]string),
		fileFuncRanges: make(map[string][]functionRange),
	}

	if err := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !isSourceCandidate(path) {
			return nil
		}
		return resolver.indexSourceFile(path)
	}); err != nil {
		return nil, fmt.Errorf("build source index: %w", err)
	}

	for fileID, paths := range resolver.fileIDToPaths {
		sort.Strings(paths)
		resolver.fileIDToPaths[fileID] = paths
	}

	return resolver, nil
}

// Resolve возвращает лучший путь к исходнику и имя функции для fileID и строки.
func (r *SourceResolver) Resolve(fileID string, line int64) (string, string, bool) {
	sourcePath, functionName, _, _, ok := r.ResolveDetailed(fileID, line)
	return sourcePath, functionName, ok
}

// ResolveDetailed возвращает детали резолвинга, включая кандидатов и признак неоднозначности.
func (r *SourceResolver) ResolveDetailed(fileID string, line int64) (string, string, []string, bool, bool) {
	sourcePaths, ok := r.fileIDToPaths[fileID]
	if !ok {
		return "", "", nil, false, false
	}

	bestPath := sourcePaths[0]
	bestFunctionName := ""
	bestScore := -1

	for _, sourcePath := range sourcePaths {
		functionName := ""
		ranges := r.fileFuncRanges[sourcePath]
		for _, fnRange := range ranges {
			if line >= fnRange.startLine && line <= fnRange.endLine {
				functionName = fnRange.name
				break
			}
		}
		score := 0
		if functionName != "" {
			score = 1
		}
		if score > bestScore {
			bestScore = score
			bestPath = sourcePath
			bestFunctionName = functionName
		}
	}

	candidates := append([]string(nil), sourcePaths...)
	return bestPath, bestFunctionName, candidates, len(sourcePaths) > 1, true
}

func (r *SourceResolver) indexSourceFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)
	var (
		lineNo         int64
		foundFileID    string
		pending        *pendingFunction
		braceDepth     int
		openFunctions  []openFunction
		functionRanges []functionRange
	)

	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if foundFileID == "" {
			if match := fileIDPattern.FindStringSubmatch(trimmed); match != nil {
				foundFileID = match[1]
			}
		}

		if pending == nil {
			if functionName, ok := parseFunctionName(trimmed); ok {
				if strings.Contains(trimmed, "{") {
					openFunctions = append(openFunctions, openFunction{
						name:            functionName,
						startLine:       lineNo,
						startBraceDepth: braceDepth + 1,
					})
				} else {
					pending = &pendingFunction{name: functionName}
				}
			}
		} else {
			if strings.Contains(trimmed, ";") {
				pending = nil
			} else if strings.Contains(trimmed, "{") {
				openFunctions = append(openFunctions, openFunction{
					name:            pending.name,
					startLine:       lineNo,
					startBraceDepth: braceDepth + 1,
				})
				pending = nil
			}
		}

		opens := strings.Count(line, "{")
		closes := strings.Count(line, "}")
		braceDepth += opens - closes

		for len(openFunctions) > 0 {
			last := openFunctions[len(openFunctions)-1]
			if braceDepth < last.startBraceDepth {
				functionRanges = append(functionRanges, functionRange{
					startLine: last.startLine,
					endLine:   lineNo,
					name:      last.name,
				})
				openFunctions = openFunctions[:len(openFunctions)-1]
				continue
			}
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	if foundFileID == "" {
		return nil
	}

	relPath, err := filepath.Rel(r.rootDir, path)
	if err != nil {
		relPath = path
	}
	normalizedPath := filepath.ToSlash(relPath)

	existingPaths := r.fileIDToPaths[foundFileID]
	for _, existingPath := range existingPaths {
		if existingPath == normalizedPath {
			r.fileFuncRanges[normalizedPath] = functionRanges
			return nil
		}
	}
	r.fileIDToPaths[foundFileID] = append(r.fileIDToPaths[foundFileID], normalizedPath)
	r.fileFuncRanges[normalizedPath] = functionRanges
	return nil
}

func isSourceCandidate(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".c", ".cc", ".cpp", ".cxx", ".h", ".hh", ".hpp", ".hxx", ".ino":
		return true
	default:
		return false
	}
}

func parseFunctionName(trimmedLine string) (string, bool) {
	if trimmedLine == "" {
		return "", false
	}
	if strings.HasPrefix(trimmedLine, "#") || strings.HasPrefix(trimmedLine, "//") {
		return "", false
	}
	if strings.Contains(trimmedLine, "=") && strings.Contains(trimmedLine, "[]") {
		return "", false
	}

	openParen := strings.Index(trimmedLine, "(")
	if openParen <= 0 {
		return "", false
	}
	if strings.Contains(trimmedLine, ";") && !strings.Contains(trimmedLine, "{") {
		return "", false
	}

	left := strings.TrimSpace(trimmedLine[:openParen])
	if left == "" {
		return "", false
	}

	parts := strings.Fields(left)
	if len(parts) == 0 {
		return "", false
	}
	candidate := parts[len(parts)-1]
	candidate = strings.TrimLeft(candidate, "*&")
	candidate = strings.TrimRight(candidate, "*&")
	if candidate == "" {
		return "", false
	}
	if controlKeywordsMap[candidate] {
		return "", false
	}
	return candidate, true
}
