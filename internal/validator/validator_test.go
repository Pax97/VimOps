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
	}, 2*time.Second, func(addr string) error {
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
