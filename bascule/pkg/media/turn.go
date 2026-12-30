package media

import (
	"runtime/debug"
	"sync"
)

var turnMu sync.Mutex

// inTurn runs work, which decodes an image, when no other is being decoded: a
// photo of 24 megapixels takes 200 MB. The Bascule processes of the machine, one
// for each site, wait for each other. Must not be nested.
func inTurn(work func() error) error {
	turnMu.Lock()
	defer turnMu.Unlock()
	defer lockProgram()()
	// Go would keep the memory of the image for some minutes.
	defer debug.FreeOSMemory()
	return work()
}
