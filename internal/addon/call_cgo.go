//go:build cgo && (darwin || linux || windows)

package addon

/*
#cgo linux LDFLAGS: -ldl
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#ifdef _WIN32
#include <windows.h>
#else
#include <dlfcn.h>
#endif

typedef uint32_t (*addon_version)(void);
typedef void (*addon_output)(void *, uint32_t, const uint8_t *, size_t);
typedef char *(*addon_import_run)(const char *, addon_output, void *);
typedef char *(*addon_ontology_run)(const char *);
typedef void (*addon_free)(char *);

typedef struct {
    void *handle;
    addon_import_run import_run;
    addon_ontology_run ontology_run;
    addon_free release;
} addon_api;

static void *addon_open(const char *path, const uint16_t *wide, char *message, size_t capacity) {
#ifdef _WIN32
    HMODULE handle = LoadLibraryW((const WCHAR *)wide);
    if (!handle) {
        snprintf(message, capacity, "Windows loader error %lu", (unsigned long)GetLastError());
    }
    return (void *)handle;
#else
    (void)wide;
    void *handle = dlopen(path, RTLD_NOW | RTLD_LOCAL);
    if (!handle) {
        const char *error = dlerror();
        snprintf(message, capacity, "%s", error ? error : "dynamic loader failed");
    }
    return handle;
#endif
}

static void addon_close(void *handle) {
#ifdef _WIN32
    FreeLibrary((HMODULE)handle);
#else
    dlclose(handle);
#endif
}

static void *addon_lookup(void *handle, const char *prefix, const char *suffix,
                          char *message, size_t capacity) {
    char name[64];
    snprintf(name, sizeof(name), "%s_%s", prefix, suffix);
#ifdef _WIN32
    void *symbol = (void *)GetProcAddress((HMODULE)handle, name);
#else
    void *symbol = dlsym(handle, name);
#endif
    if (!symbol) {
        snprintf(message, capacity, "missing native symbol %s", name);
    }
    return symbol;
}

static int addon_load(addon_api *api, const char *path, const uint16_t *wide, const char *prefix,
                      uint32_t abi, int importer, char *message, size_t capacity) {
    api->handle = addon_open(path, wide, message, capacity);
    if (!api->handle) {
        return 0;
    }
    addon_version version = (addon_version)addon_lookup(api->handle, prefix, "abi_version", message, capacity);
    if (!version) {
        return 0;
    }
    uint32_t actual = version();
    if (actual != abi) {
        snprintf(message, capacity, "expected native ABI %u, got %u", (unsigned)abi, (unsigned)actual);
        return 0;
    }
    void *run = addon_lookup(api->handle, prefix, "run_v1", message, capacity);
    if (!run) {
        return 0;
    }
    if (importer) {
        api->import_run = (addon_import_run)run;
    } else {
        api->ontology_run = (addon_ontology_run)run;
    }
    api->release = (addon_free)addon_lookup(api->handle, prefix, "free_v1", message, capacity);
    return api->release != NULL;
}

static char *addon_call(addon_api *api, const char *request) {
    if (api->import_run) {
        return api->import_run(request, NULL, NULL);
    }
    return api->ontology_run(request);
}

static void addon_release(addon_api *api, char *response) {
    api->release(response);
}
*/
import "C"

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

type libraryKey struct {
	path   string
	prefix string
	abi    uint32
}

var libraries = struct {
	sync.Mutex
	loaded map[libraryKey]*C.addon_api
}{loaded: make(map[libraryKey]*C.addon_api)}

// Call sends an owned copy of request to a synchronous add-on JSON ABI.
// The native response is copied before it is freed by its originating library.
func Call(library, prefix string, abi uint32, request []byte) ([]byte, error) {
	if prefix != "velr_import" && prefix != "velr_ontology" {
		return nil, fmt.Errorf("unsupported Velr JSON ABI %q", prefix)
	}
	if abi != 1 {
		return nil, fmt.Errorf("unsupported Velr JSON ABI version %d", abi)
	}
	if strings.IndexByte(library, 0) >= 0 || bytes.IndexByte(request, 0) >= 0 {
		return nil, fmt.Errorf("Velr add-on library path and request must be free of NUL bytes")
	}
	api, err := load(libraryKey{library, prefix, abi})
	if err != nil {
		return nil, fmt.Errorf("load Velr add-on %q: %w", library, err)
	}
	input := C.CString(string(request))
	defer C.free(unsafe.Pointer(input))
	response := C.addon_call(api, input)
	if response == nil {
		return nil, fmt.Errorf("%s returned no response", prefix)
	}
	defer C.addon_release(api, response)
	return []byte(C.GoString(response)), nil
}

func load(key libraryKey) (*C.addon_api, error) {
	libraries.Lock()
	defer libraries.Unlock()
	if api := libraries.loaded[key]; api != nil {
		return api, nil
	}
	var wide *C.uint16_t
	if runtime.GOOS == "windows" {
		if !utf8.ValidString(key.path) {
			return nil, fmt.Errorf("native library path is not valid UTF-8")
		}
		name := append(utf16.Encode([]rune(key.path)), 0)
		wide = (*C.uint16_t)(unsafe.Pointer(&name[0]))
	}
	path := C.CString(key.path)
	defer C.free(unsafe.Pointer(path))
	prefix := C.CString(key.prefix)
	defer C.free(unsafe.Pointer(prefix))
	var importer C.int
	if key.prefix == "velr_import" {
		importer = 1
	}
	api := (*C.addon_api)(C.calloc(1, C.size_t(C.sizeof_addon_api)))
	if api == nil {
		return nil, fmt.Errorf("allocate native Velr add-on entry points")
	}
	var message [1024]C.char
	if C.addon_load(api, path, wide, prefix, C.uint32_t(key.abi), importer, &message[0], C.size_t(len(message))) == 0 {
		if api.handle != nil {
			C.addon_close(api.handle)
		}
		C.free(unsafe.Pointer(api))
		return nil, fmt.Errorf("%s", C.GoString(&message[0]))
	}
	// Keep successful libraries resident so their native code and allocators
	// remain valid for every concurrent call using these entry points.
	libraries.loaded[key] = api
	return api, nil
}
