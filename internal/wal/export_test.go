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
// result of that sync. After a nil result the real sync (syncPath) runs.
func NewOSDiskHook(dir string, before func(path string) error) (*OSDisk, error) {
	return newOSDisk(dir, osHooks{syncDir: func(p string) error {
		if err := before(p); err != nil {
			return err
		}
		return syncPath(p)
	}})
}
