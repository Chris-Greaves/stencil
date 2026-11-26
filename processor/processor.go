// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package processor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
)

type Processor struct {
	templateFS fs.FS
	outputPath string
	cfg        Config
	values     map[string]interface{}
}

func NewProcessor(tmplFS fs.FS, cfg Config, outputPath string) (Processor, error) {
	var p = Processor{
		templateFS: tmplFS,
		outputPath: outputPath,
		cfg:        cfg,
		values:     make(map[string]interface{}),
	}

	return p, nil
}

func (p *Processor) DumpConfig() string {
	return fmt.Sprintf("%v", p.cfg)
}

// Prompt user for input
func (p *Processor) PromptUserForInput() error {
	var fields []huh.Field
	fields, err := getFieldsForPrompt(p, fields)
	if err != nil {
		return err
	}
	// Ask user to provide values requested
	form := huh.NewForm(
		huh.NewGroup(
			fields...,
		),
	)
	err = form.Run()
	if err != nil {
		return err
	}

	// Collect the values provided by the user
	for _, field := range fields {
		p.values[field.GetKey()] = field.GetValue()
	}

	// Add static values
	for key, value := range p.cfg.Vars.Static {
		parsedValue, err := parseTemplateString(value, p.values)
		if err != nil {
			return errors.Join(fmt.Errorf("error parsing static value for key: %s", key), err)
		}
		p.values[key] = parsedValue
	}

	return nil
}

func (p *Processor) DumpValues() string {
	return fmt.Sprintf("%v", p.values)
}

// Execute Template
func (p *Processor) ExecuteTemplate(debug bool) error {
	return fs.WalkDir(p.templateFS, ".", func(path string, d fs.DirEntry, err error) (retErr error) {
		if debug {
			fmt.Printf("processing path: %s\n", path)
		}
		if err != nil {
			return errors.Join(errors.New("error while walking into the directory"), err)
		}

		if path == "/" || path == "." {
			// Just ignore and return nil, as there is nothing to do and we want to continue walking
			if debug {
				fmt.Println("skipping root path")
			}
			return nil
		}
		if strings.Contains(path, ".stencil") && d.IsDir() {
			// Skip the .stencil config folder and all its contents
			if debug {
				fmt.Println("skipping .stencil directory")
			}
			return filepath.SkipDir
		}

		if debug {
			fmt.Printf("processing path: %s\n", path)
		}

		parsedPath, err := parseTemplateString(path, p.values)
		if err != nil {
			return errors.Join(fmt.Errorf("error while parsing template string for path %v", path), err)
		}

		targetFullPath := filepath.Join(p.outputPath, parsedPath)

		if d.IsDir() {
			err = os.MkdirAll(targetFullPath, os.ModePerm)
			if err != nil {
				return errors.Join(fmt.Errorf("error creating directory at %v", targetFullPath), err)
			}
		} else {
			// Open the file to write the contents into.
			destinationFile, err := os.OpenFile(targetFullPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.ModePerm)
			if err != nil {
				return errors.Join(fmt.Errorf("error creating file at %v", targetFullPath), err)
			}
			defer func() { // Putting the close in a deferred function to appease the linter
				retErr = errors.Join(retErr, destinationFile.Close())
			}()

			err = parseTemplateFileFS(p.templateFS, path, p.values, destinationFile)
			if err != nil {
				return errors.Join(fmt.Errorf("error while parsing template file for path %v", path), err)
			}
		}

		fmt.Printf("%s -> %s\n", path, targetFullPath)
		return nil
	})
}
