package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// fetchStore downloads a release of the store for linux/amd64, checks it
// against the release's published SHA-256 sums, and returns the path of its
// server binary. A release already fetched into dir is used again.
func fetchStore(target, version, dir string) (string, error) {
	bin := filepath.Join(dir, target+"-"+version, "server")
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	name := fmt.Sprintf("etcd-%s-linux-amd64.tar.gz", version)
	base := "https://github.com/etcd-io/etcd/releases/download/" + version + "/"
	want := "etcd"
	if target == "nats" {
		name = fmt.Sprintf("nats-server-%s-linux-amd64.tar.gz", version)
		base = "https://github.com/nats-io/nats-server/releases/download/" + version + "/"
		want = "nats-server"
	}
	if target == "rqlite" {
		// No sums are published with these releases: the archive is checked
		// against the sum taken when this was written.
		name = fmt.Sprintf("rqlite-%s-linux-amd64.tar.gz", version)
		base = "https://github.com/rqlite/rqlite/releases/download/" + version + "/"
		sum, ok := pinnedSums[name]
		if !ok {
			return "", fmt.Errorf("no sum kept for %s", name)
		}
		return fetchArchive(base, name, sum, "rqlited", bin)
	}
	if target == "vault" {
		v := strings.TrimPrefix(version, "v")
		base = "https://releases.hashicorp.com/vault/" + v + "/"
		return fetchZipSums(base, "vault_"+v+"_SHA256SUMS", "vault_"+v+"_linux_amd64.zip", "vault", bin)
	}
	if target == "openbao" {
		name = fmt.Sprintf("openbao_%s_linux_amd64.tar.gz", strings.TrimPrefix(version, "v"))
		base = "https://github.com/openbao/openbao/releases/download/" + version + "/"
		return fetchReleaseSums(base, "checksums.txt", name, "bao", bin)
	}
	return fetchRelease(base, name, want, bin)
}

var pinnedSums = map[string]string{
	"rqlite-v10.10.2-linux-amd64.tar.gz": "c7b8611d14214054c95f444ab7ea3abf645ade0283b7a4a49824e3ff9a4e8ece",
}

func fetchRelease(base, name, binName, bin string) (string, error) {
	return fetchReleaseSums(base, "SHA256SUMS", name, binName, bin)
}

func fetchReleaseSums(base, sumsName, name, binName, bin string) (string, error) {
	sums, err := get(base + sumsName)
	if err != nil {
		return "", err
	}
	want := ""
	_ = want
	sc := bufio.NewScanner(strings.NewReader(string(sums)))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && f[1] == name {
			want = f[0]
		}
	}
	if want == "" {
		return "", fmt.Errorf("no published sum for %s", name)
	}
	return fetchArchive(base, name, want, binName, bin)
}

func fetchArchive(base, name, want, binName, bin string) (string, error) {
	archive, err := get(base + name)
	if err != nil {
		return "", err
	}
	got := sha256.Sum256(archive)
	if hex.EncodeToString(got[:]) != want {
		return "", fmt.Errorf("%s: sha256 %x does not match the published %s", name, got, want)
	}
	gz, err := gzip.NewReader(strings.NewReader(string(archive)))
	if err != nil {
		return "", err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return "", fmt.Errorf("%s has no server binary", name)
		}
		if err != nil {
			return "", err
		}
		if filepath.Base(h.Name) == binName && h.Typeflag == tar.TypeReg {
			os.MkdirAll(filepath.Dir(bin), 0o755)
			f, err := os.OpenFile(bin+".part", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return "", err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return "", err
			}
			f.Close()
			return bin, os.Rename(bin+".part", bin)
		}
	}
}

func get(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// memAvailable is the host's available memory in bytes, from /proc/meminfo.
func memAvailable() int64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "MemAvailable:") {
			var kb int64
			fmt.Sscan(strings.TrimSpace(strings.TrimPrefix(line, "MemAvailable:")), &kb)
			return kb * 1024
		}
	}
	return 0
}

// fetchZipSums is fetchReleaseSums for a release published as a zip.
func fetchZipSums(base, sumsName, name, binName, bin string) (string, error) {
	sums, err := get(base + sumsName)
	if err != nil {
		return "", err
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[1] == name {
			want = f[0]
		}
	}
	if want == "" {
		return "", fmt.Errorf("no published sum for %s", name)
	}
	archive, err := get(base + name)
	if err != nil {
		return "", err
	}
	got := sha256.Sum256(archive)
	if hex.EncodeToString(got[:]) != want {
		return "", fmt.Errorf("%s: sha256 %x does not match the published %s", name, got, want)
	}
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return "", err
	}
	for _, f := range zr.File {
		if filepath.Base(f.Name) != binName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()
		os.MkdirAll(filepath.Dir(bin), 0o755)
		out, err := os.OpenFile(bin+".part", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			return "", err
		}
		out.Close()
		return bin, os.Rename(bin+".part", bin)
	}
	return "", fmt.Errorf("%s has no %s", name, binName)
}
