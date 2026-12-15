//go:build !windows

package cmd

import "syscall"

// execEditor replaces this process with name, so the editor talks to claude and stops claude itself.
// Tests replace it.
var execEditor = func(name string, args, env []string) error {
	return syscall.Exec(name, append([]string{name}, args...), env)
}
