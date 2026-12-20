package validator

import (
	"context"
	"fmt"
	"strings"

	"vimops/internal/config"
	"vimops/internal/model"
)

// Allowlisted Tier-2 external check identifiers that JSON packs may request.
// JSON packs may NEVER specify arbitrary shell commands.
const (
	CheckK8sDryRunClient = "k8s_dry_run_client"
	CheckK8sDryRunServer = "k8s_dry_run_server"
	CheckKubeconform     = "kubeconform"
)

// Format constants registered in the default validator registry.
const (
	FormatK8sYAML = "k8s_yaml"
	FormatYAML    = "yaml"
)

// AssertionResult reports the outcome of a single semantic assertion.
type AssertionResult struct {
	Label  string `json:"label"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
	Line   int    `json:"line,omitempty"`
}

// ExternalResult reports the outcome of an optional Tier-2 external CLI or SSH check.
type ExternalResult struct {
	Ran     bool   `json:"ran"`
	Passed  bool   `json:"passed"`
	Skipped bool   `json:"skipped"`
	Tool    string `json:"tool,omitempty"`
	Mode    string `json:"mode,omitempty"`
	Message string `json:"message,omitempty"`
	Output  string `json:"output,omitempty"`
}

// Report is the JSON-serializable diagnostic result returned by a config validator.
type Report struct {
	Passed      bool              `json:"passed"`
	Format      string            `json:"format"`
	Tier        string            `json:"tier"` // "offline" or "full"
	SyntaxOK    bool              `json:"syntax_ok"`
	SyntaxError string            `json:"syntax_error,omitempty"`
	ErrorLine   int               `json:"error_line,omitempty"`
	ErrorCol    int               `json:"error_col,omitempty"`
	PassedCount int               `json:"passed_count"`
	TotalCount  int               `json:"total_count"`
	Assertions  []AssertionResult `json:"assertions"`
	External    *ExternalResult   `json:"external,omitempty"`
}

// FormatValidator parses and evaluates offline structural/semantic rules for a config format.
// Future domains (e.g. "nginx", "dockerfile", "hcl") implement this interface and register in Registry.
type FormatValidator interface {
	Format() string
	Validate(content string, spec model.ValidationSpec, lang model.Lang) Report
}

// ExternalChecker executes allowlisted read-only external CLI or SSH dry-run checks.
type ExternalChecker interface {
	Check(ctx context.Context, content string, checkKind string, cfg config.ValidatorsConfig) ExternalResult
}

// Registry maps config formats to FormatValidator adapters and orchestrates 2-tier validation.
type Registry struct {
	formats  map[string]FormatValidator
	external ExternalChecker
}

// NewRegistry creates an empty validator registry with the given external checker.
func NewRegistry(external ExternalChecker) *Registry {
	return &Registry{
		formats:  make(map[string]FormatValidator),
		external: external,
	}
}

// NewDefaultRegistry returns a registry preloaded with built-in format validators and the default CLI/SSH checker.
func NewDefaultRegistry() *Registry {
	r := NewRegistry(NewDefaultExternalChecker())
	r.RegisterFormat(NewK8sYAMLValidator(FormatK8sYAML))
	r.RegisterFormat(NewK8sYAMLValidator(FormatYAML))
	r.RegisterFormat(JSONValidator{})
	r.RegisterFormat(TOMLValidator{})
	r.RegisterFormat(TextPatternValidator{})
	return r
}

// RegisterFormat registers a FormatValidator under its normalized format name.
func (r *Registry) RegisterFormat(v FormatValidator) {
	if v == nil {
		return
	}
	key := strings.ToLower(strings.TrimSpace(v.Format()))
	if key != "" {
		r.formats[key] = v
	}
}

// HasFormat reports whether the registry supports format.
func (r *Registry) HasFormat(format string) bool {
	_, ok := r.formats[strings.ToLower(strings.TrimSpace(format))]
	return ok
}

// Validate runs Tier-1 offline semantic validation and, when tier == "full", optional Tier-2 external checks.
func (r *Registry) Validate(
	ctx context.Context,
	content string,
	spec model.ValidationSpec,
	lang model.Lang,
	cfg config.ValidatorsConfig,
	tier string,
) Report {
	normTier := strings.ToLower(strings.TrimSpace(tier))
	if normTier != "full" {
		normTier = "offline"
	}

	format := strings.ToLower(strings.TrimSpace(spec.Format))
	if format == "" {
		format = FormatK8sYAML
	}

	fv, ok := r.formats[format]
	if !ok {
		return Report{
			Passed:      false,
			Format:      format,
			Tier:        normTier,
			SyntaxOK:    false,
			SyntaxError: fmt.Sprintf("unsupported config format: %q", format),
			Assertions:  []AssertionResult{},
		}
	}

	rep := fv.Validate(content, spec, lang)
	rep.Format = format
	rep.Tier = normTier
	if rep.Assertions == nil {
		rep.Assertions = []AssertionResult{}
	}

	// Tier-2 external CLI / SSH dry-run runs only on explicit full validation when syntax is valid.
	if normTier != "full" || !rep.SyntaxOK || !cfg.Enabled {
		return rep
	}

	checkKind := strings.ToLower(strings.TrimSpace(spec.ExternalCheck))
	if checkKind == "" {
		return rep
	}

	if !IsAllowlistedExternalCheck(checkKind) {
		ext := ExternalResult{
			Ran:     false,
			Passed:  false,
			Skipped: false,
			Message: fmt.Sprintf("external check %q is not in allowlist", checkKind),
		}
		rep.External = &ext
		rep.Passed = false
		return rep
	}

	if cfg.K8s.Mode == "" || cfg.K8s.Mode == "off" {
		ext := ExternalResult{
			Ran:     false,
			Passed:  true,
			Skipped: true,
			Mode:    "off",
			Message: localizedSkipOff(lang),
		}
		rep.External = &ext
		return rep
	}

	if r.external == nil {
		return rep
	}

	ext := r.external.Check(ctx, content, checkKind, cfg)
	rep.External = &ext
	if !ext.Passed {
		if !ext.Skipped || cfg.StrictExternal {
			rep.Passed = false
		}
	}
	return rep
}

// IsKnownFormat reports whether format is registered in the default built-in registry.
func IsKnownFormat(format string) bool {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case FormatK8sYAML, FormatYAML, FormatJSON, FormatTOML, FormatTextPattern:
		return true
	default:
		return false
	}
}

// IsAllowlistedExternalCheck reports whether kind is an allowed, read-only external check identifier.
func IsAllowlistedExternalCheck(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case CheckK8sDryRunClient, CheckK8sDryRunServer, CheckKubeconform:
		return true
	default:
		return false
	}
}

// IsValidOperator reports whether op is a supported semantic assertion operator.
func IsValidOperator(op string) bool {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "exists", "not_exists", "equals", "not_equals",
		"contains", "not_contains", "regex", "not_regex",
		"gte", "lte", "len_gte", "len_eq":
		return true
	default:
		return false
	}
}

func localizedSkipOff(lang model.Lang) string {
	if lang == model.LangVI {
		return "Kiểm tra ngoài đang tắt (validators.k8s.mode = \"off\")"
	}
	return "External check disabled (validators.k8s.mode = \"off\")"
}
