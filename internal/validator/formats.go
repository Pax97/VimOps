package validator

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"

	"vimops/internal/model"
)

// Additional built-in FormatValidator keys for zero-code multi-domain authoring.
const (
	FormatJSON        = "json"
	FormatTOML        = "toml"
	FormatTextPattern = "text_pattern"
)

// JSONValidator validates strict JSON syntax and evaluates SemanticAssertions using the shared YAML/JSON node engine.
type JSONValidator struct{}

// Format returns "json".
func (JSONValidator) Format() string { return FormatJSON }

// Validate checks strict JSON syntax and evaluates all SemanticAssertions.
func (JSONValidator) Validate(content string, spec model.ValidationSpec, lang model.Lang) Report {
	rep := Report{
		Format:     FormatJSON,
		Tier:       "offline",
		TotalCount: len(spec.Assertions),
		Assertions: make([]AssertionResult, 0, len(spec.Assertions)),
	}
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		rep.SyntaxOK = false
		rep.ErrorLine = 1
		if lang == model.LangVI {
			rep.SyntaxError = "Nội dung JSON trống"
		} else {
			rep.SyntaxError = "Empty JSON content"
		}
		return rep
	}
	var raw any
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		rep.SyntaxOK = false
		rep.SyntaxError = singleLineError(err.Error())
		rep.ErrorLine = lineFromJSONError(content, err)
		return rep
	}
	// JSON is valid YAML 1.2; decode via yaml.v3 to reuse the exact path query & assertion engine with line numbers.
	sub := NewK8sYAMLValidator(FormatJSON).Validate(content, spec, lang)
	sub.Format = FormatJSON
	return sub
}

func lineFromJSONError(content string, err error) int {
	if synErr, ok := err.(*json.SyntaxError); ok && synErr.Offset > 0 {
		off := int(synErr.Offset)
		if off > len(content) {
			off = len(content)
		}
		return strings.Count(content[:off], "\n") + 1
	}
	return 1
}

// TOMLValidator validates strict TOML syntax and evaluates SemanticAssertions using the shared node query engine.
type TOMLValidator struct{}

// Format returns "toml".
func (TOMLValidator) Format() string { return FormatTOML }

// Validate parses TOML strictly, normalizes into a yaml.Node tree, and evaluates all SemanticAssertions.
func (TOMLValidator) Validate(content string, spec model.ValidationSpec, lang model.Lang) Report {
	rep := Report{
		Format:     FormatTOML,
		Tier:       "offline",
		TotalCount: len(spec.Assertions),
		Assertions: make([]AssertionResult, 0, len(spec.Assertions)),
	}
	if strings.TrimSpace(content) == "" {
		rep.SyntaxOK = false
		rep.ErrorLine = 1
		if lang == model.LangVI {
			rep.SyntaxError = "Nội dung TOML trống"
		} else {
			rep.SyntaxError = "Empty TOML content"
		}
		return rep
	}
	var data map[string]any
	if _, err := toml.Decode(content, &data); err != nil {
		rep.SyntaxOK = false
		rep.SyntaxError = singleLineError(err.Error())
		rep.ErrorLine = extractYAMLErrorLine(err.Error())
		return rep
	}
	yamlBytes, err := yaml.Marshal(data)
	if err != nil {
		rep.SyntaxOK = false
		rep.SyntaxError = fmt.Sprintf("marshal decoded TOML: %v", err)
		rep.ErrorLine = 1
		return rep
	}
	sub := NewK8sYAMLValidator(FormatTOML).Validate(string(yamlBytes), spec, lang)
	sub.Format = FormatTOML
	return sub
}

// TextPatternValidator validates raw config text (Nginx, Dockerfile, Systemd, HCL, SQL, Bash)
// using semantic assertions over the full content ("content" / ".") or trimmed lines ("lines").
type TextPatternValidator struct{}

// Format returns "text_pattern".
func (TextPatternValidator) Format() string { return FormatTextPattern }

// Validate checks non-empty text and evaluates every assertion against full text or lines.
func (TextPatternValidator) Validate(content string, spec model.ValidationSpec, lang model.Lang) Report {
	rep := Report{
		Format:     FormatTextPattern,
		Tier:       "offline",
		TotalCount: len(spec.Assertions),
		Assertions: make([]AssertionResult, 0, len(spec.Assertions)),
	}
	if strings.TrimSpace(content) == "" {
		rep.SyntaxOK = false
		rep.ErrorLine = 1
		if lang == model.LangVI {
			rep.SyntaxError = "Nội dung file cấu hình trống"
		} else {
			rep.SyntaxError = "Empty config file content"
		}
		return rep
	}

	rep.SyntaxOK = true
	allPassed := true
	rawLines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")

	for _, a := range spec.Assertions {
		res := evalTextAssertion(content, rawLines, a, lang)
		if res.Passed {
			rep.PassedCount++
		} else {
			allPassed = false
		}
		rep.Assertions = append(rep.Assertions, res)
	}
	rep.Passed = allPassed
	return rep
}

func evalTextAssertion(content string, rawLines []string, a model.SemanticAssertion, lang model.Lang) AssertionResult {
	lbl := a.Label.Get(lang)
	if lbl == "" {
		lbl = fmt.Sprintf("%s %s", a.Path, a.Op)
	}
	op := strings.ToLower(strings.TrimSpace(a.Op))
	pathKey := strings.ToLower(strings.TrimSpace(a.Path))
	if pathKey == "" {
		pathKey = "content"
	}

	var ok bool
	var detail string

	switch op {
	case "contains":
		needle := fmt.Sprint(a.Value)
		if pathKey == "lines" {
			for _, ln := range rawLines {
				if strings.TrimSpace(ln) == strings.TrimSpace(needle) {
					ok = true
					break
				}
			}
			if !ok {
				detail = fmt.Sprintf("missing line %q", needle)
			}
		} else {
			ok = strings.Contains(content, needle)
			if !ok {
				detail = fmt.Sprintf("missing %q", needle)
			}
		}

	case "not_contains":
		needle := fmt.Sprint(a.Value)
		if pathKey == "lines" {
			ok = true
			for _, ln := range rawLines {
				if strings.TrimSpace(ln) == strings.TrimSpace(needle) {
					ok = false
					detail = fmt.Sprintf("forbidden line %q present", needle)
					break
				}
			}
		} else {
			ok = !strings.Contains(content, needle)
			if !ok {
				detail = fmt.Sprintf("must not contain %q", needle)
			}
		}

	case "regex", "not_regex":
		pattern, isStr := a.Value.(string)
		if !isStr || pattern == "" {
			detail = fmt.Sprintf("%s requires non-empty string pattern", op)
			break
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			detail = fmt.Sprintf("invalid regex %q: %v", pattern, err)
			break
		}
		matched := re.MatchString(content)
		if op == "regex" {
			ok = matched
			if !ok {
				detail = fmt.Sprintf("did not match /%s/", pattern)
			}
		} else {
			ok = !matched
			if !ok {
				detail = fmt.Sprintf("must not match /%s/", pattern)
			}
		}

	case "equals":
		want := fmt.Sprint(a.Value)
		ok = strings.TrimSpace(content) == strings.TrimSpace(want)
		if !ok {
			detail = "content does not equal expected value"
		}

	case "not_equals":
		want := fmt.Sprint(a.Value)
		ok = strings.TrimSpace(content) != strings.TrimSpace(want)
		if !ok {
			detail = "content must not equal forbidden value"
		}

	case "len_gte", "len_eq":
		wantLen, lok := toInt(a.Value)
		if !lok {
			detail = fmt.Sprintf("expected integer length, got %v", a.Value)
			break
		}
		gotLen := len(content)
		if pathKey == "lines" {
			gotLen = len(rawLines)
		}
		if op == "len_gte" {
			ok = gotLen >= wantLen
		} else {
			ok = gotLen == wantLen
		}
		if !ok {
			detail = fmt.Sprintf("length %d, expected %s %d", gotLen, op, wantLen)
		}

	default:
		detail = fmt.Sprintf("unsupported text_pattern operator %q", a.Op)
	}

	return AssertionResult{
		Label:  lbl,
		Passed: ok,
		Detail: detail,
	}
}
