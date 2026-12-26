//go:build !unix

package project

// mine knows no owner outside Unix, so there every .git counts.
func mine(string) bool { return true }
