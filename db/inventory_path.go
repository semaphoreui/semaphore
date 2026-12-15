package db

import (
	"path"
	"strings"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// inventoryPathRemedy tells how to reach a file the path rule refuses. It is
// the only guidance a task log or an API client gets, so it names the steps.
const inventoryPathRemedy = "; to use a file outside a Git repository, create a local repository" +
	" for its folder and select it in the inventory"

// ValidateInventoryPath checks that the file of an inventory is relative and
// stays inside its repository. Both the POSIX and the Windows reading of the
// path are checked, the task may run on either.
func ValidateInventoryPath(file string) error {
	for _, p := range []string{file, strings.ReplaceAll(file, "\\", "/")} {
		if path.IsAbs(p) || (len(p) >= 2 && p[1] == ':') {
			return common_errors.NewValidationError("inventory file must be a relative path inside the repository" + inventoryPathRemedy)
		}

		cleaned := path.Clean(p)
		if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return common_errors.NewValidationError("inventory file must not point outside the repository" + inventoryPathRemedy)
		}
	}

	return nil
}
