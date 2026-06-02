package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Block struct {
	Lines []string
	Start int
}

func main() {
	removed, added := parseDiff(os.Stdin)

	matchedRemoved := make([]bool, len(removed))
	matchedAdded := make([]bool, len(added))

	for ri, rb := range removed {
		for ai, ab := range added {
			if matchedAdded[ai] {
				continue
			}
			if blocksEqual(rb, ab) {
				matchedRemoved[ri] = true
				matchedAdded[ai] = true
				break
			}
		}
	}

	allMatched := true
	for i, m := range matchedRemoved {
		if !m {
			allMatched = false
			fmt.Fprintf(os.Stderr, "UNMATCHED removed block at line %d (%d lines):\n", removed[i].Start, len(removed[i].Lines))
			for _, l := range removed[i].Lines {
				fmt.Fprintf(os.Stderr, "  -%s\n", l)
			}
		}
	}
	for i, m := range matchedAdded {
		if !m {
			allMatched = false
			fmt.Fprintf(os.Stderr, "UNMATCHED added block at line %d (%d lines):\n", added[i].Start, len(added[i].Lines))
			for _, l := range added[i].Lines {
				fmt.Fprintf(os.Stderr, "  +%s\n", l)
			}
		}
	}

	if allMatched {
		fmt.Println("OK: all blocks are pure moves (no content modified)")
		os.Exit(0)
	} else {
		fmt.Println("FAIL: some blocks are not pure moves")
		os.Exit(1)
	}
}

func blocksEqual(a, b Block) bool {
	if len(a.Lines) != len(b.Lines) {
		return false
	}
	for i := range a.Lines {
		if a.Lines[i] != b.Lines[i] {
			return false
		}
	}
	return true
}

func parseDiff(input *os.File) (removed, added []Block) {
	scanner := bufio.NewScanner(input)
	var curRemoved, curAdded []string
	remStart, addStart := 0, 0
	inRemoved, inAdded := false, false
	hdrSeen := false

	flush := func() {
		if inRemoved && len(curRemoved) > 0 {
			removed = append(removed, Block{Lines: curRemoved, Start: remStart})
			curRemoved = nil
			inRemoved = false
		}
		if inAdded && len(curAdded) > 0 {
			added = append(added, Block{Lines: curAdded, Start: addStart})
			curAdded = nil
			inAdded = false
		}
	}

	lineNum := 0
	for scanner.Scan() {
		line := scanner.Text()
		lineNum++

		if len(line) == 0 {
			flush()
			continue
		}

		switch {
		case strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ "):
			flush()
			hdrSeen = true

		case strings.HasPrefix(line, "@@"):
			flush()
			hdrSeen = true
			remStart = lineNum
			addStart = lineNum

		case strings.HasPrefix(line, "+") && line != "+++ ":
			if !hdrSeen {
				continue
			}
			content := line[1:]
			if inRemoved {
				flush()
			}
			curAdded = append(curAdded, content)
			inAdded = true

		case strings.HasPrefix(line, "-") && line != "--- ":
			if !hdrSeen {
				continue
			}
			content := line[1:]
			if inAdded {
				flush()
			}
			curRemoved = append(curRemoved, content)
			inRemoved = true

		case strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\\"):
			flush()

		default:
			flush()
		}
	}

	flush()
	return
}
