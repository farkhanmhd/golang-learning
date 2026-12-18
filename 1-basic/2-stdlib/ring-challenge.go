//go:build ignore

package main

import (
	"container/ring"
	"fmt"
)

func AssignTasks(r *ring.Ring, taskCount int) {
	for i := 1; i <= taskCount; i++ {
		fmt.Printf("Task %d -> %s\n", i, r.Value)
		r = r.Next()
	}
}

func main() {
	var workers *ring.Ring = ring.New(3)
	names := []string{"worker-A", "worker-B", "worker-C"}

	for _, name := range names {
		workers.Value = name
		workers = workers.Next()
	}

	AssignTasks(workers, 7)
}
