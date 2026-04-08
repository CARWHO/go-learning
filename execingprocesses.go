package main

import (
	"os"
	"os/exec"
	"syscall"
)

func main() {
	binary, lookerror := exec.LookPath("ls")
	if lookerror != nil {
		panic(lookerror)
	}

	args := []string{"ls", "-a", "-l", "-h"}
	env := os.Environ()

	// system call to replace current go with
	// non go process
	ExecErr := syscall.Exec(binary, args, env)
	if ExecErr != nil {
		panic(ExecErr)
	}
}
