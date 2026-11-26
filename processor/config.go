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
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/Chris-Greaves/stencil/utils"
	"sigs.k8s.io/yaml"
)

var (
	ErrConfigFileExtensionInvalid = errors.New("config file extension is not supported, supported extensions are .yaml, .yml and .json")
)

type Config struct {
	Metadata ConfigMetadata `yaml:"metadata"`
	Vars     ConfigVars     `yaml:"vars"`
}

type ConfigMetadata struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

type ConfigVars struct {
	Prompt map[string]ConfigPrompt `yaml:"prompt"`
	Static map[string]string       `yaml:"static"`
}

type ConfigPrompt struct {
	Type        string   `yaml:"type"`
	Description string   `yaml:"description"`
	Suggestions []string `yaml:"suggestions"`
	Default     string   `yaml:"default"`
	Options     []string `yaml:"options"`
	Required    bool     `yaml:"required"`
}

func LoadConfigFromTemplate(tmpl fs.FS) (Config, error) {
	var config Config
	configFilePath, err := getConfigFilePath(tmpl)
	if err != nil {
		return config, err
	}

	data, err := fs.ReadFile(tmpl, configFilePath)
	if err != nil {
		return config, err
	}

	fileExtension := strings.ToLower(filepath.Ext(configFilePath))
	switch fileExtension {
	case ".yaml", ".yml":
		err = yaml.Unmarshal(data, &config)
		return config, err
	case ".json":
		err = json.Unmarshal(data, &config)
		return config, err
	}

	return config, ErrConfigFileExtensionInvalid
}

// Parse Stencil Config
func getConfigFilePath(tmpl fs.FS) (string, error) {
	var configDir = "./.stencil"
	if !utils.PathExistsAndIsDirFS(tmpl, configDir) {
		return "", errors.New("stencil configuration folder not found at path: " + configDir)
	}

	if utils.PathExistsAndIsFileFS(tmpl, configDir+"/config.yaml") {
		return configDir + "/config.yaml", nil
	}

	if utils.PathExistsAndIsFileFS(tmpl, configDir+"/config.yml") {
		return configDir + "/config.yml", nil
	}

	if utils.PathExistsAndIsFileFS(tmpl, configDir+"/config.json") {
		return configDir + "/config.json", nil
	}

	return "", errors.New("no stencil config files found in: " + configDir)
}
