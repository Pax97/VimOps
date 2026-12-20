package validator

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"

	"vimops/internal/config"
)

// SSHTunnel manages a session-scoped `ssh -N -L` port-forward process with clean teardown.
type SSHTunnel struct {
	cmd       *exec.Cmd
	localAddr string
	cancel    context.CancelFunc
	done      chan error
	closeOnce sync.Once
}

// LocalAddr returns the local host:port bound by the tunnel (e.g. "127.0.0.1:16443").
func (t *SSHTunnel) LocalAddr() string {
	if t == nil {
		return ""
	}
	return t.localAddr
}

// StartSSHTunnel opens an `ssh -N -T -L` port-forward tunnel and waits until the local port accepts connections.
func StartSSHTunnel(
	parentCtx context.Context,
	sshBin string,
	sshCfg config.SSHValidatorConfig,
	waitTimeout time.Duration,
) (*SSHTunnel, error) {
	return startSSHTunnelWithProbe(parentCtx, sshBin, sshCfg, waitTimeout, defaultTCPProbe)
}

func defaultTCPProbe(addr string) error {
	conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
	if err != nil {
		return err
	}
	return conn.Close()
}

func startSSHTunnelWithProbe(
	parentCtx context.Context,
	sshBin string,
	sshCfg config.SSHValidatorConfig,
	waitTimeout time.Duration,
	probe func(addr string) error,
) (*SSHTunnel, error) {
	if strings.TrimSpace(sshCfg.Host) == "" {
		return nil, fmt.Errorf("ssh tunnel requires validators.k8s.ssh.host")
	}
	if sshBin == "" {
		sshBin = "ssh"
	}
	sshPath, err := exec.LookPath(sshBin)
	if err != nil {
		return nil, fmt.Errorf("ssh binary %q not found: %w", sshBin, err)
	}

	localPort := sshCfg.TunnelLocalPort
	if localPort < 1 || localPort > 65535 {
		localPort = 16443
	}
	remoteHost := strings.TrimSpace(sshCfg.TunnelRemoteHost)
	if remoteHost == "" {
		remoteHost = "127.0.0.1"
	}
	remotePort := sshCfg.TunnelRemotePort
	if remotePort < 1 || remotePort > 65535 {
		remotePort = 6443
	}
	if waitTimeout <= 0 {
		waitTimeout = 6 * time.Second
	}

	localAddr := fmt.Sprintf("127.0.0.1:%d", localPort)
	forwardSpec := fmt.Sprintf("%s:%s:%d", localAddr, remoteHost, remotePort)

	args := buildSSHBaseArgs(sshCfg, int(waitTimeout.Seconds()))
	args = append(args,
		"-N", "-T",
		"-o", "ExitOnForwardFailure=yes",
		"-o", "ServerAliveInterval=15",
		"-L", forwardSpec,
		formatSSHTarget(sshCfg),
	)

	ctx, cancel := context.WithCancel(parentCtx)
	cmd := exec.CommandContext(ctx, sshPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start ssh tunnel: %w", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	t := &SSHTunnel{
		cmd:       cmd,
		localAddr: localAddr,
		cancel:    cancel,
		done:      done,
	}

	deadline := time.NewTimer(waitTimeout)
	defer deadline.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		if probe(localAddr) == nil {
			return t, nil
		}

		select {
		case waitErr := <-done:
			cancel()
			errMsg := strings.TrimSpace(stderr.String())
			if errMsg != "" {
				return nil, fmt.Errorf("ssh tunnel exited early: %s", errMsg)
			}
			return nil, fmt.Errorf("ssh tunnel exited early: %v", waitErr)
		case <-deadline.C:
			_ = t.Close()
			return nil, fmt.Errorf("ssh tunnel timed out waiting for %s", localAddr)
		case <-parentCtx.Done():
			_ = t.Close()
			return nil, parentCtx.Err()
		case <-ticker.C:
		}
	}
}

// Close terminates the SSH tunnel subprocess cleanly and waits for exit.
func (t *SSHTunnel) Close() error {
	if t == nil {
		return nil
	}
	var closeErr error
	t.closeOnce.Do(func() {
		if t.cancel != nil {
			t.cancel()
		}
		if t.cmd != nil && t.cmd.Process != nil {
			_ = t.cmd.Process.Kill()
		}
		if t.done != nil {
			select {
			case err := <-t.done:
				closeErr = err
			case <-time.After(2 * time.Second):
			}
		}
	})
	return closeErr
}
