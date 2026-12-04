package native

import "syscall"

// openLibc returns the malloc and free of the C library the module's
// implementations allocate through.
//
// Windows XP predates the Universal C Runtime and only has msvcrt.dll;
// newer Windows has both. msvcrt is tried first because a ucrtbase that
// loads but does not export malloc (a redistributable's copy, or none at
// all) reports a missing procedure instead of a missing DLL, and the
// first error would then hide a libc that works.
func openLibc() (malloc, free, isMain uintptr, err error) {
	for _, name := range []string{"msvcrt.dll", "ucrtbase.dll"} {
		dll, lerr := syscall.LoadDLL(name)
		if lerr != nil {
			err = lerr
			continue
		}
		m, merr := dll.FindProc("malloc")
		if merr != nil {
			err = merr
			continue
		}
		f, ferr := dll.FindProc("free")
		if ferr != nil {
			err = ferr
			continue
		}
		return m.Addr(), f.Addr(), 0, nil
	}
	return 0, 0, 0, err
}

// mainThread is false: on Windows, the methods of the main thread run once
// the app runs, which takes them there.
func mainThread() bool { return false }

// olderMacOS is false off macOS: a module's minimum is macOS's.
func olderMacOS(string) bool { return false }

// releaseSurface has no surfaces to release off macOS.
func releaseSurface(uintptr) {}
