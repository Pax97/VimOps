package validator

import (
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"vimops/internal/model"
)

var yamlLineErrRe = regexp.MustCompile(`line\s+(\d+)`)

// K8sYAMLValidator validates single- and multi-document YAML/Kubernetes manifests semantically.
type K8sYAMLValidator struct {
	format string
}

// NewK8sYAMLValidator creates a YAML/K8s semantic validator bound to format (e.g. "k8s_yaml" or "yaml").
func NewK8sYAMLValidator(format string) *K8sYAMLValidator {
	if strings.TrimSpace(format) == "" {
		format = FormatK8sYAML
	}
	return &K8sYAMLValidator{format: format}
}

// Format returns the registered format key.
func (v *K8sYAMLValidator) Format() string {
	return v.format
}

// Validate parses all non-empty YAML documents and evaluates every SemanticAssertion.
func (v *K8sYAMLValidator) Validate(content string, spec model.ValidationSpec, lang model.Lang) Report {
	rep := Report{
		Format:     v.format,
		Tier:       "offline",
		TotalCount: len(spec.Assertions),
		Assertions: make([]AssertionResult, 0, len(spec.Assertions)),
	}

	docs, errLine, parseErr := parseMultiDocYAML(content)
	if parseErr != nil {
		rep.SyntaxOK = false
		rep.SyntaxError = singleLineError(parseErr.Error())
		rep.ErrorLine = errLine
		return rep
	}
	if len(docs) == 0 {
		rep.SyntaxOK = false
		if lang == model.LangVI {
			rep.SyntaxError = "Nội dung YAML trống (chưa có tài liệu nào)"
		} else {
			rep.SyntaxError = "Empty YAML content (no documents found)"
		}
		rep.ErrorLine = 1
		return rep
	}

	rep.SyntaxOK = true
	allPassed := true

	for _, a := range spec.Assertions {
		res := evaluateAssertion(docs, a, lang)
		if res.Passed {
			rep.PassedCount++
		} else {
			allPassed = false
		}
		rep.Assertions = append(rep.Assertions, res)
	}

	rep.Passed = rep.SyntaxOK && allPassed
	return rep
}

func parseMultiDocYAML(content string) ([]*yaml.Node, int, error) {
	dec := yaml.NewDecoder(strings.NewReader(content))
	var docs []*yaml.Node
	for {
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, extractYAMLErrorLine(err.Error()), err
		}
		if node.Kind == 0 {
			continue
		}
		root := &node
		if root.Kind == yaml.DocumentNode {
			if len(root.Content) == 0 {
				continue
			}
			root = root.Content[0]
		}
		if root.Kind == yaml.ScalarNode && root.Tag == "!!null" && strings.TrimSpace(root.Value) == "" {
			continue
		}
		docs = append(docs, root)
	}
	return docs, 0, nil
}

func extractYAMLErrorLine(errMsg string) int {
	m := yamlLineErrRe.FindStringSubmatch(errMsg)
	if len(m) >= 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return n
		}
	}
	return 1
}

func evaluateAssertion(docs []*yaml.Node, a model.SemanticAssertion, lang model.Lang) AssertionResult {
	lbl := a.Label.Get(lang)
	if lbl == "" {
		lbl = fmt.Sprintf("%s %s", a.Path, a.Op)
	}

	targets, matchErr := selectDocuments(docs, a.DocMatch)
	if matchErr != nil {
		return AssertionResult{
			Label:  lbl,
			Passed: false,
			Detail: matchErr.Error(),
		}
	}

	op := strings.ToLower(strings.TrimSpace(a.Op))
	if !IsValidOperator(op) {
		return AssertionResult{
			Label:  lbl,
			Passed: false,
			Detail: fmt.Sprintf("unsupported operator %q", a.Op),
		}
	}

	// Evaluate across selected documents (normally 1 doc; for multi-doc DocMatch matches all qualifying docs).
	var lastDetail string
	var lastLine int
	for _, doc := range targets {
		nodes, qErr := queryNode(doc, a.Path)
		if qErr != nil {
			lastDetail = qErr.Error()
			continue
		}
		ok, detail, line := evalOperator(nodes, op, a.Value, doc.Line)
		if ok {
			return AssertionResult{
				Label:  lbl,
				Passed: true,
				Line:   line,
			}
		}
		lastDetail = detail
		lastLine = line
	}

	return AssertionResult{
		Label:  lbl,
		Passed: false,
		Detail: lastDetail,
		Line:   lastLine,
	}
}

func selectDocuments(docs []*yaml.Node, dm *model.DocMatch) ([]*yaml.Node, error) {
	if dm == nil {
		return docs[:1], nil
	}
	if dm.Index != nil {
		idx := *dm.Index
		if idx < 0 || idx >= len(docs) {
			return nil, fmt.Errorf("document index %d out of range (found %d documents)", idx, len(docs))
		}
		doc := docs[idx]
		if !docMatchesMeta(doc, dm) {
			return nil, fmt.Errorf("document #%d does not match selector (%s)", idx, formatDocMatch(dm))
		}
		return []*yaml.Node{doc}, nil
	}

	var matched []*yaml.Node
	for _, doc := range docs {
		if docMatchesMeta(doc, dm) {
			matched = append(matched, doc)
		}
	}
	if len(matched) == 0 {
		return nil, fmt.Errorf("no YAML document matches %s", formatDocMatch(dm))
	}
	return matched, nil
}

func docMatchesMeta(doc *yaml.Node, dm *model.DocMatch) bool {
	if dm.Kind != "" && !strings.EqualFold(scalarAtPath(doc, "kind"), dm.Kind) {
		return false
	}
	if dm.APIVersion != "" && scalarAtPath(doc, "apiVersion") != dm.APIVersion {
		return false
	}
	if dm.Name != "" && scalarAtPath(doc, "metadata.name") != dm.Name {
		return false
	}
	if dm.Namespace != "" && scalarAtPath(doc, "metadata.namespace") != dm.Namespace {
		return false
	}
	return true
}

func formatDocMatch(dm *model.DocMatch) string {
	var parts []string
	if dm.Kind != "" {
		parts = append(parts, "kind="+dm.Kind)
	}
	if dm.APIVersion != "" {
		parts = append(parts, "apiVersion="+dm.APIVersion)
	}
	if dm.Name != "" {
		parts = append(parts, "name="+dm.Name)
	}
	if dm.Namespace != "" {
		parts = append(parts, "namespace="+dm.Namespace)
	}
	if dm.Index != nil {
		parts = append(parts, fmt.Sprintf("index=%d", *dm.Index))
	}
	if len(parts) == 0 {
		return "document"
	}
	return strings.Join(parts, ", ")
}

func scalarAtPath(doc *yaml.Node, path string) string {
	nodes, err := queryNode(doc, path)
	if err != nil || len(nodes) == 0 {
		return ""
	}
	n := derefAlias(nodes[0])
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	return ""
}

// --- Path Tokenizer & Evaluator ---

type pathSegmentKind int

const (
	segKey pathSegmentKind = iota
	segIndex
	segWildcard
	segFilter
)

type pathSegment struct {
	kind      pathSegmentKind
	key       string
	index     int
	filterKey string
	filterVal string
}

func parsePath(path string) ([]pathSegment, error) {
	p := strings.TrimSpace(path)
	if p == "" {
		return nil, nil
	}

	var segs []pathSegment
	i := 0
	n := len(p)

	for i < n {
		if p[i] == '.' {
			i++
			continue
		}
		if p[i] == '[' {
			end := findClosingBracket(p, i)
			if end < 0 {
				return nil, fmt.Errorf("unclosed '[' in path %q", path)
			}
			inner := strings.TrimSpace(p[i+1 : end])
			seg, err := parseBracketSegment(inner, path)
			if err != nil {
				return nil, err
			}
			segs = append(segs, seg)
			i = end + 1
			continue
		}

		start := i
		for i < n && p[i] != '.' && p[i] != '[' {
			i++
		}
		key := strings.TrimSpace(p[start:i])
		if key != "" {
			segs = append(segs, pathSegment{kind: segKey, key: key})
		}
	}
	return segs, nil
}

func findClosingBracket(s string, openIdx int) int {
	var quote byte
	for i := openIdx + 1; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			continue
		}
		if ch == ']' {
			return i
		}
	}
	return -1
}

func parseBracketSegment(inner, fullPath string) (pathSegment, error) {
	if inner == "" {
		return pathSegment{}, fmt.Errorf("empty brackets in path %q", fullPath)
	}
	if inner == "*" {
		return pathSegment{kind: segWildcard}, nil
	}
	if (strings.HasPrefix(inner, "'") && strings.HasSuffix(inner, "'")) ||
		(strings.HasPrefix(inner, "\"") && strings.HasSuffix(inner, "\"")) {
		if len(inner) >= 2 {
			return pathSegment{kind: segKey, key: inner[1 : len(inner)-1]}, nil
		}
	}
	if idx, err := strconv.Atoi(inner); err == nil {
		if idx < 0 {
			return pathSegment{}, fmt.Errorf("negative index %d in path %q", idx, fullPath)
		}
		return pathSegment{kind: segIndex, index: idx}, nil
	}
	if eq := strings.IndexByte(inner, '='); eq > 0 {
		fk := strings.TrimSpace(inner[:eq])
		fv := strings.TrimSpace(inner[eq+1:])
		fv = strings.Trim(fv, `"'`)
		if fk == "" {
			return pathSegment{}, fmt.Errorf("empty filter key in path %q", fullPath)
		}
		return pathSegment{kind: segFilter, filterKey: fk, filterVal: fv}, nil
	}
	return pathSegment{kind: segKey, key: inner}, nil
}

func queryNode(root *yaml.Node, path string) ([]*yaml.Node, error) {
	if root == nil {
		return nil, nil
	}
	segs, err := parsePath(path)
	if err != nil {
		return nil, err
	}
	cur := []*yaml.Node{derefAlias(root)}

	for _, seg := range segs {
		var next []*yaml.Node
		for _, node := range cur {
			n := derefAlias(node)
			if n == nil {
				continue
			}
			switch seg.kind {
			case segKey:
				if n.Kind == yaml.MappingNode {
					for i := 0; i+1 < len(n.Content); i += 2 {
						if n.Content[i].Value == seg.key {
							next = append(next, derefAlias(n.Content[i+1]))
						}
					}
				}
			case segIndex:
				if n.Kind == yaml.SequenceNode && seg.index < len(n.Content) {
					next = append(next, derefAlias(n.Content[seg.index]))
				}
			case segWildcard:
				if n.Kind == yaml.SequenceNode {
					for _, item := range n.Content {
						next = append(next, derefAlias(item))
					}
				} else if n.Kind == yaml.MappingNode {
					for i := 1; i < len(n.Content); i += 2 {
						next = append(next, derefAlias(n.Content[i]))
					}
				}
			case segFilter:
				if n.Kind == yaml.SequenceNode {
					for _, item := range n.Content {
						elem := derefAlias(item)
						if elem != nil && nodeMatchesFilter(elem, seg.filterKey, seg.filterVal) {
							next = append(next, elem)
						}
					}
				}
			}
		}
		cur = next
		if len(cur) == 0 {
			break
		}
	}
	return cur, nil
}

func nodeMatchesFilter(item *yaml.Node, key, expectedVal string) bool {
	vals, err := queryNode(item, key)
	if err != nil || len(vals) == 0 {
		return false
	}
	for _, v := range vals {
		vn := derefAlias(v)
		if vn == nil {
			continue
		}
		switch vn.Kind {
		case yaml.ScalarNode:
			if vn.Value == expectedVal {
				return true
			}
		case yaml.SequenceNode:
			for _, elem := range vn.Content {
				en := derefAlias(elem)
				if en != nil && en.Kind == yaml.ScalarNode && en.Value == expectedVal {
					return true
				}
			}
		}
	}
	return false
}

func derefAlias(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

func isNullNode(n *yaml.Node) bool {
	n = derefAlias(n)
	return n == nil || (n.Kind == yaml.ScalarNode && n.Tag == "!!null")
}

// --- Operator Evaluation ---

func evalOperator(nodes []*yaml.Node, op string, expected any, fallbackLine int) (bool, string, int) {
	nonNull := make([]*yaml.Node, 0, len(nodes))
	for _, n := range nodes {
		if !isNullNode(n) {
			nonNull = append(nonNull, n)
		}
	}

	line := fallbackLine
	if len(nonNull) > 0 && nonNull[0].Line > 0 {
		line = nonNull[0].Line
	}

	switch op {
	case "exists":
		if len(nonNull) > 0 {
			return true, "", line
		}
		return false, "expected field to exist", line

	case "not_exists":
		if len(nonNull) == 0 {
			return true, "", fallbackLine
		}
		return false, fmt.Sprintf("expected field to be absent (found at line %d)", line), line

	case "equals":
		if len(nonNull) == 0 {
			return false, fmt.Sprintf("field missing (expected %v)", expected), line
		}
		for _, n := range nonNull {
			val := decodeNodeValue(n)
			if valuesEqual(val, expected) {
				return true, "", n.Line
			}
		}
		return false, fmt.Sprintf("got %s, expected %s", briefValue(decodeNodeValue(nonNull[0])), briefValue(expected)), line

	case "not_equals":
		if len(nonNull) == 0 {
			return false, "field missing", line
		}
		for _, n := range nonNull {
			val := decodeNodeValue(n)
			if valuesEqual(val, expected) {
				return false, fmt.Sprintf("value must not equal %s", briefValue(expected)), n.Line
			}
		}
		return true, "", line

	case "contains":
		if len(nonNull) == 0 {
			return false, fmt.Sprintf("field missing (expected to contain %s)", briefValue(expected)), line
		}
		for _, n := range nonNull {
			val := decodeNodeValue(n)
			if valueContains(val, expected) {
				return true, "", n.Line
			}
		}
		return false, fmt.Sprintf("got %s, expected to contain %s", briefValue(decodeNodeValue(nonNull[0])), briefValue(expected)), line

	case "not_contains":
		for _, n := range nonNull {
			val := decodeNodeValue(n)
			if valueContains(val, expected) {
				return false, fmt.Sprintf("must not contain %s", briefValue(expected)), n.Line
			}
		}
		return true, "", line

	case "regex", "not_regex":
		pattern, ok := expected.(string)
		if !ok || pattern == "" {
			return false, fmt.Sprintf("%s operator requires non-empty string pattern", op), line
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return false, fmt.Sprintf("invalid regex %q: %v", pattern, err), line
		}
		if op == "not_regex" {
			for _, n := range nonNull {
				s := fmt.Sprint(decodeNodeValue(n))
				if re.MatchString(s) {
					return false, fmt.Sprintf("got %s, must not match /%s/", briefValue(s), pattern), n.Line
				}
			}
			return true, "", line
		}
		if len(nonNull) == 0 {
			return false, fmt.Sprintf("field missing (expected regex %q)", pattern), line
		}
		for _, n := range nonNull {
			s := fmt.Sprint(decodeNodeValue(n))
			if re.MatchString(s) {
				return true, "", n.Line
			}
		}
		return false, fmt.Sprintf("got %s, did not match /%s/", briefValue(decodeNodeValue(nonNull[0])), pattern), line

	case "gte", "lte":
		if len(nonNull) == 0 {
			return false, fmt.Sprintf("field missing (expected %s %s)", op, briefValue(expected)), line
		}
		wantNum, ok := toNumericValue(expected)
		if !ok {
			return false, fmt.Sprintf("expected numeric threshold, got %s", briefValue(expected)), line
		}
		for _, n := range nonNull {
			gotNum, gok := toNumericValue(decodeNodeValue(n))
			if !gok {
				continue
			}
			if op == "gte" && gotNum >= wantNum {
				return true, "", n.Line
			}
			if op == "lte" && gotNum <= wantNum {
				return true, "", n.Line
			}
		}
		return false, fmt.Sprintf("got %s, expected %s %s", briefValue(decodeNodeValue(nonNull[0])), op, briefValue(expected)), line

	case "len_gte", "len_eq":
		if len(nonNull) == 0 {
			return false, fmt.Sprintf("field missing (expected %s %v)", op, expected), line
		}
		wantLen, ok := toInt(expected)
		if !ok {
			return false, fmt.Sprintf("expected integer length, got %v", expected), line
		}
		for _, n := range nonNull {
			gotLen, lok := nodeLength(n)
			if !lok {
				continue
			}
			if op == "len_gte" && gotLen >= wantLen {
				return true, "", n.Line
			}
			if op == "len_eq" && gotLen == wantLen {
				return true, "", n.Line
			}
		}
		gotLen, _ := nodeLength(nonNull[0])
		return false, fmt.Sprintf("length is %d, expected %s %d", gotLen, op, wantLen), line
	}

	return false, fmt.Sprintf("unknown operator %q", op), line
}

func decodeNodeValue(n *yaml.Node) any {
	n = derefAlias(n)
	if n == nil {
		return nil
	}
	var out any
	if err := n.Decode(&out); err != nil {
		return n.Value
	}
	return out
}

func nodeLength(n *yaml.Node) (int, bool) {
	n = derefAlias(n)
	if n == nil {
		return 0, false
	}
	switch n.Kind {
	case yaml.SequenceNode:
		return len(n.Content), true
	case yaml.MappingNode:
		return len(n.Content) / 2, true
	case yaml.ScalarNode:
		return len(n.Value), true
	default:
		return 0, false
	}
}

func valuesEqual(actual, expected any) bool {
	if actual == nil && expected == nil {
		return true
	}
	if actual == nil || expected == nil {
		return false
	}
	// Numeric comparison handles int vs float64 (JSON unmarshals numbers as float64).
	if af, aok := toFloat(actual); aok {
		if ef, eok := toFloat(expected); eok {
			return math.Abs(af-ef) < 1e-9
		}
	}
	// Bool equality.
	if ab, aok := actual.(bool); aok {
		if eb, eok := expected.(bool); eok {
			return ab == eb
		}
	}
	// Slice deep equality.
	if as, aok := actual.([]any); aok {
		if es, eok := toAnySlice(expected); eok {
			if len(as) != len(es) {
				return false
			}
			for i := range as {
				if !valuesEqual(as[i], es[i]) {
					return false
				}
			}
			return true
		}
	}
	// Map deep equality.
	if am, aok := toStringMap(actual); aok {
		if em, eok := toStringMap(expected); eok {
			if len(am) != len(em) {
				return false
			}
			for k, ev := range em {
				av, exists := am[k]
				if !exists || !valuesEqual(av, ev) {
					return false
				}
			}
			return true
		}
	}
	return reflect.DeepEqual(actual, expected)
}

func valueContains(actual, expected any) bool {
	switch a := actual.(type) {
	case string:
		return strings.Contains(a, fmt.Sprint(expected))
	case []any:
		expMap, expIsMap := toStringMap(expected)
		for _, elem := range a {
			if expIsMap {
				if elemMap, ok := toStringMap(elem); ok && mapSuperset(elemMap, expMap) {
					return true
				}
			} else if valuesEqual(elem, expected) {
				return true
			}
		}
		return false
	default:
		if am, ok := toStringMap(actual); ok {
			if em, eok := toStringMap(expected); eok {
				return mapSuperset(am, em)
			}
			key := fmt.Sprint(expected)
			_, exists := am[key]
			return exists
		}
		return false
	}
}

func mapSuperset(sup, sub map[string]any) bool {
	for k, sv := range sub {
		av, ok := sup[k]
		if !ok {
			return false
		}
		if sm, sok := toStringMap(sv); sok {
			am, aok := toStringMap(av)
			if !aok || !mapSuperset(am, sm) {
				return false
			}
			continue
		}
		if ss, sok := toAnySlice(sv); sok {
			as, aok := toAnySlice(av)
			if !aok {
				return false
			}
			// Every expected item in sub-slice must appear in actual slice.
			for _, item := range ss {
				if !valueContains(as, item) {
					return false
				}
			}
			continue
		}
		if !valuesEqual(av, sv) {
			return false
		}
	}
	return true
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case float32:
		return float64(x), true
	default:
		return 0, false
	}
}

func toInt(v any) (int, bool) {
	f, ok := toFloat(v)
	if !ok {
		return 0, false
	}
	return int(f), true
}

// toNumericValue converts numbers and common Kubernetes CPU/memory quantity strings (e.g. "250m", "256Mi", "1Gi").
func toNumericValue(v any) (float64, bool) {
	if f, ok := toFloat(v); ok {
		return f, true
	}
	s, ok := v.(string)
	if !ok {
		return 0, false
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, true
	}
	suffixes := []struct {
		suffix string
		mult   float64
	}{
		{"Ki", 1024},
		{"Mi", 1024 * 1024},
		{"Gi", 1024 * 1024 * 1024},
		{"Ti", 1024 * 1024 * 1024 * 1024},
		{"m", 0.001},
		{"k", 1e3},
		{"M", 1e6},
		{"G", 1e9},
	}
	for _, item := range suffixes {
		if strings.HasSuffix(s, item.suffix) {
			numPart := strings.TrimSuffix(s, item.suffix)
			if f, err := strconv.ParseFloat(numPart, 64); err == nil {
				return f * item.mult, true
			}
		}
	}
	return 0, false
}

func toAnySlice(v any) ([]any, bool) {
	switch s := v.(type) {
	case []any:
		return s, true
	case []string:
		out := make([]any, len(s))
		for i, item := range s {
			out[i] = item
		}
		return out, true
	default:
		return nil, false
	}
}

func singleLineError(s string) string {
	fields := strings.Fields(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", " "), "\n", " "))
	return strings.Join(fields, " ")
}

func briefValue(v any) string {
	s := singleLineError(fmt.Sprint(v))
	runes := []rune(s)
	if len(runes) > 64 {
		return string(runes[:61]) + "..."
	}
	return s
}

func toStringMap(v any) (map[string]any, bool) {
	switch m := v.(type) {
	case map[string]any:
		return m, true
	case map[any]any:
		out := make(map[string]any, len(m))
		for k, val := range m {
			out[fmt.Sprint(k)] = val
		}
		return out, true
	default:
		return nil, false
	}
}
