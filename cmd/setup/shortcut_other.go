//go:build !windows

package main

func createShortcuts(dir string) error { return nil }
func removeShortcuts()                 {}
