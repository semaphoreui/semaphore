package util

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// MaxConfigFileSize bounds locally mounted configuration, certificate and key
// files so a malformed or unexpectedly large file cannot be buffered without
// limit during startup or key reloads.
const MaxConfigFileSize int64 = 8 << 20

// ErrFileTooLarge reports that a local file exceeds the configured read limit.
var ErrFileTooLarge = errors.New("local file exceeds size limit")

// ReadFileWithLimit reads at most maxBytes from path. It reads one additional
// byte to distinguish an exactly-sized file from an oversized one without
// trusting stat metadata, which can change between stat and read.
func ReadFileWithLimit(path string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("file read limit must be positive: %d", maxBytes)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close() //nolint:errcheck

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w %q: maximum is %d bytes", ErrFileTooLarge, path, maxBytes)
	}

	return data, nil
}
