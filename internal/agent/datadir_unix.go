//go:build !windows

package agent

import (
	"fmt"
	"os"
)

// lockDataDir has nothing to lock outside Windows. There the data folder
// is used only when PROGRAMDATA is set, and a folder the agent creates gets
// mode 0700. If create is true, a missing folder is created.
func lockDataDir(dir string, create bool) error {
	if create {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("mkdir: %w", err)
		}
	}
	return nil
}
