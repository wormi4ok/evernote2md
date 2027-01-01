//go:build !windows && !darwin

package file

// Linux and BSD allow 255 bytes for a file name = 252 + 3 (.md)
const maxNameBytes int = 252
