package validator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"vimops/internal/config"
)

// DefaultExternalChecker runs allowlisted read-only K8s CLI and SSH dry-run commands.
type DefaultExternalChecker struct {
	SSHBin string
}

// NewDefaultExternalChecker returns a DefaultExternalChecker using the system ssh binary.
func NewDefaultExternalChecker() *DefaultExternalChecker {
	return &DefaultExternalChecker{SSHBin: "ssh"}
}

// Check runs an allowlisted read-only external check according to cfg.K8s.Mode.
func (c *DefaultExternalChecker) Check(
	ctx context.Context,
	content string,
	checkKind string,
	cfg config.ValidatorsConfig,
) ExternalResult {
	kind := strings.ToLower(strings.TrimSpace(checkKind))
	if !IsAllowlistedExternalCheck(kind) {
		return ExternalResult{
			Ran:     false,
			Passed:  false,
			Skipped: false,
			Message: fmt.Sprintf("external check %q is not allowlisted", checkKind),
		}
	}

	timeoutSec := cfg.ExternalTimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 12
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	k8s := cfg.K8s
	switch k8s.Mode {
	case "local":
		return c.runLocal(runCtx, content, kind, k8s, false)
	case "ssh_tunnel":
		return c.runLocal(runCtx, content, kind, k8s, true)
	case "ssh_exec":
		return c.runSSHExec(runCtx, content, kind, k8s, timeoutSec)
	default:
		return ExternalResult{
			Ran:     false,
			Passed:  true,
			Skipped: true,
			Mode:    "off",
			Message: "external check disabled",
		}
	}
}

func (c *DefaultExternalChecker) runLocal(
	ctx context.Context,
	content string,
	checkKind string,
	k8s config.K8sValidatorConfig,
	viaTunnel bool,
) ExternalResult {
	mode := "local"
	if viaTunnel {
		mode = "ssh_tunnel"
	}

	useKubeconform := checkKind == CheckKubeconform || (k8s.Tool == "kubeconform" && !viaTunnel)
	if useKubeconform {
		bin := k8s.KubeconformPath
		if bin == "" {
			bin = "kubeconform"
		}
		path, err := exec.LookPath(bin)
		if err != nil {
			return ExternalResult{
				Ran:     false,
				Passed:  false,
				Skipped: true,
				Tool:    "kubeconform",
				Mode:    mode,
				Message: fmt.Sprintf("%s not found in PATH", bin),
			}
		}
		return execWithStdin(ctx, path, []string{"-strict", "-summary"}, content, "kubeconform", mode)
	}

	bin := k8s.KubectlPath
	if bin == "" {
		bin = "kubectl"
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return ExternalResult{
			Ran:     false,
			Passed:  false,
			Skipped: true,
			Tool:    "kubectl",
			Mode:    mode,
			Message: fmt.Sprintf("%s not found in PATH", bin),
		}
	}

	dryRun := k8s.DryRun
	if checkKind == CheckK8sDryRunClient {
		dryRun = "client"
	} else if checkKind == CheckK8sDryRunServer {
		dryRun = "server"
	}
	if dryRun != "client" && dryRun != "server" {
		dryRun = "server"
	}

	args := []string{"apply", "--dry-run=" + dryRun, "-f", "-"}
	if k8s.Kubeconfig != "" {
		args = append(args, "--kubeconfig", k8s.Kubeconfig)
	}
	if k8s.Context != "" {
		args = append(args, "--context", k8s.Context)
	}
	if k8s.Namespace != "" {
		args = append(args, "--namespace", k8s.Namespace)
	}
	if viaTunnel {
		localPort := k8s.SSH.TunnelLocalPort
		if localPort <= 0 {
			localPort = 16443
		}
		args = append(args, fmt.Sprintf("--server=https://127.0.0.1:%d", localPort))
	}

	return execWithStdin(ctx, path, args, content, "kubectl", mode)
}

func (c *DefaultExternalChecker) runSSHExec(
	ctx context.Context,
	content string,
	checkKind string,
	k8s config.K8sValidatorConfig,
	timeoutSec int,
) ExternalResult {
	sshCfg := k8s.SSH
	if strings.TrimSpace(sshCfg.Host) == "" {
		return ExternalResult{
			Ran:     false,
			Passed:  false,
			Skipped: true,
			Tool:    "ssh_exec",
			Mode:    "ssh_exec",
			Message: "validators.k8s.ssh.host is empty in config.vops",
		}
	}

	sshBin := c.SSHBin
	if sshBin == "" {
		sshBin = "ssh"
	}
	sshPath, err := exec.LookPath(sshBin)
	if err != nil {
		return ExternalResult{
			Ran:     false,
			Passed:  false,
			Skipped: true,
			Tool:    "ssh_exec",
			Mode:    "ssh_exec",
			Message: fmt.Sprintf("%s not found in PATH", sshBin),
		}
	}

	remoteCmd, err := buildSafeRemoteK8sCommand(checkKind, k8s)
	if err != nil {
		return ExternalResult{
			Ran:     false,
			Passed:  false,
			Skipped: false,
			Tool:    "ssh_exec",
			Mode:    "ssh_exec",
			Message: err.Error(),
		}
	}

	sshArgs := buildSSHBaseArgs(sshCfg, timeoutSec)
	sshArgs = append(sshArgs, formatSSHTarget(sshCfg), remoteCmd)

	return execWithStdin(ctx, sshPath, sshArgs, content, "ssh+kubectl", "ssh_exec")
}

func buildSafeRemoteK8sCommand(checkKind string, k8s config.K8sValidatorConfig) (string, error) {
	if checkKind == CheckKubeconform {
		return "kubeconform -strict -summary", nil
	}

	kubectl := strings.TrimSpace(k8s.SSH.RemoteKubectl)
	if kubectl == "" {
		kubectl = "kubectl"
	}
	if err := validateSafeToken("remote_kubectl", kubectl); err != nil {
		return "", err
	}

	dryRun := k8s.DryRun
	if checkKind == CheckK8sDryRunClient {
		dryRun = "client"
	} else if checkKind == CheckK8sDryRunServer {
		dryRun = "server"
	}
	if dryRun != "client" && dryRun != "server" {
		dryRun = "server"
	}

	parts := []string{kubectl, "apply", "--dry-run=" + dryRun, "-f", "-"}
	if k8s.SSH.RemoteKubeconfig != "" {
		if err := validateSafeToken("remote_kubeconfig", k8s.SSH.RemoteKubeconfig); err != nil {
			return "", err
		}
		parts = append(parts, "--kubeconfig="+k8s.SSH.RemoteKubeconfig)
	}
	if k8s.Context != "" {
		if err := validateSafeToken("context", k8s.Context); err != nil {
			return "", err
		}
		parts = append(parts, "--context="+k8s.Context)
	}
	if k8s.Namespace != "" {
		if err := validateSafeToken("namespace", k8s.Namespace); err != nil {
			return "", err
		}
		parts = append(parts, "--namespace="+k8s.Namespace)
	}
	return strings.Join(parts, " "), nil
}

func validateSafeToken(name, val string) error {
	const forbidden = ";|&`$><\n\r'\""
	if strings.ContainsAny(val, forbidden) || strings.ContainsAny(val, " \t") {
		return fmt.Errorf("unsafe characters in %s: %q", name, val)
	}
	return nil
}

func buildSSHBaseArgs(sshCfg config.SSHValidatorConfig, timeoutSec int) []string {
	connectTimeout := timeoutSec
	if connectTimeout <= 0 || connectTimeout > 10 {
		connectTimeout = 8
	}
	args := []string{
		"-o", "BatchMode=yes",
		"-o", fmt.Sprintf("ConnectTimeout=%d", connectTimeout),
	}
	if sshCfg.Port > 0 && sshCfg.Port != 22 {
		args = append(args, "-p", strconv.Itoa(sshCfg.Port))
	}
	if sshCfg.IdentityFile != "" {
		args = append(args, "-i", sshCfg.IdentityFile)
	}
	if sshCfg.ProxyJump != "" {
		args = append(args, "-J", sshCfg.ProxyJump)
	}
	if len(sshCfg.ExtraArgs) > 0 {
		args = append(args, sshCfg.ExtraArgs...)
	}
	return args
}

func formatSSHTarget(sshCfg config.SSHValidatorConfig) string {
	if sshCfg.User != "" {
		return sshCfg.User + "@" + sshCfg.Host
	}
	return sshCfg.Host
}

func execWithStdin(ctx context.Context, bin string, args []string, stdinContent, tool, mode string) ExternalResult {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin = strings.NewReader(stdinContent)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	combined := strings.TrimSpace(strings.TrimSpace(stderr.String()) + "\n" + strings.TrimSpace(stdout.String()))
	combined = strings.TrimSpace(combined)

	if err == nil {
		msg := "dry-run passed"
		if combined != "" {
			msg = firstLine(combined)
		}
		return ExternalResult{
			Ran:     true,
			Passed:  true,
			Skipped: false,
			Tool:    tool,
			Mode:    mode,
			Message: msg,
			Output:  truncateOutput(combined, 600),
		}
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ExternalResult{
			Ran:     true,
			Passed:  false,
			Skipped: true,
			Tool:    tool,
			Mode:    mode,
			Message: "external check timed out",
			Output:  truncateOutput(combined, 600),
		}
	}

	// Detect SSH / connectivity transport failures (exit code 255 or well-known network errors)
	// so offline fallback can gracefully skip instead of blocking practice.
	if isTransportFailure(err, combined, mode) {
		msg := "remote server unreachable"
		if combined != "" {
			msg = firstLine(combined)
		}
		return ExternalResult{
			Ran:     true,
			Passed:  false,
			Skipped: true,
			Tool:    tool,
			Mode:    mode,
			Message: msg,
			Output:  truncateOutput(combined, 600),
		}
	}

	msg := err.Error()
	if combined != "" {
		msg = firstLine(combined)
	}
	return ExternalResult{
		Ran:     true,
		Passed:  false,
		Skipped: false,
		Tool:    tool,
		Mode:    mode,
		Message: msg,
		Output:  truncateOutput(combined, 600),
	}
}

func isTransportFailure(err error, output, mode string) bool {
	if mode == "ssh_exec" {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 255 {
			return true
		}
	}
	lower := strings.ToLower(output)
	for _, needle := range []string{
		"could not resolve hostname",
		"connection refused",
		"connection timed out",
		"operation timed out",
		"no route to host",
		"permission denied (publickey",
		"dial tcp",
		"unable to connect to the server",
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

func firstLine(s string) string {
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			return ln
		}
	}
	return ""
}

func truncateOutput(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
