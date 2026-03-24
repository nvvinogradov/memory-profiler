package core

// Error type keys used by analyzer, CLI and GUI.
const (
	ErrorInvalidLines    = "invalid_lines"
	ErrorFreeNull        = "free_null"
	ErrorFreeOutOfBounds = "free_oob"
	ErrorFreeSizeUnknown = "free_size_unknown"
	ErrorDoubleFree      = "double_free"
	ErrorFreeNoAlloc     = "free_no_alloc"
	ErrorMallocNull      = "malloc_null"
	ErrorDoubleMalloc    = "double_malloc"
)

var allErrorTypes = []string{
	ErrorInvalidLines,
	ErrorFreeNull,
	ErrorFreeOutOfBounds,
	ErrorFreeSizeUnknown,
	ErrorDoubleFree,
	ErrorFreeNoAlloc,
	ErrorMallocNull,
	ErrorDoubleMalloc,
}

// AllErrorTypes returns stable order of supported checks.
func AllErrorTypes() []string {
	out := make([]string, len(allErrorTypes))
	copy(out, allErrorTypes)
	return out
}

// BuildEnabledErrorChecks returns lookup map for requested checks.
func BuildEnabledErrorChecks(checks []string) map[string]bool {
	enabled := make(map[string]bool, len(checks))
	for _, check := range checks {
		enabled[check] = true
	}
	return enabled
}
