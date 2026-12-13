package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type File struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type request struct {
	Protocol  int    `json:"protocol"`
	Operation string `json:"operation"`
	Files     []File `json:"files"`
}

type response struct {
	Protocol int     `json:"protocol"`
	OK       bool    `json:"ok"`
	Hash     *string `json:"hash"`
	Error    *string `json:"error"`
}

func executable() (string, error) {
	if configured := os.Getenv("RAIN_ENGINE_PATH"); configured != "" {
		resolved, err := exec.LookPath(configured)
		if err != nil {
			return "", err
		}
		return filepath.Abs(resolved)
	}
	return exec.LookPath("rain-engine")
}

// Available reports whether the standalone Rust worker can be started.
func Available() bool {
	_, err := executable()
	return err == nil
}

// HashFiles delegates deterministic file hashing to the Rust worker process.
func HashFiles(files []File) (string, error) {
	binary, err := executable()
	if err != nil {
		return "", fmt.Errorf("rain-engine no está disponible: %w", err)
	}

	payload, err := json.Marshal(request{
		Protocol:  1,
		Operation: "hash_files",
		Files:     files,
	})
	if err != nil {
		return "", fmt.Errorf("serializando solicitud: %w", err)
	}

	cmd := exec.Command(binary)
	cmd.Stdin = bytes.NewReader(payload)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, runErr := cmd.Output()

	var result response
	if err := json.Unmarshal(output, &result); err != nil {
		if runErr != nil {
			return "", fmt.Errorf("ejecutando rain-engine: %w: %s", runErr, stderr.String())
		}
		return "", fmt.Errorf("respuesta JSON inválida de rain-engine: %w", err)
	}
	if runErr != nil && result.Error == nil {
		return "", fmt.Errorf("ejecutando rain-engine: %w: %s", runErr, stderr.String())
	}
	if result.Protocol != 1 {
		return "", fmt.Errorf("versión de protocolo incompatible: %d", result.Protocol)
	}
	if !result.OK {
		if result.Error != nil {
			return "", fmt.Errorf("%s", *result.Error)
		}
		return "", fmt.Errorf("rain-engine devolvió un error sin descripción")
	}
	if result.Hash == nil {
		return "", fmt.Errorf("rain-engine no devolvió un hash")
	}
	return *result.Hash, nil
}
