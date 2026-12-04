package secrets

import (
	"context"

	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

// Get retrieves a secret by invoking the external `secrets` binary.
// It sanitizes inputs, enforces a timeout, trims whitespace, and avoids
// returning raw diagnostics that may contain secrets.
func Get(secretName string) string {
	if strings.TrimSpace(secretName) == "" {
		log.Warn().Msg("secrets.Get called with empty secretName")
		return ""
	}

	// Validate secret name format to prevent command injection
	if !isValidSecretName(secretName) {
		log.Warn().Msg("secrets.Get called with invalid secret name format")
		return ""
	}

	// Avoid long-running or stuck child processes.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Use absolute env as needed; append a helper env var if required.
	cmd := exec.CommandContext(ctx, "secrets", "-out=stdout", "get", secretName)

	out, err := cmd.Output()
	if err != nil {
		// Log a generic error message without exposing secret names or command details
		log.Error().Msg("failed to retrieve secret from secrets service")
		return ""
	}

	s := strings.TrimSpace(string(out))
	if s == "" {
		// Log without exposing the actual secret name
		log.Warn().Msg("secrets service returned empty value")
	}

	return s
}

// isValidSecretName validates the secret name format to prevent command injection.
// Only allows alphanumeric characters, hyphens, underscores, and forward slashes.
// Additional constraints:
// - Maximum length of 256 characters to prevent buffer overflow attacks
// - Cannot start or end with forward slash to prevent path traversal
// - Cannot contain consecutive forward slashes
func isValidSecretName(secretName string) bool {
	// Enforce maximum length to prevent buffer overflow attacks
	if len(secretName) == 0 || len(secretName) > 256 {
		return false
	}

	// Only allow safe characters: alphanumeric, hyphens, underscores, and forward slashes
	re := regexp.MustCompile(`^[a-zA-Z0-9/_-]+$`)
	if !re.MatchString(secretName) {
		return false
	}

	// Prevent path traversal: cannot start or end with forward slash
	if strings.HasPrefix(secretName, "/") || strings.HasSuffix(secretName, "/") {
		return false
	}

	// Prevent path traversal: cannot contain consecutive forward slashes
	if strings.Contains(secretName, "//") {
		return false
	}

	// Prevent directory traversal patterns
	if strings.Contains(secretName, "..") {
		return false
	}

	return true
}
