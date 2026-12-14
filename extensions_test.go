package velr

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestOpenWithExtensionsValidatesArguments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extension")
	for _, test := range []struct {
		name      string
		extension Extension
	}{
		{"relative path", Extension{Path: "extension", MemoryLimitBytes: 1}},
		{"zero memory", Extension{Path: path}},
		{"embedded NUL", Extension{Path: path + "\x00", MemoryLimitBytes: 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, err := OpenInMemoryWithExtensions(test.extension)
			if db != nil {
				db.Close()
				t.Fatal("invalid extension configuration opened a database")
			}
			var diagnostic *Error
			if !errors.As(err, &diagnostic) || diagnostic.Code != CodeArgument {
				t.Fatalf("extension open error = %v, want CodeArgument", err)
			}
		})
	}
}
