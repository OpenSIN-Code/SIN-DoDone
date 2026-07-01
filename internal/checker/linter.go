package checker

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type CheckResult struct {
	File    string
	Passed  bool
	Message string
}

func ScanRepository(root string, forbidden []string, required []string) ([]CheckResult, bool) {
	var results []CheckResult
	allPassed := true

	for _, reqFile := range required {
		path := filepath.Join(root, reqFile)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			results = append(results, CheckResult{
				File:    reqFile,
				Passed:  false,
				Message: "Kritischer Fehler: Erforderliche Dokumentation/Datei fehlt!",
			})
			allPassed = false
		} else {
			results = append(results, CheckResult{
				File:    reqFile,
				Passed:  true,
				Message: "Datei existiert.",
			})
		}
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || strings.HasPrefix(info.Name(), ".") || strings.Contains(path, "vendor") {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNum := 1
		for scanner.Scan() {
			line := scanner.Text()
			for _, pattern := range forbidden {
				if strings.Contains(line, pattern) {
					results = append(results, CheckResult{
						File:    path,
						Passed:  false,
						Message: fmt.Sprintf("Schummelei entdeckt! Verbotenes Pattern '%s' in Zeile %d.", pattern, lineNum),
					})
					allPassed = false
				}
			}
			lineNum++
		}
		return nil
	})

	if err != nil {
		results = append(results, CheckResult{File: "Root", Passed: false, Message: err.Error()})
		allPassed = false
	}

	return results, allPassed
}
