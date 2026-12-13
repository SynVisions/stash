// Package fsutil provides filesystem utility functions for the application.
package fsutil

import (
	"fmt"
	"os"
	"path/filepath"
	"unicode"
)

// IsFsPathCaseSensitive checks the fs of the given path to see if it is case sensitive
// if the case sensitivity can not be determined false and an error != nil are returned
func IsFsPathCaseSensitive(path string) (bool, error) {
	// The case sensitivity of the fs of "path" is determined by case flipping
	// the first letter rune from the base string of the path
	// If the flipped path does not exist then the fs is case sensitive
	// If the flipped path exists and is the same file as path then the fs is not case sensitive
	// If the flipped path exists and is a different file ( e.g. sibling folders "Album" and "album" )
	// then the fs is case sensitive
	// If the base string has no letter to flip, the parent folder is checked instead

	fi, err := os.Stat(path)
	if err != nil { // path cannot be stat'd
		return false, err
	}

	base := filepath.Base(path)
	fBase, err := flipCaseSingle(base)
	if err != nil { // cannot be case flipped
		parent := filepath.Dir(path)
		if parent == path { // reached the root
			return false, err
		}
		return IsFsPathCaseSensitive(parent)
	}

	flippedPath := filepath.Join(filepath.Dir(path), fBase)

	fiCase, err := os.Stat(flippedPath)
	if err != nil { // cannot stat the case flipped path
		return true, nil // fs of path should be case sensitive
	}

	return !os.SameFile(fi, fiCase), nil
}

// flipCaseSingle flips the case ( lower<->upper ) of a single char from the string s
// If the string cannot be flipped, the original string value and an error are returned
func flipCaseSingle(s string) (string, error) {
	rr := []rune(s)
	for i, r := range rr {
		if unicode.IsLetter(r) { // look for a letter  to flip
			if unicode.IsUpper(r) {
				rr[i] = unicode.ToLower(r)
				return string(rr), nil
			}
			rr[i] = unicode.ToUpper(r)
			return string(rr), nil
		}

	}
	return s, fmt.Errorf("could not case flip string %s", s)
}
