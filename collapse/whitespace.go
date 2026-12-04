package collapse

import (
	"unsafe"
)

func byteSliceToString(b []byte) string {
	/* #nosec G103 */
	return *(*string)(unsafe.Pointer(&b))
}

func replaceAnyWhitespaceWithSpace(source string) string {
	var result []byte
	copied := 0
	for i := 0; i < len(source); {
		if !isCollapsibleSpace(source[i]) {
			i++
			continue
		}
		start := i
		i++
		for i < len(source) && isCollapsibleSpace(source[i]) {
			i++
		}
		// A single ordinary space already has the required spelling.
		if i-start == 1 && source[start] == ' ' {
			continue
		}
		if result == nil {
			result = make([]byte, 0, len(source))
		}
		result = append(result, source[copied:start]...)
		result = append(result, ' ')
		copied = i
	}
	if result == nil {
		return source
	}
	return byteSliceToString(append(result, source[copied:]...))
}

func isCollapsibleSpace(value byte) bool {
	switch value {
	case ' ', '\r', '\n', '\t':
		return true
	default:
		return false
	}
}
