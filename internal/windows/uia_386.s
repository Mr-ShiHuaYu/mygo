//go:build windows && 386

#include "textflag.h"

// UI Automation is a Vista+ component and absent on Windows XP. These thunks
// mirror the amd64/arm64 shape so the package links on 386, but return zero
// addresses from uiaThunks so surface_access.go skips UIA registration.

// func uiaThunks() (fromPoint, setValue uintptr)
TEXT ·uiaThunks(SB), NOSPLIT, $0-8
	MOVL $0, fromPoint+0(FP)
	MOVL $0, setValue+4(FP)
	RET

TEXT ·uiaFromPointThunk(SB), NOSPLIT|NOFRAME, $0-0
	RET

TEXT ·uiaSetValueThunk(SB), NOSPLIT|NOFRAME, $0-0
	RET
