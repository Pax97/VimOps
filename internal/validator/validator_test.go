package validator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vimops/internal/config"
	"vimops/internal/model"
)

func TestK8sYAMLValidatorOperatorsAndPaths(t *testing.T) {
	manifest := `---
apiVersion: v1
kind: Namespace
metadata:
  name: payments
  labels:
    pod-security.kubernetes.io/enforce: restricted
    env: prod
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gw
  namespace: payments
spec:
  replicas: 3
  template:
    spec:
      defaults: &sec
        runAsNonRoot: true
      securityContext: *sec
      containers:
        - name: app
          image: ghcr.io/acme/api:1.4.2
          resources:
            requests:
              cpu: 250m
              memory: 256Mi
            limits:
              memory: 512Mi
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop:
                - ALL
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP
        - name: metrics
          image: prom/exporter:0.9.1
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny
  namespace: payments
spec:
  podSelector: {}
  policyTypes:
    - Ingress
    - Egress
---
`

	idx0 := 0
	spec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatK8sYAML,
		Assertions: []model.SemanticAssertion{
			{
				Label:    model.BilingualText{EN: "Namespace restricted PSS", VI: "Namespace bật PSS restricted"},
				DocMatch: &model.DocMatch{Kind: "Namespace", Name: "payments", Index: &idx0},
				Path:     "metadata.labels['pod-security.kubernetes.io/enforce']",
				Op:       "equals",
				Value:    "restricted",
			},
			{
				Label:    model.BilingualText{EN: "Replicas == 3"},
				DocMatch: &model.DocMatch{Kind: "Deployment", APIVersion: "apps/v1", Name: "api-gw", Namespace: "payments"},
				Path:     "spec.replicas",
				Op:       "equals",
				Value:    float64(3), // simulates JSON decode float64
			},
			{
				Label:    model.BilingualText{EN: "Alias runAsNonRoot"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.securityContext.runAsNonRoot",
				Op:       "equals",
				Value:    true,
			},
			{
				Label:    model.BilingualText{EN: "Container app drops ALL"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[name=app].securityContext.capabilities.drop",
				Op:       "contains",
				Value:    "ALL",
			},
			{
				Label:    model.BilingualText{EN: "No latest image tag"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[*].image",
				Op:       "not_contains",
				Value:    ":latest",
			},
			{
				Label:    model.BilingualText{EN: "Semver image regex"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[0].image",
				Op:       "regex",
				Value:    `:[0-9]+\.[0-9]+\.[0-9]+$`,
			},
			{
				Label:    model.BilingualText{EN: "CPU request >= 200m"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[name=app].resources.requests.cpu",
				Op:       "gte",
				Value:    "200m",
			},
			{
				Label:    model.BilingualText{EN: "Memory limit <= 1Gi"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[name=app].resources.limits.memory",
				Op:       "lte",
				Value:    "1Gi",
			},
			{
				Label:    model.BilingualText{EN: "Has >= 2 containers"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers",
				Op:       "len_gte",
				Value:    2,
			},
			{
				Label:    model.BilingualText{EN: "Port 8080 TCP via superset map"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[name=app].ports",
				Op:       "contains",
				Value:    map[string]any{"containerPort": 8080, "protocol": "TCP"},
			},
			{
				Label:    model.BilingualText{EN: "No hostNetwork"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.hostNetwork",
				Op:       "not_exists",
			},
			{
				Label:    model.BilingualText{EN: "AllowPrivilegeEscalation not true"},
				DocMatch: &model.DocMatch{Kind: "Deployment"},
				Path:     "spec.template.spec.containers[name=app].securityContext.allowPrivilegeEscalation",
				Op:       "not_equals",
				Value:    true,
			},
			{
				Label:    model.BilingualText{EN: "Default-deny empty podSelector"},
				DocMatch: &model.DocMatch{Kind: "NetworkPolicy", Name: "default-deny"},
				Path:     "spec.podSelector",
				Op:       "len_eq",
				Value:    0,
			},
			{
				Label:    model.BilingualText{EN: "Default-deny policyTypes exists"},
				DocMatch: &model.DocMatch{Kind: "NetworkPolicy", Name: "default-deny"},
				Path:     "spec.policyTypes",
				Op:       "exists",
			},
		},
	}

	reg := NewDefaultRegistry()
	rep := reg.Validate(context.Background(), manifest, spec, model.LangVI, config.Default().Validators, "offline")
	if !rep.Passed || !rep.SyntaxOK {
		t.Fatalf("expected all assertions to pass, got passed=%v syntax=%v assertions=%+v", rep.Passed, rep.SyntaxOK, rep.Assertions)
	}
	if rep.PassedCount != len(spec.Assertions) || rep.TotalCount != len(spec.Assertions) {
		t.Errorf("count mismatch: passed=%d total=%d want=%d", rep.PassedCount, rep.TotalCount, len(spec.Assertions))
	}
}

func TestK8sYAMLValidatorErrorsAndEdgeCases(t *testing.T) {
	v := NewK8sYAMLValidator("")
	if v.Format() != FormatK8sYAML {
		t.Errorf("default format = %q, want %q", v.Format(), FormatK8sYAML)
	}

	// 1. Empty YAML (VI & EN)
	repVI := v.Validate("   \n---\n# comment only\n", model.ValidationSpec{}, model.LangVI)
	if repVI.SyntaxOK || repVI.Passed || repVI.ErrorLine != 1 {
		t.Errorf("expected empty YAML VI failure, got %+v", repVI)
	}
	repEN := v.Validate("", model.ValidationSpec{}, model.LangEN)
	if repEN.SyntaxOK || !strings.Contains(repEN.SyntaxError, "Empty") {
		t.Errorf("expected empty YAML EN failure, got %+v", repEN)
	}

	// 2. Broken YAML syntax line extraction
	broken := "apiVersion: v1\nkind: Pod\nmetadata:\n  name: [unclosed\n"
	repBad := v.Validate(broken, model.ValidationSpec{}, model.LangEN)
	if repBad.SyntaxOK || repBad.Passed || repBad.ErrorLine < 1 {
		t.Errorf("expected syntax error with line >= 1, got %+v", repBad)
	}

	// 3. Failing assertions & invalid operators / paths / doc selectors
	idx99 := 99
	idx0 := 0
	yamlDoc := `
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: reader
rules:
  - apiGroups: [""]
    resources: ["secrets"]
    verbs: ["get", "list", "*"]
`
	spec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatK8sYAML,
		Assertions: []model.SemanticAssertion{
			{Path: "rules[resources=secrets].verbs", Op: "not_contains", Value: "*"},
			{Path: "metadata.name", Op: "equals", Value: "wrong"},
			{Path: "metadata.name", Op: "not_equals", Value: "reader"},
			{Path: "metadata.missing", Op: "exists"},
			{Path: "metadata.name", Op: "not_exists"},
			{Path: "metadata.name", Op: "regex", Value: "[invalid"},
			{Path: "metadata.name", Op: "regex", Value: "^pod-"},
			{Path: "metadata.name", Op: "gte", Value: 5},
			{Path: "rules", Op: "len_eq", Value: 5},
			{Path: "metadata.name", Op: "bad_op"},
			{Path: "metadata.[unclosed", Op: "exists"},
			{Path: "rules[-1]", Op: "exists"},
			{DocMatch: &model.DocMatch{Kind: "Deployment"}, Path: "spec.replicas", Op: "exists"},
			{DocMatch: &model.DocMatch{Index: &idx99}, Path: "kind", Op: "exists"},
			{DocMatch: &model.DocMatch{Index: &idx0, Kind: "Pod"}, Path: "kind", Op: "exists"},
		},
	}
	repFail := v.Validate(yamlDoc, spec, model.LangEN)
	if repFail.Passed || !repFail.SyntaxOK || repFail.PassedCount != 0 {
		t.Errorf("expected all 15 assertions to fail, got passed=%v passedCount=%d/%d",
			repFail.Passed, repFail.PassedCount, repFail.TotalCount)
	}

	// 4. Positive filter match on sequence field (rules[resources=secrets])
	specOK := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatK8sYAML,
		Assertions: []model.SemanticAssertion{
			{Path: "rules[resources=secrets].verbs", Op: "contains", Value: "get"},
			{Path: "metadata", Op: "contains", Value: "name"},
			{Path: "metadata", Op: "contains", Value: map[string]any{"name": "reader"}},
			{Path: "rules[0].verbs", Op: "equals", Value: []string{"get", "list", "*"}},
		},
	}
	repOK := v.Validate(yamlDoc, specOK, model.LangEN)
	if !repOK.Passed {
		t.Errorf("expected sequence-filter & map assertions to pass: %+v", repOK.Assertions)
	}
}

// stubNginxValidator proves FormatValidator extensibility for future domains (e.g. nginx, dockerfile).
type stubNginxValidator struct{}

func (stubNginxValidator) Format() string { return "nginx" }
func (stubNginxValidator) Validate(content string, _ model.ValidationSpec, _ model.Lang) Report {
	ok := strings.Contains(content, "server_name")
	return Report{Passed: ok, SyntaxOK: true, TotalCount: 1, PassedCount: boolToInt(ok)}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

type fakeExternalChecker struct {
	res ExternalResult
}

func (f fakeExternalChecker) Check(_ context.Context, _ string, _ string, _ config.ValidatorsConfig) ExternalResult {
	return f.res
}

func TestRegistryExtensibilityAndTwoTierSemantics(t *testing.T) {
	if !IsKnownFormat("k8s_yaml") || !IsKnownFormat("YAML") || IsKnownFormat("unknown") {
		t.Errorf("unexpected IsKnownFormat results")
	}
	if !IsAllowlistedExternalCheck(CheckK8sDryRunServer) || !IsAllowlistedExternalCheck(CheckK8sDryRunClient) ||
		!IsAllowlistedExternalCheck(CheckKubeconform) || IsAllowlistedExternalCheck("rm -rf /") {
		t.Errorf("unexpected IsAllowlistedExternalCheck results")
	}
	if !IsValidOperator("equals") || !IsValidOperator("len_eq") || IsValidOperator("eval_js") {
		t.Errorf("unexpected IsValidOperator results")
	}

	// Custom plugin registration (future nginx adapter)
	reg := NewRegistry(nil)
	reg.RegisterFormat(nil)
	reg.RegisterFormat(stubNginxValidator{})
	if !reg.HasFormat("nginx") || reg.HasFormat("unknown") {
		t.Fatalf("expected nginx format registered")
	}
	repNginx := reg.Validate(context.Background(), "server { server_name example.com; }", model.ValidationSpec{Format: "nginx"}, model.LangEN, config.Default().Validators, "offline")
	if !repNginx.Passed {
		t.Errorf("expected custom nginx adapter to pass: %+v", repNginx)
	}

	// Unknown format
	repUnk := reg.Validate(context.Background(), "foo: bar", model.ValidationSpec{Format: "hcl"}, model.LangEN, config.Default().Validators, "offline")
	if repUnk.Passed || repUnk.SyntaxOK {
		t.Errorf("expected unsupported format error, got %+v", repUnk)
	}

	// Tier-2 external check behavior matrix
	validYAML := "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: app\n"
	baseSpec := model.ValidationSpec{
		Type:          model.ValidateConfigSemantic,
		Format:        FormatK8sYAML,
		ExternalCheck: CheckK8sDryRunServer,
		Assertions: []model.SemanticAssertion{
			{Path: "metadata.name", Op: "equals", Value: "app"},
		},
	}

	t.Run("non-allowlisted external check fails closed", func(t *testing.T) {
		r := NewDefaultRegistry()
		badSpec := baseSpec
		badSpec.ExternalCheck = "sh -c whoami"
		cfg := config.Default().Validators
		cfg.K8s.Mode = "local"
		rep := r.Validate(context.Background(), validYAML, badSpec, model.LangEN, cfg, "full")
		if rep.Passed || rep.External == nil || rep.External.Skipped {
			t.Errorf("expected non-allowlisted check to fail closed: %+v", rep)
		}
	})

	t.Run("mode off skips external cleanly", func(t *testing.T) {
		r := NewDefaultRegistry()
		cfg := config.Default().Validators
		cfg.K8s.Mode = "off"
		rep := r.Validate(context.Background(), validYAML, baseSpec, model.LangVI, cfg, "full")
		if !rep.Passed || rep.External == nil || !rep.External.Skipped {
			t.Errorf("expected mode=off skip and offline pass: %+v", rep)
		}
	})

	t.Run("skipped external falls back when strict=false, fails when strict=true", func(t *testing.T) {
		r := NewRegistry(fakeExternalChecker{res: ExternalResult{Ran: true, Passed: false, Skipped: true, Message: "unreachable"}})
		r.RegisterFormat(NewK8sYAMLValidator(FormatK8sYAML))

		cfg := config.Default().Validators
		cfg.K8s.Mode = "ssh_exec"
		cfg.StrictExternal = false
		repRelaxed := r.Validate(context.Background(), validYAML, baseSpec, model.LangEN, cfg, "full")
		if !repRelaxed.Passed {
			t.Errorf("expected offline fallback pass when strict_external=false: %+v", repRelaxed)
		}

		cfg.StrictExternal = true
		repStrict := r.Validate(context.Background(), validYAML, baseSpec, model.LangEN, cfg, "full")
		if repStrict.Passed {
			t.Errorf("expected failure when strict_external=true and external skipped: %+v", repStrict)
		}
	})

	t.Run("real dry-run error fails even when strict=false", func(t *testing.T) {
		r := NewRegistry(fakeExternalChecker{res: ExternalResult{Ran: true, Passed: false, Skipped: false, Message: "invalid apiVersion"}})
		r.RegisterFormat(NewK8sYAMLValidator(FormatK8sYAML))

		cfg := config.Default().Validators
		cfg.K8s.Mode = "local"
		cfg.StrictExternal = false
		rep := r.Validate(context.Background(), validYAML, baseSpec, model.LangEN, cfg, "full")
		if rep.Passed {
			t.Errorf("expected real external error to fail report: %+v", rep)
		}
	})
}

func writeFakeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatalf("write fake script %s: %v", name, err)
	}
	return p
}

func TestDefaultExternalCheckerLocalAndSSH(t *testing.T) {
	tmp := t.TempDir()
	argsLog := filepath.Join(tmp, "args.txt")
	stdinLog := filepath.Join(tmp, "stdin.txt")

	fakeKubectlOK := writeFakeScript(t, tmp, "kubectl-ok", fmt.Sprintf(`
printf '%%s\n' "$@" > %q
cat > %q
echo "deployment.apps/demo configured (dry run)"
exit 0
`, argsLog, stdinLog))

	fakeKubectlErr := writeFakeScript(t, tmp, "kubectl-err", `
cat >/dev/null
echo "Error from server (BadRequest): invalid Deployment spec" >&2
exit 1
`)

	fakeSSHUnreachable := writeFakeScript(t, tmp, "ssh-down", `
echo "ssh: Could not resolve hostname k8s-cp1: nodename nor servname provided" >&2
exit 255
`)

	fakeKubeconformOK := writeFakeScript(t, tmp, "kubeconform-ok", `
cat >/dev/null
echo "Summary: 1 resource found in 1 file - Valid: 1, Invalid: 0"
exit 0
`)

	yamlBody := "apiVersion: v1\nkind: Pod\nmetadata:\n  name: demo\n"
	checker := NewDefaultExternalChecker()

	// 1. Local kubectl dry-run=client success
	cfg := config.Default().Validators
	cfg.K8s.Mode = "local"
	cfg.K8s.KubectlPath = fakeKubectlOK
	cfg.K8s.Kubeconfig = "/tmp/fake-kc"
	cfg.K8s.Context = "cka"
	cfg.K8s.Namespace = "dev"
	res := checker.Check(context.Background(), yamlBody, CheckK8sDryRunClient, cfg)
	if !res.Ran || !res.Passed || res.Skipped {
		t.Fatalf("local kubectl ok failed: %+v", res)
	}
	gotArgs, _ := os.ReadFile(argsLog)
	gotStdin, _ := os.ReadFile(stdinLog)
	if !strings.Contains(string(gotArgs), "--dry-run=client") || !strings.Contains(string(gotArgs), "--namespace") || string(gotStdin) != yamlBody {
		t.Errorf("unexpected kubectl invocation: args=%q stdin=%q", string(gotArgs), string(gotStdin))
	}

	// 2. Local kubeconform success
	cfg.K8s.KubeconformPath = fakeKubeconformOK
	resKC := checker.Check(context.Background(), yamlBody, CheckKubeconform, cfg)
	if !resKC.Ran || !resKC.Passed || resKC.Tool != "kubeconform" {
		t.Fatalf("local kubeconform ok failed: %+v", resKC)
	}

	// 3. Local kubectl real manifest error (Skipped=false)
	cfg.K8s.KubectlPath = fakeKubectlErr
	resErr := checker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg)
	if !resErr.Ran || resErr.Passed || resErr.Skipped || !strings.Contains(resErr.Message, "BadRequest") {
		t.Fatalf("expected non-skipped kubectl error, got %+v", resErr)
	}

	// 4. SSH Tunnel mode passes --server=https://127.0.0.1:<local_port>
	cfg.K8s.Mode = "ssh_tunnel"
	cfg.K8s.KubectlPath = fakeKubectlOK
	cfg.K8s.SSH.TunnelLocalPort = 17443
	resTun := checker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg)
	if !resTun.Passed || resTun.Mode != "ssh_tunnel" {
		t.Fatalf("ssh_tunnel local kubectl failed: %+v", resTun)
	}
	gotTunArgs, _ := os.ReadFile(argsLog)
	if !strings.Contains(string(gotTunArgs), "--server=https://127.0.0.1:17443") {
		t.Errorf("expected --server flag in ssh_tunnel mode, got %q", string(gotTunArgs))
	}

	// 5. SSH Exec success (with user, port, proxy_jump, identity_file, remote_kubeconfig)
	sshChecker := &DefaultExternalChecker{SSHBin: fakeKubectlOK}
	cfg.K8s.Mode = "ssh_exec"
	cfg.K8s.SSH.Host = "cp1.lab"
	cfg.K8s.SSH.User = "ubuntu"
	cfg.K8s.SSH.Port = 2222
	cfg.K8s.SSH.ProxyJump = "bastion"
	cfg.K8s.SSH.IdentityFile = "/tmp/id_key"
	cfg.K8s.SSH.ExtraArgs = []string{"-o", "StrictHostKeyChecking=accept-new"}
	cfg.K8s.SSH.RemoteKubeconfig = "/etc/kubernetes/admin.conf"
	resSSH := sshChecker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg)
	if !resSSH.Ran || !resSSH.Passed || resSSH.Mode != "ssh_exec" {
		t.Fatalf("ssh_exec ok failed: %+v", resSSH)
	}
	gotSSHArgs, _ := os.ReadFile(argsLog)
	for _, want := range []string{"-p", "2222", "-J", "bastion", "ubuntu@cp1.lab", "--kubeconfig=/etc/kubernetes/admin.conf"} {
		if !strings.Contains(string(gotSSHArgs), want) {
			t.Errorf("ssh_exec args missing %q: %s", want, string(gotSSHArgs))
		}
	}

	// 6. SSH Exec unreachable (exit 255 -> Skipped=true for offline fallback)
	downChecker := &DefaultExternalChecker{SSHBin: fakeSSHUnreachable}
	resDown := downChecker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg)
	if resDown.Passed || !resDown.Skipped {
		t.Errorf("expected ssh exit 255 to mark Skipped=true, got %+v", resDown)
	}

	// 7. Unsafe shell injection in remote_kubectl must be rejected!
	cfg.K8s.SSH.RemoteKubectl = "kubectl; rm -rf /"
	resUnsafe := sshChecker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg)
	if resUnsafe.Passed || resUnsafe.Skipped || !strings.Contains(resUnsafe.Message, "unsafe") {
		t.Errorf("expected unsafe token rejection, got %+v", resUnsafe)
	}

	// 8. Missing host / missing binaries / non-allowlisted check
	cfg.K8s.SSH.RemoteKubectl = "kubectl"
	cfg.K8s.SSH.Host = ""
	if resNoHost := sshChecker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg); !resNoHost.Skipped {
		t.Errorf("expected skip on empty ssh host, got %+v", resNoHost)
	}
	cfg.K8s.Mode = "local"
	cfg.K8s.KubectlPath = "vops-nonexistent-kubectl-xyz"
	if resMissing := checker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfg); !resMissing.Skipped {
		t.Errorf("expected skip on missing kubectl, got %+v", resMissing)
	}
	if resBadKind := checker.Check(context.Background(), yamlBody, "bad_check", cfg); resBadKind.Passed || resBadKind.Skipped {
		t.Errorf("expected non-allowlisted check failure, got %+v", resBadKind)
	}
}

func TestSSHTunnelLifecycle(t *testing.T) {
	tmp := t.TempDir()
	readyFile := filepath.Join(tmp, "tunnel.ready")
	argsFile := filepath.Join(tmp, "tunnel.args")

	fakeSSHReady := writeFakeScript(t, tmp, "fake-ssh-ready", fmt.Sprintf(`
printf '%%s\n' "$@" > %q
echo "ready" > %q
while true; do sleep 1; done
`, argsFile, readyFile))

	fakeSSHFail := writeFakeScript(t, tmp, "fake-ssh-fail", `
echo "fake ssh: bind failed" >&2
exit 255
`)

	fakeSSHHang := writeFakeScript(t, tmp, "fake-ssh-hang", `
while true; do sleep 1; done
`)

	// 1. Missing host / missing ssh binary
	if _, err := StartSSHTunnel(context.Background(), fakeSSHReady, config.SSHValidatorConfig{}, time.Second); err == nil {
		t.Errorf("expected error for empty host")
	}
	if _, err := StartSSHTunnel(context.Background(), "vops-missing-ssh-xyz", config.SSHValidatorConfig{Host: "lab"}, time.Second); err == nil {
		t.Errorf("expected error for missing ssh bin")
	}

	// 2. Early exit reports stderr cleanly via public StartSSHTunnel
	if _, err := StartSSHTunnel(context.Background(), fakeSSHFail, config.SSHValidatorConfig{
		Host:            "lab",
		TunnelLocalPort: 16443,
	}, 2*time.Second); err == nil || !strings.Contains(err.Error(), "bind failed") {
		t.Errorf("expected early exit error with stderr, got %v", err)
	}

	// 3. Successful tunnel start -> probe succeeds -> args verified -> Close() tears down cleanly
	tun, err := startSSHTunnelWithProbe(context.Background(), fakeSSHReady, config.SSHValidatorConfig{
		Host:             "lab",
		User:             "k8sadmin",
		TunnelLocalPort:  16444,
		TunnelRemoteHost: "127.0.0.1",
		TunnelRemotePort: 6443,
	}, 5*time.Second, func(addr string) error {
		_, statErr := os.Stat(readyFile)
		return statErr
	})
	if err != nil {
		t.Fatalf("startSSHTunnelWithProbe failed: %v", err)
	}
	if tun.LocalAddr() != "127.0.0.1:16444" {
		t.Errorf("unexpected LocalAddr: %s", tun.LocalAddr())
	}
	gotArgs, _ := os.ReadFile(argsFile)
	for _, want := range []string{"-N", "-T", "ExitOnForwardFailure=yes", "127.0.0.1:16444:127.0.0.1:6443", "k8sadmin@lab"} {
		if !strings.Contains(string(gotArgs), want) {
			t.Errorf("tunnel ssh args missing %q: %s", want, string(gotArgs))
		}
	}

	// Idempotent Close() & nil receiver safety
	_ = tun.Close()
	_ = tun.Close()
	var nilTun *SSHTunnel
	if nilTun.LocalAddr() != "" || nilTun.Close() != nil {
		t.Errorf("nil tunnel safety check failed")
	}

	// 4. Timeout cleanly terminates subprocess
	if _, err := startSSHTunnelWithProbe(context.Background(), fakeSSHHang, config.SSHValidatorConfig{
		Host:            "lab",
		TunnelLocalPort: 16445,
	}, 150*time.Millisecond, func(string) error { return fmt.Errorf("not ready") }); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout error, got %v", err)
	}

	// 5. Parent context cancellation cleanly terminates subprocess
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := startSSHTunnelWithProbe(ctx, fakeSSHHang, config.SSHValidatorConfig{
		Host:            "lab",
		TunnelLocalPort: 16446,
	}, 2*time.Second, func(string) error { return fmt.Errorf("not ready") }); err == nil {
		t.Errorf("expected context canceled error")
	}
}

func TestBuiltInJSONTOMLAndTextPatternValidators(t *testing.T) {
	reg := NewDefaultRegistry()
	cfg := config.Default().Validators

	for _, f := range []string{FormatK8sYAML, FormatYAML, FormatJSON, FormatTOML, FormatTextPattern} {
		if !IsKnownFormat(f) || !reg.HasFormat(f) {
			t.Errorf("expected format %q to be known and registered", f)
		}
	}
	if !IsValidOperator("not_regex") {
		t.Errorf("expected not_regex to be a valid operator")
	}

	// 1. JSON validator (strict syntax + path assertions + not_regex)
	iamJSON := `{
  "Version": "2012-10-17",
  "Statement": [
    {"Effect": "Allow", "Action": ["s3:GetObject"], "Resource": "arn:aws:s3:::logs-prod/*"}
  ]
}`
	jsonSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatJSON,
		Assertions: []model.SemanticAssertion{
			{Label: model.BilingualText{EN: "Version 2012-10-17"}, Path: "Version", Op: "equals", Value: "2012-10-17"},
			{Label: model.BilingualText{EN: "Read-only S3"}, Path: "Statement[0].Action", Op: "contains", Value: "s3:GetObject"},
			{Label: model.BilingualText{EN: "No wildcard action"}, Path: "Statement[0].Action[*]", Op: "not_regex", Value: `^\*$`},
		},
	}
	repJSON := reg.Validate(context.Background(), iamJSON, jsonSpec, model.LangEN, cfg, "offline")
	if !repJSON.Passed || !repJSON.SyntaxOK || repJSON.PassedCount != 3 {
		t.Fatalf("JSON validator pass failed: %+v", repJSON)
	}
	repBadJSON := reg.Validate(context.Background(), "{\n  \"a\": 1,\n}", jsonSpec, model.LangVI, cfg, "offline")
	if repBadJSON.SyntaxOK || repBadJSON.ErrorLine < 1 {
		t.Errorf("expected invalid JSON syntax error with line, got %+v", repBadJSON)
	}
	if repEmptyJSON := reg.Validate(context.Background(), "  ", jsonSpec, model.LangEN, cfg, "offline"); repEmptyJSON.SyntaxOK {
		t.Errorf("expected empty JSON failure")
	}

	// 2. TOML validator (strict syntax + path assertions)
	tomlDoc := `
[server]
port = 8443
tls = true
allowed_hosts = ["api.example.com"]
`
	tomlSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatTOML,
		Assertions: []model.SemanticAssertion{
			{Label: model.BilingualText{EN: "Port 8443"}, Path: "server.port", Op: "equals", Value: 8443},
			{Label: model.BilingualText{EN: "TLS enabled"}, Path: "server.tls", Op: "equals", Value: true},
			{Label: model.BilingualText{EN: "Host allowed"}, Path: "server.allowed_hosts", Op: "contains", Value: "api.example.com"},
		},
	}
	repTOML := reg.Validate(context.Background(), tomlDoc, tomlSpec, model.LangEN, cfg, "offline")
	if !repTOML.Passed || !repTOML.SyntaxOK || repTOML.PassedCount != 3 {
		t.Fatalf("TOML validator pass failed: %+v", repTOML)
	}
	if repBadTOML := reg.Validate(context.Background(), "broken = [1, 2", tomlSpec, model.LangEN, cfg, "offline"); repBadTOML.SyntaxOK {
		t.Errorf("expected invalid TOML syntax error")
	}
	if repEmptyTOML := reg.Validate(context.Background(), "", tomlSpec, model.LangVI, cfg, "offline"); repEmptyTOML.SyntaxOK {
		t.Errorf("expected empty TOML failure")
	}

	// 3. TextPattern validator (e.g. Nginx / Dockerfile / Systemd / HCL zero-code authoring!)
	nginxConf := `server {
    listen 443 ssl http2;
    server_name api.example.com;
    ssl_protocols TLSv1.2 TLSv1.3;
    location /api/ {
        proxy_pass http://backend_pool;
    }
}`
	nginxSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatTextPattern,
		Assertions: []model.SemanticAssertion{
			{Label: model.BilingualText{EN: "Listens on 443 ssl"}, Path: "content", Op: "regex", Value: `listen\s+443\s+ssl`},
			{Label: model.BilingualText{EN: "No TLSv1.0/1.1"}, Path: "content", Op: "not_regex", Value: `TLSv1\.[01]\b`},
			{Label: model.BilingualText{EN: "Proxies to backend_pool"}, Path: "lines", Op: "contains", Value: "proxy_pass http://backend_pool;"},
			{Label: model.BilingualText{EN: "No server_tokens on"}, Path: "lines", Op: "not_contains", Value: "server_tokens on;"},
			{Label: model.BilingualText{EN: "At least 5 lines"}, Path: "lines", Op: "len_gte", Value: 5},
			{Label: model.BilingualText{EN: "Contains server_name"}, Path: "content", Op: "contains", Value: "server_name api.example.com;"},
			{Label: model.BilingualText{EN: "Does not contain deprecated"}, Path: "content", Op: "not_contains", Value: "ssl_prefer_insecure"},
		},
	}
	repNginx := reg.Validate(context.Background(), nginxConf, nginxSpec, model.LangEN, cfg, "offline")
	if !repNginx.Passed || !repNginx.SyntaxOK || repNginx.PassedCount != len(nginxSpec.Assertions) {
		t.Fatalf("TextPattern nginx validator pass failed: %+v", repNginx)
	}
	if repEmptyTxt := reg.Validate(context.Background(), " \n ", nginxSpec, model.LangVI, cfg, "offline"); repEmptyTxt.SyntaxOK {
		t.Errorf("expected empty text_pattern failure")
	}

	// Failure paths for TextPattern & not_regex
	failTextSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatTextPattern,
		Assertions: []model.SemanticAssertion{
			{Path: "content", Op: "regex", Value: "[bad-re"},
			{Path: "content", Op: "not_regex", Value: "listen"},
			{Path: "lines", Op: "contains", Value: "missing;"},
			{Path: "lines", Op: "not_contains", Value: "proxy_pass http://backend_pool;"},
			{Path: "content", Op: "equals", Value: "other"},
			{Path: "content", Op: "not_equals", Value: nginxConf},
			{Path: "lines", Op: "len_eq", Value: 99},
			{Path: "content", Op: "unsupported_op", Value: "x"},
		},
	}
	repFailTxt := reg.Validate(context.Background(), nginxConf, failTextSpec, model.LangEN, cfg, "offline")
	if repFailTxt.Passed || repFailTxt.PassedCount != 0 {
		t.Errorf("expected all text_pattern failure cases to fail, got passed=%d", repFailTxt.PassedCount)
	}

	// Extra edge cases for text_pattern, JSON, TOML, and localizedSkipOff(EN)
	extraTextSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatTextPattern,
		Assertions: []model.SemanticAssertion{
			{Path: "", Op: "contains", Value: "server_name"},
			{Path: "content", Op: "equals", Value: nginxConf},
			{Path: "content", Op: "not_equals", Value: "different"},
			{Path: "lines", Op: "len_eq", Value: 8},
			{Path: "content", Op: "len_gte", Value: 10},
		},
	}
	repExtraTxt := reg.Validate(context.Background(), nginxConf, extraTextSpec, model.LangEN, cfg, "offline")
	if !repExtraTxt.Passed || repExtraTxt.PassedCount != len(extraTextSpec.Assertions) {
		t.Errorf("expected extra text_pattern assertions to pass, got %+v", repExtraTxt.Assertions)
	}

	extraFailTextSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatTextPattern,
		Assertions: []model.SemanticAssertion{
			{Path: "content", Op: "contains", Value: "not-present"},
			{Path: "content", Op: "not_contains", Value: "server_name"},
			{Path: "content", Op: "regex", Value: ""},
			{Path: "content", Op: "len_gte", Value: "not-an-int"},
			{Path: "content", Op: "len_eq", Value: 1},
		},
	}
	repExtraFail := reg.Validate(context.Background(), nginxConf, extraFailTextSpec, model.LangEN, cfg, "offline")
	if repExtraFail.Passed || repExtraFail.PassedCount != 0 {
		t.Errorf("expected all extra text_pattern failure cases to fail, got %+v", repExtraFail.Assertions)
	}

	if line := lineFromJSONError("{}", fmt.Errorf("generic error")); line != 1 {
		t.Errorf("lineFromJSONError fallback = %d, want 1", line)
	}

	// Registry mode=off in EN + disabled validator config + nil external checker
	cfgOff := config.Default().Validators
	cfgOff.K8s.Mode = "off"
	specExt := model.ValidationSpec{
		Type:          model.ValidateConfigSemantic,
		Format:        FormatK8sYAML,
		ExternalCheck: CheckK8sDryRunServer,
		Assertions:    []model.SemanticAssertion{{Path: "kind", Op: "equals", Value: "Pod"}},
	}
	repOffEN := reg.Validate(context.Background(), "kind: Pod\n", specExt, model.LangEN, cfgOff, "full")
	if !repOffEN.Passed || repOffEN.External == nil || !strings.Contains(repOffEN.External.Message, "disabled") {
		t.Errorf("expected EN skip message when mode=off, got %+v", repOffEN)
	}

	cfgDisabled := config.Default().Validators
	cfgDisabled.Enabled = false
	cfgDisabled.K8s.Mode = "local"
	repDisabled := reg.Validate(context.Background(), "kind: Pod\n", specExt, model.LangEN, cfgDisabled, "full")
	if !repDisabled.Passed || repDisabled.External != nil {
		t.Errorf("expected external check skipped entirely when cfg.Enabled=false, got %+v", repDisabled)
	}

	nilExtReg := NewRegistry(nil)
	nilExtReg.RegisterFormat(NewK8sYAMLValidator(FormatK8sYAML))
	cfgLocal := config.Default().Validators
	cfgLocal.K8s.Mode = "local"
	repNilExt := nilExtReg.Validate(context.Background(), "kind: Pod\n", specExt, model.LangEN, cfgLocal, "full")
	if !repNilExt.Passed || repNilExt.External != nil {
		t.Errorf("expected nil external checker to return offline report cleanly, got %+v", repNilExt)
	}
}

func TestK8sYAMLHelpersDeepEqualityAndQuantities(t *testing.T) {
	// 1. toFloat / toInt / toNumericValue (all types & K8s suffixes)
	numCases := []struct {
		in   any
		want float64
		ok   bool
	}{
		{int(4), 4, true},
		{int64(8), 8, true},
		{float32(1.5), 1.5, true},
		{float64(2.5), 2.5, true},
		{"42", 42, true},
		{"2Ki", 2048, true},
		{"1Mi", 1024 * 1024, true},
		{"1Gi", 1024 * 1024 * 1024, true},
		{"1Ti", 1024 * 1024 * 1024 * 1024, true},
		{"500m", 0.5, true},
		{"2k", 2000, true},
		{"3M", 3e6, true},
		{"4G", 4e9, true},
		{"   ", 0, false},
		{"badQty", 0, false},
		{true, 0, false},
	}
	for _, tc := range numCases {
		got, ok := toNumericValue(tc.in)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("toNumericValue(%v) = (%v, %v), want (%v, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	if _, ok := toInt("nope"); ok {
		t.Errorf("expected toInt(string) to return false")
	}

	// 2. valuesEqual / mapSuperset / toStringMap / toAnySlice
	if !valuesEqual(nil, nil) || valuesEqual(nil, 1) || valuesEqual(1, nil) {
		t.Errorf("valuesEqual nil handling failed")
	}
	if valuesEqual(true, false) || !valuesEqual(true, true) {
		t.Errorf("valuesEqual bool handling failed")
	}
	if valuesEqual([]any{1, 2}, []any{1}) || valuesEqual([]any{1, 2}, []any{1, 3}) {
		t.Errorf("valuesEqual slice mismatch check failed")
	}
	mA := map[string]any{"k": 1, "nested": map[string]any{"a": "x", "b": "y"}, "arr": []any{"one", "two"}}
	mB := map[any]any{"k": 1, "nested": map[any]any{"a": "x", "b": "y"}, "arr": []string{"one", "two"}}
	if !valuesEqual(mA, mB) {
		t.Errorf("expected equal maps across map[string]any and map[any]any")
	}
	if valuesEqual(mA, map[string]any{"k": 1}) || valuesEqual(mA, map[string]any{"k": 1, "nested": "diff", "arr": []any{"one", "two"}}) ||
		valuesEqual(mA, map[string]any{"k": 1, "other": 2, "arr": []any{"one", "two"}}) {
		t.Errorf("valuesEqual map mismatch check failed")
	}
	if !mapSuperset(mA, map[string]any{"nested": map[string]any{"a": "x"}, "arr": []string{"two"}}) {
		t.Errorf("expected nested map and slice superset to match")
	}
	supFailCases := []map[string]any{
		{"missing": 1},
		{"k": 2},
		{"nested": map[string]any{"a": "wrong"}},
		{"k": map[string]any{"a": "x"}},
		{"arr": []string{"three"}},
		{"k": []string{"one"}},
	}
	for i, sub := range supFailCases {
		if mapSuperset(mA, sub) {
			t.Errorf("supFailCases[%d] unexpectedly passed mapSuperset: %#v", i, sub)
		}
	}
	if _, ok := toAnySlice(123); ok {
		t.Errorf("expected toAnySlice(123) = false")
	}
	if valueContains(123, "1") {
		t.Errorf("expected valueContains(int, str) = false")
	}

	// 3. nodeLength & decodeNodeValue edge cases
	if decodeNodeValue(nil) != nil {
		t.Errorf("decodeNodeValue(nil) should be nil")
	}
	if _, ok := nodeLength(nil); ok {
		t.Errorf("nodeLength(nil) should be false")
	}
	if nodes, err := queryNode(nil, "a.b"); err != nil || len(nodes) != 0 {
		t.Errorf("queryNode(nil) = (%v, %v), want nil", nodes, err)
	}

	// 4. formatDocMatch, docMatchesMeta, scalarAtPath, parseBracketSegment, mapping wildcard, evalOperator edge cases
	idx := 2
	if s := formatDocMatch(&model.DocMatch{}); s != "document" {
		t.Errorf("formatDocMatch(empty) = %q, want document", s)
	}
	fullDM := formatDocMatch(&model.DocMatch{Kind: "Pod", APIVersion: "v1", Name: "web", Namespace: "prod", Index: &idx})
	for _, want := range []string{"kind=Pod", "apiVersion=v1", "name=web", "namespace=prod", "index=2"} {
		if !strings.Contains(fullDM, want) {
			t.Errorf("formatDocMatch missing %q: %s", want, fullDM)
		}
	}

	yamlDoc := `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: prod
  labels:
    app: web
    tier: frontend
spec:
  replicas: 2
`
	v := NewK8sYAMLValidator(FormatK8sYAML)
	// Valid bracket forms: mapping wildcard [*], double-quoted key, unquoted bracket key, scalar len_eq
	passSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatK8sYAML,
		Assertions: []model.SemanticAssertion{
			{Path: "metadata.labels[*]", Op: "contains", Value: "frontend"},
			{Path: `metadata.labels["app"]`, Op: "equals", Value: "web"},
			{Path: "metadata.labels[tier]", Op: "equals", Value: "frontend"},
			{Path: "metadata.name", Op: "len_eq", Value: 3},
			{Path: "metadata.name", Op: "not_regex", Value: "^db-"},
		},
	}
	if rep := v.Validate(yamlDoc, passSpec, model.LangEN); !rep.Passed {
		t.Errorf("expected passSpec to pass, got %+v", rep.Assertions)
	}

	// Failure & edge paths: doc mismatch (apiVersion / namespace), invalid bracket syntax, missing fields & bad args on operators
	failSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatK8sYAML,
		Assertions: []model.SemanticAssertion{
			{DocMatch: &model.DocMatch{Kind: "Deployment", APIVersion: "v1"}, Path: "spec.replicas", Op: "exists"},
			{DocMatch: &model.DocMatch{Kind: "Deployment", Namespace: "staging"}, Path: "spec.replicas", Op: "exists"},
			{Path: "metadata.labels[]", Op: "exists"},
			{Path: "metadata.labels[ =val]", Op: "exists"},
			{Path: "metadata.missing", Op: "equals", Value: "x"},
			{Path: "metadata.missing", Op: "not_equals", Value: "x"},
			{Path: "metadata.missing", Op: "contains", Value: "x"},
			{Path: "metadata.missing", Op: "regex", Value: "x"},
			{Path: "metadata.missing", Op: "gte", Value: 1},
			{Path: "metadata.missing", Op: "len_gte", Value: 1},
			{Path: "metadata.name", Op: "regex", Value: ""},
			{Path: "metadata.name", Op: "not_regex", Value: "^web$"},
			{Path: "spec.replicas", Op: "lte", Value: 1},
			{Path: "spec.replicas", Op: "gte", Value: "not-num"},
			{Path: "metadata.labels", Op: "len_gte", Value: 5},
			{Path: "metadata.labels", Op: "len_eq", Value: "not-int"},
			{Path: "metadata.labels", Op: "contains", Value: "missing-key"},
		},
	}
	repFail := v.Validate(yamlDoc, failSpec, model.LangEN)
	if repFail.Passed || repFail.PassedCount != 0 {
		t.Errorf("expected all %d failSpec assertions to fail, got passedCount=%d: %+v",
			len(failSpec.Assertions), repFail.PassedCount, repFail.Assertions)
	}

	// Non-scalar node queried by scalarAtPath returns ""
	docs, _, err := parseMultiDocYAML(yamlDoc)
	if err != nil || len(docs) != 1 {
		t.Fatalf("parseMultiDocYAML failed: %v", err)
	}
	if got := scalarAtPath(docs[0], "metadata.labels"); got != "" {
		t.Errorf("scalarAtPath on mapping node = %q, want empty", got)
	}

	// Multi-line block scalar diagnostics must NEVER contain embedded newlines (breaks nvim_buf_set_lines!)
	corefileYAML := `
apiVersion: v1
kind: ConfigMap
metadata:
  name: coredns
data:
  Corefile: |
    .:53 {
        errors
        health
        kubernetes cluster.wrong in-addr.arpa ip6.arpa
        forward . 127.0.0.1
        cache 30
    }
`
	mlSpec := model.ValidationSpec{
		Type:   model.ValidateConfigSemantic,
		Format: FormatK8sYAML,
		Assertions: []model.SemanticAssertion{
			{Label: model.BilingualText{EN: "Cluster domain"}, Path: "data.Corefile", Op: "contains", Value: "kubernetes cluster.local"},
			{Label: model.BilingualText{EN: "Exact match"}, Path: "data.Corefile", Op: "equals", Value: "short"},
			{Label: model.BilingualText{EN: "Regex match"}, Path: "data.Corefile", Op: "regex", Value: "8\\.8\\.8\\.8"},
			{Label: model.BilingualText{EN: "No loopback"}, Path: "data.Corefile", Op: "not_regex", Value: "127\\.0\\.0\\.1"},
		},
	}
	mlRep := v.Validate(corefileYAML, mlSpec, model.LangEN)
	if mlRep.Passed || mlRep.PassedCount != 0 {
		t.Fatalf("expected all multi-line Corefile assertions to fail, got %+v", mlRep)
	}
	for i, a := range mlRep.Assertions {
		if strings.ContainsAny(a.Detail, "\r\n") {
			t.Errorf("assertion[%d].Detail contains newline (would break Neovim sidebar): %q", i, a.Detail)
		}
		if len(a.Detail) > 160 {
			t.Errorf("assertion[%d].Detail unexpectedly verbose (%d chars): %q", i, len(a.Detail), a.Detail)
		}
	}
}

func TestExternalCheckerEdgeCasesAndSecurity(t *testing.T) {
	tmp := t.TempDir()
	checker := NewDefaultExternalChecker()
	yamlBody := "apiVersion: v1\nkind: Pod\nmetadata:\n  name: demo\n"

	// 1. Mode off & default timeout fallback
	cfgOff := config.Default().Validators
	cfgOff.ExternalTimeoutSec = 0
	cfgOff.K8s.Mode = "off"
	if res := checker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfgOff); !res.Passed || !res.Skipped || res.Mode != "off" {
		t.Errorf("expected off mode skip, got %+v", res)
	}

	// 2. Missing kubeconform binary + tool="kubeconform" override
	cfgKC := config.Default().Validators
	cfgKC.K8s.Mode = "local"
	cfgKC.K8s.Tool = "kubeconform"
	cfgKC.K8s.KubeconformPath = "vops-nonexistent-kubeconform-xyz"
	if res := checker.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfgKC); res.Passed || !res.Skipped || res.Tool != "kubeconform" {
		t.Errorf("expected skip on missing kubeconform, got %+v", res)
	}

	// 3. Missing ssh binary in ssh_exec mode
	missingSSH := &DefaultExternalChecker{SSHBin: "vops-nonexistent-ssh-xyz"}
	cfgSSH := config.Default().Validators
	cfgSSH.K8s.Mode = "ssh_exec"
	cfgSSH.K8s.SSH.Host = "cp1.lab"
	if res := missingSSH.Check(context.Background(), yamlBody, CheckK8sDryRunServer, cfgSSH); res.Passed || !res.Skipped {
		t.Errorf("expected skip on missing ssh binary, got %+v", res)
	}

	// 4. buildSafeRemoteK8sCommand matrix (kubeconform, client, default dry-run, unsafe tokens)
	if cmd, err := buildSafeRemoteK8sCommand(CheckKubeconform, config.K8sValidatorConfig{}); err != nil || cmd != "kubeconform -strict -summary" {
		t.Errorf("remote kubeconform cmd = (%q, %v)", cmd, err)
	}
	if cmd, err := buildSafeRemoteK8sCommand(CheckK8sDryRunClient, config.K8sValidatorConfig{Context: "dev", Namespace: "ns1"}); err != nil ||
		!strings.Contains(cmd, "--dry-run=client") || !strings.Contains(cmd, "--context=dev") || !strings.Contains(cmd, "--namespace=ns1") {
		t.Errorf("remote client cmd = (%q, %v)", cmd, err)
	}
	unsafeCases := []config.K8sValidatorConfig{
		{SSH: config.SSHValidatorConfig{RemoteKubeconfig: "/tmp/a;whoami"}},
		{Context: "ctx && id"},
		{Namespace: "ns$(id)"},
	}
	for i, k8sCfg := range unsafeCases {
		if _, err := buildSafeRemoteK8sCommand(CheckK8sDryRunServer, k8sCfg); err == nil {
			t.Errorf("unsafeCases[%d] expected rejection, got nil error", i)
		}
	}

	// 5. execWithStdin: timeout (context.DeadlineExceeded), network transport failure, quiet success, and output truncation
	fakeSleep := writeFakeScript(t, tmp, "fake-sleep", "sleep 2")
	shortCtx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	resTO := execWithStdin(shortCtx, fakeSleep, nil, yamlBody, "kubectl", "local")
	if resTO.Passed || !resTO.Skipped || !strings.Contains(resTO.Message, "timed out") {
		t.Errorf("expected timeout skip result, got %+v", resTO)
	}

	fakeConnRefused := writeFakeScript(t, tmp, "fake-conn-refused", `
echo "The connection to the server 127.0.0.1:6443 was refused - did you specify the right host or port?" >&2
echo "unable to connect to the server: dial tcp 127.0.0.1:6443: connect: connection refused" >&2
exit 1
`)
	resNet := execWithStdin(context.Background(), fakeConnRefused, nil, yamlBody, "kubectl", "local")
	if resNet.Passed || !resNet.Skipped {
		t.Errorf("expected network transport failure to mark Skipped=true, got %+v", resNet)
	}

	fakeSilentOK := writeFakeScript(t, tmp, "fake-silent-ok", "exit 0")
	resSilent := execWithStdin(context.Background(), fakeSilentOK, nil, yamlBody, "kubectl", "local")
	if !resSilent.Passed || resSilent.Message != "dry-run passed" {
		t.Errorf("expected default dry-run passed message, got %+v", resSilent)
	}

	if firstLine("   \n  \n") != "" {
		t.Errorf("firstLine on whitespace should be empty")
	}
	longOut := strings.Repeat("x", 700)
	trunc := truncateOutput(longOut, 600)
	if len(trunc) != 603 || !strings.HasSuffix(trunc, "...") {
		t.Errorf("truncateOutput len=%d suffix=%q", len(trunc), trunc[len(trunc)-3:])
	}
}
