/*
Copyright 2026 Edward Smith

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	licenseStart = regexp.MustCompile(`(?m)^[ \t]*Apache License[ \t]*$`)
)

func main() {
	license, err := os.ReadFile("LICENSE")
	if err != nil {
		panic(err)
	}

	if loc := licenseStart.FindIndex(license); loc != nil {
		license = license[:loc[0]]
	}

	license = bytes.TrimSpace(license)
	if !bytes.HasPrefix(license, []byte("Copyright")) {
		log.Fatal("LICENSE must begin with a copyright notice")
	}

	header := []byte("/*\n" + string(license) + "\n*/\n")

	if err := syncFile("hack/boilerplate.go.txt", header); err != nil {
		log.Fatal(err)
	}

	for _, dir := range []string{"api", "cmd", "internal", "test", "hack"} {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if !entry.Type().IsRegular() || filepath.Ext(path) != ".go" {
				return nil
			}

			return updateHeader(path, header)
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}

func updateHeader(path string, header []byte) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	file, err := parser.ParseFile(token.NewFileSet(), path, content, parser.PackageClauseOnly|parser.ParseComments)
	if err != nil {
		return err
	}

	if ast.IsGenerated(file) {
		return nil
	}

	source := string(content)

	for _, group := range file.Comments {
		for _, comment := range group.List {
			text := comment.Text

			if strings.Contains(text, "Licensed under the Apache License") {
				before, after, found := strings.Cut(source, text)
				if !found {
					return fmt.Errorf("could not locate license header in %s", path)
				}
				// Keep the license out of package documentation so gofmt leaves it alone.
				return syncFile(path, []byte(before+string(header)+"\n"+strings.TrimLeft(after, "\r\n")))
			}

			if strings.Contains(text, "Copyright") || strings.Contains(text, "SPDX-License-Identifier") {
				return fmt.Errorf("unrecognized license header in %s", path)
			}
		}
	}

	return syncFile(path, []byte(string(header)+"\n"+source))
}

func syncFile(path string, content []byte) error {
	current, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if bytes.Equal(current, content) {
		return nil
	}

	log.Println("Updating:", path)
	return os.WriteFile(path, content, 0644)
}
