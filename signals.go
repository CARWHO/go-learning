package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
)

func main() {
	// returns cancelled context when one of the listed signals arrive
	ctx, stop := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM)

	// unregisters signal listener. (no longer want to act on signals)
	defer stop()

	fmt.Println("awaiting signal")
	// pause here until signal arrives
	<-ctx.Done()
	// why was context cancelled
	fmt.Println(context.Cause(ctx))

	fmt.Println("stopping")
}
