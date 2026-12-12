package wal

// Test access to unexported names for the external test package.

var (
	EncodeSegment   = encodeSegment
	DecodeSegment   = decodeSegment
	EncodeBlockFile = encodeBlockFile
	DecodeBlockFile = decodeBlockFile
)

// NewOSDiskHook is NewOSDisk with a hook that is called with the absolute path
// before each directory sync of the constructor; an error from it is the
// result of that sync.
func NewOSDiskHook(dir string, syncDir func(path string) error) (*OSDisk, error) {
	return newOSDisk(dir, osHooks{syncDir: syncDir})
}
