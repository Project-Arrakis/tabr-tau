package ops

import (
	"errors"
	"strings"

	"github.com/Project-Arrakis/tabr-tau/internal/save"
)

// errTheCheckReadFailed is what the faked read of SpawnCheckReadFailsForTests says.
var errTheCheckReadFailed = errors.New("the working copy could not be read")

// SpawnCheckReadFailsForTests makes the read of the repeat check fail for the statements that contain the text given ("" for every one), and returns a function that puts the real read back.
// Test code calls it; production code never does (the guard test in package save fails if it does). The swap is under the answer lock, so it does not race with a Create that is running, but
// the variable is one for the whole process: a test that uses it must not run in parallel with another test that creates a vehicle with a requestId or prunes the answers (#797).
func SpawnCheckReadFailsForTests(containing string) (restore func()) {
	spawnAnswers.Lock()
	defer spawnAnswers.Unlock()
	real := spawnCheckQuery
	spawnCheckQuery = func(s *save.Save, q string, args ...any) ([]save.Row, error) {
		if containing == "" || strings.Contains(q, containing) {
			return nil, errTheCheckReadFailed
		}
		return real(s, q, args...)
	}
	return func() {
		spawnAnswers.Lock()
		defer spawnAnswers.Unlock()
		spawnCheckQuery = real
	}
}
