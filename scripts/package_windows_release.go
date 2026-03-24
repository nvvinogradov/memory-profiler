// package_windows_release собирает и упаковывает Windows release artifact.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	artifactBase = "memory_profiler-windows-amd64"
	binaryName   = "memory_profiler.exe"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fail(err)
	}

	distDir := filepath.Join(root, "dist")
	stageRoot := filepath.Join(distDir, artifactBase)
	zipPath := filepath.Join(distDir, artifactBase+".zip")
	shaPath := zipPath + ".sha256"
	binaryPath := filepath.Join(distDir, binaryName)

	if err := os.RemoveAll(stageRoot); err != nil {
		fail(err)
	}
	if err := os.MkdirAll(distDir, 0o755); err != nil {
		fail(err)
	}
	if err := os.MkdirAll(stageRoot, 0o755); err != nil {
		fail(err)
	}

	version := resolveVersion(root)
	commit := resolveCommit(root)
	date := resolveDate(root)

	ldflags := []string{
		"-s",
		"-w",
		"-X", "memory_profiler/internal/buildinfo.Version=" + version,
		"-X", "memory_profiler/internal/buildinfo.Commit=" + commit,
		"-X", "memory_profiler/internal/buildinfo.Date=" + date,
	}

	buildArgs := []string{"build", "-trimpath", "-buildvcs=false", "-ldflags", strings.Join(ldflags, " "), "-o", binaryPath, "./cmd/memory_profiler"}
	buildCmd := exec.Command("go", buildArgs...)
	buildCmd.Dir = root
	buildCmd.Stdout = os.Stdout
	buildCmd.Stderr = os.Stderr
	buildCmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "GOTOOLCHAIN=local")
	if err := buildCmd.Run(); err != nil {
		fail(err)
	}

	mustCopyFile(binaryPath, filepath.Join(stageRoot, binaryName))
	mustCopyFile(filepath.Join(root, "app.yaml"), filepath.Join(stageRoot, "app.yaml"))
	mustCopyFile(filepath.Join(root, "profiler.yaml"), filepath.Join(stageRoot, "profiler.yaml"))
	mustCopyDir(filepath.Join(root, "internal", "web", "static"), filepath.Join(stageRoot, "internal", "web", "static"))

	_ = os.Remove(zipPath)
	if err := zipDirectory(stageRoot, zipPath); err != nil {
		fail(err)
	}
	if err := writeSHA256(zipPath, shaPath); err != nil {
		fail(err)
	}
	if err := os.RemoveAll(stageRoot); err != nil {
		fail(err)
	}

	_, _ = fmt.Fprintf(os.Stdout, "built %s\n", binaryPath)
	_, _ = fmt.Fprintf(os.Stdout, "built %s\n", zipPath)
	_, _ = fmt.Fprintf(os.Stdout, "built %s\n", shaPath)
}

func resolveVersion(root string) string {
	if value := strings.TrimSpace(os.Getenv("VERSION")); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("CI_COMMIT_TAG")); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("CI_COMMIT_SHORT_SHA")); value != "" {
		return "dev+" + value
	}
	if value := strings.TrimSpace(gitOutput(root, "describe", "--tags", "--exact-match")); value != "" {
		return value
	}
	if value := strings.TrimSpace(gitOutput(root, "rev-parse", "--short", "HEAD")); value != "" {
		return "dev+" + value
	}
	return "dev"
}

func resolveCommit(root string) string {
	if value := strings.TrimSpace(os.Getenv("COMMIT")); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("CI_COMMIT_SHA")); value != "" {
		return value
	}
	if value := strings.TrimSpace(gitOutput(root, "rev-parse", "HEAD")); value != "" {
		return value
	}
	return "none"
}

func resolveDate(root string) string {
	if value := strings.TrimSpace(os.Getenv("DATE")); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("CI_COMMIT_TIMESTAMP")); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("SOURCE_DATE_EPOCH")); value != "" {
		epoch, err := time.ParseDuration(value + "s")
		if err == nil {
			return time.Unix(0, 0).UTC().Add(epoch).Format(time.RFC3339)
		}
	}
	if value := strings.TrimSpace(gitOutput(root, "show", "-s", "--format=%cI", "HEAD")); value != "" {
		return value
	}
	return time.Now().UTC().Format(time.RFC3339)
}

func gitOutput(root string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func mustCopyFile(src, dst string) {
	in, err := os.Open(src)
	if err != nil {
		fail(err)
	}
	defer closeOrFail(in)

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		fail(err)
	}
	out, err := os.Create(dst)
	if err != nil {
		fail(err)
	}
	defer closeOrFail(out)

	if _, err := io.Copy(out, in); err != nil {
		fail(err)
	}
}

func mustCopyDir(src, dst string) {
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		mustCopyFile(path, target)
		return nil
	})
	if err != nil {
		fail(err)
	}
}

func zipDirectory(sourceDir, zipPath string) (err error) {
	file, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer closeOrReturn(file, &err)

	writer := zip.NewWriter(file)
	defer closeOrReturn(writer, &err)

	parent := filepath.Dir(sourceDir)
	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(parent, path)
		if err != nil {
			return err
		}
		zipName := filepath.ToSlash(rel)
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = zipName
		header.Method = zip.Deflate
		w, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		if _, err := io.Copy(w, in); err != nil {
			_ = in.Close()
			return err
		}
		return in.Close()
	})
}

func writeSHA256(sourcePath, destPath string) (err error) {
	file, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer closeOrReturn(file, &err)

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return err
	}
	sum := hex.EncodeToString(hash.Sum(nil))
	line := fmt.Sprintf("%s  %s\n", sum, filepath.Base(sourcePath))
	return os.WriteFile(destPath, []byte(line), 0o644)
}

func fail(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func closeOrFail(closer io.Closer) {
	if err := closer.Close(); err != nil {
		fail(err)
	}
}

func closeOrReturn(closer io.Closer, target *error) {
	if err := closer.Close(); err != nil && *target == nil {
		*target = err
	}
}
