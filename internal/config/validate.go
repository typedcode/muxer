package config

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// validate performs the structural checks documented under "Validation" in
// the README. It returns one human-readable problem per violation; an empty
// slice means the config is valid. Malformed JSON is reported as an error
// instead. It deliberately works on untyped JSON rather than the typed
// structs so it can report exactly what's wrong instead of a generic
// unmarshal error.
func validate(data []byte) ([]string, error) {
	var top map[string]any
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	var identifiers []string
	for key := range top {
		if !isReserved(key) {
			identifiers = append(identifiers, key)
		}
	}

	var problems []string

	if v, ok := top[keyDefaultSession]; ok {
		s, isStr := v.(string)
		switch {
		case !isStr:
			problems = append(problems, "defaultSession: must be a string")
		case !slices.Contains(identifiers, s):
			problems = append(problems, fmt.Sprintf("defaultSession: no session named %q", s))
		}
	}

	if v, ok := top[keyAlways]; ok {
		problems = append(problems, validateAlways(v, identifiers)...)
	}

	for _, id := range identifiers {
		sessObj, ok := top[id].(map[string]any)
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: must be an object", id))
			continue
		}
		problems = append(problems, validateSession(id, sessObj)...)
	}

	sort.Strings(problems)
	return problems, nil
}

func validateAlways(v any, identifiers []string) []string {
	obj, ok := v.(map[string]any)
	if !ok {
		return []string{"always: must be an object"}
	}

	var problems []string
	for key := range obj {
		if key != "name" && key != "selected" {
			problems = append(problems, fmt.Sprintf("always: unknown field %q", key))
		}
	}

	nv, hasName := obj["name"]
	name, isStr := nv.(string)
	switch {
	case !hasName:
		problems = append(problems, `always: missing "name"`)
	case !isStr:
		problems = append(problems, "always.name: must be a string")
	case !slices.Contains(identifiers, name):
		problems = append(problems, fmt.Sprintf("always.name: no session named %q", name))
	}

	if sv, ok := obj["selected"]; ok {
		if _, isBool := sv.(bool); !isBool {
			problems = append(problems, "always.selected: must be a boolean")
		}
	}

	return problems
}

func validateSession(prefix string, sess map[string]any) []string {
	var problems []string
	var windowNames []string

	if w, ok := sess["windows"]; ok {
		arr, isArr := w.([]any)
		if !isArr {
			problems = append(problems, fmt.Sprintf("%s.windows: must be an array", prefix))
		} else {
			for i, wnode := range arr {
				loc := fmt.Sprintf("%s.windows[%d]", prefix, i)
				nodeObj, ok := wnode.(map[string]any)
				if !ok {
					problems = append(problems, loc+": must be an object")
					continue
				}
				if name, ok := nodeObj["name"].(string); ok && name != "" {
					windowNames = append(windowNames, name)
				}
				problems = append(problems, validatePaneNode(loc, nodeObj)...)
			}
		}
	}

	if v, ok := sess["paneInit"]; ok && !isStringOrStringArray(v) {
		problems = append(problems, fmt.Sprintf("%s.paneInit: must be a string or an array of strings", prefix))
	}

	if v, ok := sess["selectedWindow"]; ok {
		s, isStr := v.(string)
		switch {
		case !isStr:
			problems = append(problems, fmt.Sprintf("%s.selectedWindow: must be a string", prefix))
		case !slices.Contains(windowNames, s):
			problems = append(problems, fmt.Sprintf("%s.selectedWindow: no window named %q (defined windows: %s)",
				prefix, s, strings.Join(windowNames, ", ")))
		}
	}

	for _, field := range []string{"basePath", "sessionName"} {
		if v, ok := sess[field]; ok {
			if _, isStr := v.(string); !isStr {
				problems = append(problems, fmt.Sprintf("%s.%s: must be a string", prefix, field))
			}
		}
	}

	return problems
}

func validatePaneNode(loc string, node map[string]any) []string {
	var problems []string

	_, hasSplit := node["split"]
	_, hasPanes := node["panes"]
	_, hasPath := node["path"]
	_, hasCmd := node["cmd"]
	isSplitNode := hasSplit || hasPanes

	if isSplitNode && (hasPath || hasCmd) {
		problems = append(problems, fmt.Sprintf(
			`%s: leaf fields ("path"/"cmd") cannot be combined with split fields ("split"/"panes")`, loc))
	}

	if isSplitNode {
		if sv, ok := node["split"]; ok {
			s, isStr := sv.(string)
			if _, valid := directions[s]; !isStr || !valid {
				problems = append(problems, fmt.Sprintf(
					`%s.split: must be "horizontal", "vertical", "h", or "v" (got %v)`, loc, sv))
			}
		} else {
			problems = append(problems, fmt.Sprintf(`%s: split node is missing "split"`, loc))
		}

		pv, hasPanesVal := node["panes"]
		arr, isArr := pv.([]any)
		switch {
		case !hasPanesVal || !isArr:
			problems = append(problems, fmt.Sprintf(`%s.panes: must be an array`, loc))
		case len(arr) == 0:
			problems = append(problems, fmt.Sprintf(`%s.panes: must not be empty`, loc))
		default:
			for i, child := range arr {
				childLoc := fmt.Sprintf("%s.panes[%d]", loc, i)
				childObj, ok := child.(map[string]any)
				if !ok {
					problems = append(problems, childLoc+": must be an object")
					continue
				}
				problems = append(problems, validatePaneNode(childLoc, childObj)...)
			}
		}
	} else {
		if v, ok := node["cmd"]; ok && !isStringOrStringArray(v) {
			problems = append(problems, fmt.Sprintf(`%s.cmd: must be a string or an array of strings`, loc))
		}
		if v, ok := node["path"]; ok {
			if _, isStr := v.(string); !isStr {
				problems = append(problems, fmt.Sprintf(`%s.path: must be a string`, loc))
			}
		}
	}

	if v, ok := node["name"]; ok {
		if _, isStr := v.(string); !isStr {
			problems = append(problems, fmt.Sprintf(`%s.name: must be a string`, loc))
		}
	}

	// size describes this node's own share of its parent split, so it's
	// valid on a leaf or a split alike.
	if v, ok := node["size"]; ok {
		if _, isNum := v.(float64); !isNum {
			problems = append(problems, fmt.Sprintf(`%s.size: must be a number`, loc))
		}
	}

	return problems
}

func isStringOrStringArray(v any) bool {
	if _, ok := v.(string); ok {
		return true
	}
	if arr, ok := v.([]any); ok {
		for _, e := range arr {
			if _, ok := e.(string); !ok {
				return false
			}
		}
		return true
	}
	return false
}
