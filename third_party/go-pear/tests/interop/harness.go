package interop

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// NodePeer manages the lifecycle of a spawned Node.js fixture peer process.
type NodePeer struct {
	cmd       *exec.Cmd
	Port      int
	stdoutBuf strings.Builder
	stderrBuf strings.Builder
}

// CheckNodeAvailable returns true if node is installed and runnable.
func CheckNodeAvailable() bool {
	cmd := exec.Command("node", "--version")
	return cmd.Run() == nil
}

// SpawnNodePeer launches a Node.js fixture script and waits for the READY:<port> signal.
func SpawnNodePeer(scriptName string, extraArgs ...string) (*NodePeer, error) {
	if !CheckNodeAvailable() {
		return nil, fmt.Errorf("node is not available on PATH")
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	// Resolve fixtures path relative to project root or current package
	fixturesDir := filepath.Join(wd, "fixtures")
	if _, err := os.Stat(fixturesDir); os.IsNotExist(err) {
		fixturesDir = filepath.Join(wd, "tests", "interop", "fixtures")
	}

	scriptPath := filepath.Join(fixturesDir, scriptName)
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("fixture script not found: %s", scriptPath)
	}

	args := append([]string{scriptPath, "--port=0"}, extraArgs...)
	cmd := exec.Command("node", args...)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start node peer: %w", err)
	}

	peer := &NodePeer{
		cmd: cmd,
	}

	readyChan := make(chan int, 1)
	errChan := make(chan error, 1)

	// Read stdout for READY:<port>
	go func() {
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			line := scanner.Text()
			peer.stdoutBuf.WriteString(line + "\n")
			if strings.HasPrefix(line, "READY:") {
				portStr := strings.TrimPrefix(line, "READY:")
				if p, err := strconv.Atoi(strings.TrimSpace(portStr)); err == nil {
					readyChan <- p
				}
			}
		}
	}()

	go func() {
		scanner := bufio.NewScanner(stderrPipe)
		for scanner.Scan() {
			peer.stderrBuf.WriteString(scanner.Text() + "\n")
		}
	}()

	select {
	case port := <-readyChan:
		peer.Port = port
		return peer, nil
	case err := <-errChan:
		_ = cmd.Process.Kill()
		return nil, err
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("timed out waiting for node peer readiness. Output:\n%s\nStderr:\n%s", peer.stdoutBuf.String(), peer.stderrBuf.String())
	}
}

// Connect opens a TCP connection to the Node.js peer.
func (p *NodePeer) Connect() (net.Conn, error) {
	return net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.Port), 2*time.Second)
}

// Close terminates the Node.js process gracefully.
func (p *NodePeer) Close() error {
	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	_ = p.cmd.Process.Kill()
	_ = p.cmd.Wait()
	return nil
}
