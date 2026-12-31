package locale

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var choices = []string{"auto", "en", "zh-CN", "zh-TW", "zh-HK"}

func preferencePath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "rinb", "language"), nil
}

func readPreference() (string, error) {
	path, err := preferencePath()
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "auto", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 32 {
		return "", fmt.Errorf("invalid language file %q", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 33))
	if err != nil {
		return "", err
	}
	tag := strings.TrimSpace(string(data))
	if !slices.Contains(choices, tag) {
		return "", fmt.Errorf("invalid language file %q", path)
	}
	return tag, nil
}

func Preference() string {
	tag, err := readPreference()
	if err != nil {
		return "auto"
	}
	return tag
}

// SavePreference stores only a validated language tag, never a shell fragment.
func SavePreference(tag string) error {
	if !slices.Contains(choices, tag) {
		return errors.New("language: auto | en | zh-CN | zh-TW | zh-HK")
	}
	path, err := preferencePath()
	if err != nil {
		return err
	}
	previous, err := readPreference()
	if err != nil || previous == tag {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".language-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(tag + "\n")
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	actual, err := readPreference()
	if err != nil {
		return err
	}
	if actual != tag {
		return fmt.Errorf("could not verify %q", path)
	}
	return nil
}
