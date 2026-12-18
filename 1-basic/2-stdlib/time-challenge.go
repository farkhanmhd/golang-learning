//go:build ignore

package main

import (
	"fmt"
	"time"
)

func HumanElapsed(past time.Time) string {
	diff := time.Since(past)

	if diff < 0 {
		return "just now"
	}

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < 2*time.Minute:
		return "1 minute ago"
	case diff < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(diff.Minutes()))
	case diff < 2*time.Hour:
		return "1 hour ago"
	case diff < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(diff.Hours()))
	case diff < 48*time.Hour:
		return "1 day ago"
	default:
		return fmt.Sprintf("%d days ago", int(diff.Hours()/24))
	}
}

func IsExpired(issuedAt time.Time, ttl time.Duration) bool {
	if time.Now().Before(issuedAt.Add(ttl)) {
		return false
	}

	return true
}

func main() {
	fmt.Println(HumanElapsed(time.Now().Add(-1 * time.Hour)))
	fmt.Println(IsExpired(time.Now().Add(-10*time.Minute), 5*time.Minute))
}
