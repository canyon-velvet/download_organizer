package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"download_organizer/internal/config"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func buildName(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	path := filepath.Join(dir, name)

	for count := 1; ; count++ {
		_, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return path, nil
		}
		if err != nil {
			return "", err
		}
		path = filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, count, ext))
	}
}

func main() {
	dryRunPtr := flag.Bool("dry-run", true, "preview moves without changing anything")
	flag.Parse()

	home, err := os.UserHomeDir()
	check(err)

	downloads := filepath.Join(home, "Downloads")
	entries, err := os.ReadDir(downloads)
	check(err)

	cfg, err := config.LoadConfig("config.json")
	check(err)
	rules := config.BuildExtensionMap(cfg)

	var filesWithErr []string

	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		fileExt := strings.ToLower(filepath.Ext(entry.Name()))
		folder, ok := rules[fileExt]
		if !ok {
			folder = "Other"
		}
		sourcePath := filepath.Join(downloads, entry.Name())
		destDir := filepath.Join(downloads, folder)
		destPath, err := buildName(destDir, entry.Name())
		if err != nil {
			filesWithErr = append(filesWithErr, fmt.Sprintf("%s: %v", entry.Name(), err))
			continue
		}

		if *dryRunPtr {
			fmt.Println(sourcePath, "->", destPath)
			continue
		}

		if err := os.MkdirAll(destDir, 0755); err != nil {
			filesWithErr = append(filesWithErr, fmt.Sprintf("%s: %v", entry.Name(), err))
			continue
		}
		if err := os.Rename(sourcePath, destPath); err != nil {
			filesWithErr = append(filesWithErr, fmt.Sprintf("%s: %v", entry.Name(), err))
		}
	}

	if len(filesWithErr) > 0 {
		fmt.Println("could not move:")
		for _, msg := range filesWithErr {
			fmt.Println(" ", msg)
		}
	}
}
