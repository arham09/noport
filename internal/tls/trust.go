package tls

import (
	"fmt"
	"os/exec"
	"runtime"
)

// InstallCA installs the CA certificate into the system trust store.
func InstallCA(certPath string) error {
	switch runtime.GOOS {
	case "darwin":
		return installCADarwin(certPath)
	case "linux":
		return installCALinux(certPath)
	default:
		return fmt.Errorf("unsupported OS: %s — please manually install %s", runtime.GOOS, certPath)
	}
}

func installCADarwin(certPath string) error {
	cmd := exec.Command("security", "add-trusted-cert",
		"-d", "-r", "trustRoot",
		"-k", "/Library/Keychains/System.keychain",
		certPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("installing CA on macOS (may need sudo): %s: %w", string(output), err)
	}
	return nil
}

func installCALinux(certPath string) error {
	// Copy to ca-certificates directory
	cmd := exec.Command("cp", certPath, "/usr/local/share/ca-certificates/portless-ca.crt")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("copying CA certificate (may need sudo): %s: %w", string(output), err)
	}

	// Update certificates
	cmd = exec.Command("update-ca-certificates")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("updating CA certificates: %s: %w", string(output), err)
	}

	return nil
}
