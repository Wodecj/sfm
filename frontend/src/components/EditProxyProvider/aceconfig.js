import ace from 'ace-builds'

import modeYamlUrl from 'ace-builds/src-noconflict/mode-yaml?url'
ace.config.setModuleUrl('ace/mode/yaml', modeYamlUrl)

import themeGithubUrl from 'ace-builds/src-noconflict/theme-github?url'
ace.config.setModuleUrl('ace/theme/github', themeGithubUrl)

import themeChromeUrl from 'ace-builds/src-noconflict/theme-chrome?url'
ace.config.setModuleUrl('ace/theme/chrome', themeChromeUrl)

import themeMonokaiUrl from 'ace-builds/src-noconflict/theme-monokai?url'
ace.config.setModuleUrl('ace/theme/monokai', themeMonokaiUrl)

import workerBaseUrl from 'ace-builds/src-noconflict/worker-base?url'
ace.config.setModuleUrl('ace/mode/base', workerBaseUrl)

import workerYamlUrl from 'ace-builds/src-noconflict/worker-yaml?url'
ace.config.setModuleUrl('ace/mode/yaml_worker', workerYamlUrl)

import snippetsYamlUrl from 'ace-builds/src-noconflict/snippets/yaml?url'
ace.config.setModuleUrl('ace/snippets/javascript', snippetsYamlUrl)

import 'ace-builds/src-noconflict/ext-language_tools'
ace.require("ace/ext/language_tools")
