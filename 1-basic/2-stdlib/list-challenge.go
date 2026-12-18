//go:build ignore

package main

import (
	"container/list"
	"fmt"
)

func main() {
	var l *list.List = list.New()

	for i := 1; i <= 5; i++ {
		l.PushBack(fmt.Sprintf("job%d", i))
	}

	for e := l.Front(); e != nil; e = e.Next() {
		if e.Value == "job3" {
			l.Remove(e)
		}
	}

	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
}
