//go:build windows

package main

import "syscall"

var (
	imm32                    = syscall.NewLazyDLL("imm32.dll")
	pImmGetContext           = imm32.NewProc("ImmGetContext")
	pImmGetCompositionString = imm32.NewProc("ImmGetCompositionStringW")
	pImmReleaseContext       = imm32.NewProc("ImmReleaseContext")
)

// Enter commits an active Chinese IME candidate before it can add a todo.
func todoIMEComposing(edit uintptr) bool {
	context, _, _ := pImmGetContext.Call(edit)
	if context == 0 {
		return false
	}
	length, _, _ := pImmGetCompositionString.Call(context, 8, 0, 0) // GCS_COMPSTR
	pImmReleaseContext.Call(edit, context)
	return int32(length) > 0
}
