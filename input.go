package main

import "syscall"

func loadXInput() *syscall.Proc {
	for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		dll, err := syscall.LoadDLL(name)
		if err != nil {
			continue
		}
		proc, err := dll.FindProc("XInputGetState")
		if err == nil {
			return proc
		}
	}
	return nil
}
