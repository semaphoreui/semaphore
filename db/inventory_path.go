package db

import (
	"path"
	"strings"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// ValidateInventoryPath checks that the file of an inventory is relative and
// stays inside its repository. Both the POSIX and the Windows reading of the
// path are checked, the task may run on either.
func ValidateInventoryPath(file string) error {
	for _, p := range []string{file, strings.ReplaceAll(file, "\\", "/")} {
		if path.IsAbs(p) || (len(p) >= 2 && p[1] == ':') {
			return common_errors.NewValidationError("inventory file must be a relative path inside the repository")
		}

		cleaned := path.Clean(p)
		if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return common_errors.NewValidationError("inventory file must not point outside the repository")
		}
	}

	return nil
}
