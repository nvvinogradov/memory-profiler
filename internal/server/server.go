// Package server содержит HTTP-обработчики для веб-интерфейса и API профайлера памяти.
package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	buildmeta "memory_profiler/internal/buildinfo"
	"memory_profiler/internal/config"
	"memory_profiler/internal/core"
)

const defaultRightRange = ^uint64(0)

// Server хранит HTTP-обработчики и конфигурацию для веб-запросов анализа.
type Server struct {
	cfg config.AppConfig
}

// New создает экземпляр веб-сервера с переданной конфигурацией приложения.
func New(cfg config.AppConfig) *Server {
	return &Server{cfg: cfg}
}

// Run запускает HTTP-сервер и отдает статические ресурсы и API-эндпоинты.
func (s *Server) Run() error {
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir("internal/web/static"))
	mux.Handle("/", fileServer)
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/version", s.handleVersion)
	mux.HandleFunc("/api/analyze", s.handleAnalyze)

	log.Printf("memory profiler web server on %s", s.cfg.Server.Addr)
	return http.ListenAndServe(s.cfg.Server.Addr, mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{"status": "ok"})
}

func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, buildmeta.Current())
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	logPath := ""
	logPathForResponse := ""
	sourceRoot := ""
	parserFormat := core.ParserFormatMem
	parseTasks := true
	left := uint64(0)
	right := defaultRightRange
	errorChecks := core.AllErrorTypes()
	detectedByInputPath := false
	explicitProfilerByInputPath := false
	hasUploadedInputFile := false
	profilerConfigForResponse := ""

	profilerConfigPath := r.URL.Query().Get("profilerConfig")
	inputPath := r.URL.Query().Get("inputPath")

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			http.Error(w, "multipart parse failed: "+err.Error(), http.StatusBadRequest)
			return
		}
		if inputPath == "" {
			inputPath = r.FormValue("inputPath")
		}
		if profilerConfigPath == "" {
			profilerConfigPath = r.FormValue("profilerConfig")
		}

		file, header, err := r.FormFile("inputFile")
		if err != nil {
			if !errors.Is(err, http.ErrMissingFile) {
				http.Error(w, "input file read failed: "+err.Error(), http.StatusBadRequest)
				return
			}
		} else {
			defer func() {
				_ = file.Close()
			}()
			filename := strings.TrimSpace(header.Filename)
			isUploadedProfilerConfig := isProfilerConfigFilename(filename)
			tempDir := ""
			tempPattern := "memory-profiler-upload-*"
			if isUploadedProfilerConfig {
				tempDir = "."
				ext := strings.ToLower(filepath.Ext(filename))
				if ext != "" {
					tempPattern = "memory-profiler-upload-*" + ext
				}
			}
			tempFile, err := os.CreateTemp(tempDir, tempPattern)
			if err != nil {
				http.Error(w, "temp file create failed: "+err.Error(), http.StatusInternalServerError)
				return
			}
			tempPath := tempFile.Name()
			if _, err := io.Copy(tempFile, file); err != nil {
				_ = tempFile.Close()
				_ = os.Remove(tempPath)
				http.Error(w, "input file save failed: "+err.Error(), http.StatusBadRequest)
				return
			}
			if err := tempFile.Close(); err != nil {
				_ = os.Remove(tempPath)
				http.Error(w, "input file finalize failed: "+err.Error(), http.StatusInternalServerError)
				return
			}
			defer func() {
				_ = os.Remove(tempPath)
			}()
			if isUploadedProfilerConfig {
				profilerConfigPath = tempPath
				profilerConfigForResponse = filename
			} else {
				logPath = tempPath
				logPathForResponse = filename
				hasUploadedInputFile = true
			}
		}
	}

	if !hasUploadedInputFile {
		if profilerConfigPath == "" && strings.HasPrefix(strings.TrimSpace(inputPath), "@") {
			profilerConfigPath = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(inputPath), "@"))
			inputPath = ""
			explicitProfilerByInputPath = true
			if profilerConfigPath == "" {
				http.Error(w, "profiler config path is empty after '@'", http.StatusBadRequest)
				return
			}
		}
		if profilerConfigPath == "" && inputPath != "" {
			profilerConfigPath = inputPath
			detectedByInputPath = true
		}
		if profilerConfigPath != "" {
			profilerCfg, err := config.LoadProfilerConfig(profilerConfigPath)
			if err == nil {
				if err := config.ValidateProfilerConfig(&profilerCfg, true); err != nil {
					http.Error(w, "profiler config invalid: "+err.Error(), http.StatusBadRequest)
					return
				}
				logPath = profilerCfg.InputFile
				sourceRoot = profilerCfg.SourceRoot
				parserFormat = profilerCfg.ParserFormat
				parseTasks = profilerCfg.ParseTasks
				left = profilerCfg.Params.LeftRange
				right = profilerCfg.Params.RightRange
				errorChecks = profilerCfg.ErrorChecks
			} else if !detectedByInputPath || explicitProfilerByInputPath {
				http.Error(w, "profiler config load failed: "+err.Error(), http.StatusBadRequest)
				return
			}
		}
		if detectedByInputPath && logPath == "" {
			logPath = inputPath
			profilerConfigPath = ""
		}

		if q := r.URL.Query().Get("logPath"); q != "" {
			logPath = q
		}
	}
	if q := r.URL.Query().Get("sourceRoot"); q != "" {
		sourceRoot = q
	}
	if q := r.URL.Query().Get("left"); q != "" {
		v, err := strconv.ParseUint(q, 0, 64)
		if err != nil {
			http.Error(w, "invalid left", http.StatusBadRequest)
			return
		}
		left = v
	}
	if q := r.URL.Query().Get("right"); q != "" {
		v, err := strconv.ParseUint(q, 0, 64)
		if err != nil {
			http.Error(w, "invalid right", http.StatusBadRequest)
			return
		}
		right = v
	}
	if q := r.URL.Query().Get("parseTasks"); q != "" {
		v, err := strconv.ParseBool(q)
		if err != nil {
			http.Error(w, "invalid parseTasks", http.StatusBadRequest)
			return
		}
		parseTasks = v
	}

	if logPath == "" {
		http.Error(w, "logPath is required (or set input_file in profilerConfig)", http.StatusBadRequest)
		return
	}
	if _, err := os.Stat(logPath); err != nil {
		http.Error(w, "log file not found: "+err.Error(), http.StatusBadRequest)
		return
	}
	if left > right {
		http.Error(w, "invalid range: left must be <= right", http.StatusBadRequest)
		return
	}

	var resolver *core.SourceResolver
	if sourceRoot != "" {
		sourceResolver, err := core.NewSourceResolver(sourceRoot)
		if err != nil {
			http.Error(w, "source root index failed: "+err.Error(), http.StatusBadRequest)
			return
		}
		resolver = sourceResolver
	}

	parser, err := core.NewMemoryEventParser(parserFormat)
	if err != nil {
		http.Error(w, "invalid parser format: "+err.Error(), http.StatusBadRequest)
		return
	}

	analyzer := core.NewAnalyzer(left, right, errorChecks, parser, parseTasks, resolver)
	events, taskEvents, tagEvents, badLines, logLines, err := analyzer.ParseFile(logPath)
	if err != nil {
		http.Error(w, "parse failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	result := analyzer.Analyze(events, taskEvents, tagEvents, badLines, logLines)
	rangeConfigured := left != 0 || right != defaultRightRange

	payload := map[string]any{
		"logPath":         logPathForResponse,
		"sourceRoot":      sourceRoot,
		"profilerConfig":  profilerConfigPath,
		"leftRange":       left,
		"rightRange":      right,
		"rangeConfigured": rangeConfigured,
		"result":          result,
	}
	if profilerConfigForResponse != "" {
		payload["profilerConfig"] = profilerConfigForResponse
	}
	if logPathForResponse == "" {
		payload["logPath"] = logPath
	}
	writeJSON(w, payload)
}

func isProfilerConfigFilename(name string) bool {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(name)))
	switch ext {
	case ".yaml", ".yml", ".json", ".toml":
		return true
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	buffer, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		http.Error(w, "json marshal failed", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(buffer)
}
