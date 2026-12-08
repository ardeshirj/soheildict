package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
)

// fetch downloads each source not yet in out/src and checks every one against its sha256.
func fetch(args []string) error {
	c, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*srcDir, 0o755); err != nil {
		return err
	}
	var names []string
	for n := range c.Sources {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		s := c.Sources[n]
		path := filepath.Join(*srcDir, s.File)
		if _, err := os.Stat(path); err != nil {
			fmt.Printf("%s: downloading %s\n", n, s.URL)
			if err := download(s.URL, path); err != nil {
				return fmt.Errorf("%s: %w", n, err)
			}
		}
		if err := check(path, s.SHA256); err != nil {
			return fmt.Errorf("%s: %w (a new version? update sources.yaml on purpose)", n, err)
		}
		fmt.Printf("%s: %s, %s, sha256 checked\n", n, s.File, s.Version)
	}
	return nil
}

func download(url, path string) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	// Wikimedia refuses Go's default User-Agent (403): name the client and where it lives
	req.Header.Set("User-Agent", "soheildict (https://github.com/ardeshirj/soheildict)")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func sum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func check(path, want string) error {
	got, err := sum(path)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("%s: sha256 %s, sources.yaml has %s", path, got, want)
	}
	return nil
}
