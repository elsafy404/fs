package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"flutter_scaffolder/internal/prompts"
	"flutter_scaffolder/internal/style"
)

type browseEntry struct {
	name  string
	isDir bool
	path  string
}

func browseProject(projectPath string) {
	currentPath := filepath.Join(projectPath, "lib")

	for {
		if _, err := os.Stat(currentPath); os.IsNotExist(err) {
			fmt.Println("  " + style.Fail(fmt.Sprintf("Directory '%s' not found", currentPath)))
			return
		}

		entries, err := os.ReadDir(currentPath)
		if err != nil {
			fmt.Println("  " + style.Fail(fmt.Sprintf("Error reading directory: %v", err)))
			return
		}

		var items []browseEntry
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			items = append(items, browseEntry{
				name:  e.Name(),
				isDir: e.IsDir(),
				path:  filepath.Join(currentPath, e.Name()),
			})
		}

		sort.Slice(items, func(i, j int) bool {
			if items[i].isDir != items[j].isDir {
				return items[i].isDir
			}
			return strings.ToLower(items[i].name) < strings.ToLower(items[j].name)
		})

		rel, _ := filepath.Rel(projectPath, currentPath)
		fmt.Println()
		fmt.Println("  " + style.C(style.Bold+"┌── " + rel + "/ ─────────────────────────────┐"))
		fmt.Println("  " + style.C("│") + "  " + style.S(" 0.", style.Dim) + "  " + style.D("..") + "                    " + style.C("│"))

		for i, item := range items {
			name := item.name
			if item.isDir {
				name = style.B(name) + "/"
			}
			fmt.Printf("  "+style.C("│")+"  "+style.S(fmt.Sprintf("%2d.", i+1), style.Dim)+"  %-38s "+style.C("│")+"\n", name)
		}
		fmt.Println("  " + style.C("│") + "  " + style.S(fmt.Sprintf(" %d.", len(items)+1), style.Dim) + "  " + style.D("Back to menu") + "         " + style.C("│"))
		fmt.Println("  " + style.C(style.Bold+"└───────────────────────────────────────────────┘"))
		fmt.Print("  " + style.D("Choice: ") + " ")

		input := prompts.ReadLine()
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		idx, err := strconv.Atoi(input)
		if err != nil {
			continue
		}

		if idx == 0 {
			parent := filepath.Dir(currentPath)
			if parent != projectPath && !strings.HasPrefix(parent, projectPath+string(filepath.Separator)) {
				continue
			}
			currentPath = parent
			continue
		}

		if idx == len(items)+1 {
			return
		}

		if idx < 1 || idx > len(items) {
			continue
		}

		selected := items[idx-1]
		if selected.isDir {
			currentPath = selected.path
		} else {
			fmt.Println("\n  " + style.Info("Opening: "+selected.path))
			openFile(selected.path)
		}
	}
}

func openFile(path string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("cmd", "/c", "start", "", path).Start()
	case "darwin":
		exec.Command("open", path).Start()
	default:
		exec.Command("xdg-open", path).Start()
	}
}
