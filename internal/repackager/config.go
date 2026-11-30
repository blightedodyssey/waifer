package repackager

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Request struct {
	Name            string   `json:"name"`
	URL             string   `json:"url"`
	Command         string   `json:"command"`
	Args            []string `json:"args,omitempty"`
	WorkDir         string   `json:"workDir"`
	IconPath        string   `json:"iconPath"`
	DesktopShortcut bool     `json:"desktopShortcut"`
}

type App struct {
	Request
	Slug    string `json:"slug"`
	ExePath string `json:"exePath,omitempty"`
}

const configMarker = "WaiferWebUI-v1\x00"
const maxConfigBytes = 64 * 1024

var (
	appNamePattern = regexp.MustCompile(`^[\pL\pN][\pL\pN _.-]{0,63}$`)
	slugRuns       = regexp.MustCompile(`[^\pL\pN]+`)
	reservedNames  = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|COM[0-9¹²³]|LPT[0-9¹²³])$`)
)

func (req Request) clean() (App, error) {
	req.Name = strings.TrimSpace(req.Name)
	baseName, _, _ := strings.Cut(req.Name, ".")
	slug := strings.Trim(slugRuns.ReplaceAllString(strings.ToLower(req.Name), "-"), "-")
	if !appNamePattern.MatchString(req.Name) || strings.HasSuffix(req.Name, ".") ||
		reservedNames.MatchString(strings.TrimSpace(baseName)) || reservedNames.MatchString(slug) {
		return App{}, errors.New("enter a name using letters, numbers, spaces, dots, underscores or dashes, up to 64 characters")
	}
	u, err := WebURL(strings.TrimSpace(req.URL))
	if err != nil {
		return App{}, err
	}
	req.URL = u.String()
	req.Command = strings.TrimSpace(req.Command)
	req.WorkDir = strings.TrimSpace(req.WorkDir)
	req.IconPath = strings.TrimSpace(req.IconPath)
	if req.Command != "" {
		if !filepath.IsAbs(req.Command) || !strings.EqualFold(filepath.Ext(req.Command), ".exe") {
			return App{}, errors.New("the local start command must be an absolute .exe path")
		}
		if req.WorkDir == "" {
			req.WorkDir = filepath.Dir(req.Command)
		}
		if !filepath.IsAbs(req.WorkDir) {
			return App{}, errors.New("the working directory must be an absolute path")
		}
	} else if req.WorkDir != "" || len(req.Args) != 0 {
		return App{}, errors.New("choose a local start executable before setting arguments or a working directory")
	}
	if req.IconPath != "" && (!filepath.IsAbs(req.IconPath) || !strings.EqualFold(filepath.Ext(req.IconPath), ".ico")) {
		return App{}, errors.New("the custom icon must be an absolute .ico path")
	}
	for _, arg := range req.Args {
		if strings.ContainsRune(arg, 0) {
			return App{}, errors.New("start arguments cannot contain NUL characters")
		}
	}
	return App{Request: req, Slug: slug}, nil
}

// WebURL limits executable and external navigation to ordinary web URLs.
func WebURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Opaque != "" || u.Hostname() == "" ||
		(u.Scheme != "http" && u.Scheme != "https") || strings.ContainsAny(raw, "\\\r\n\t") {
		return nil, errors.New("enter a complete HTTP or HTTPS URL without embedded credentials")
	}
	if port := u.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return nil, errors.New("the WebUI URL has an invalid port")
		}
	}
	return u, nil
}

func SameOrigin(first, second string) bool {
	a, aErr := WebURL(first)
	b, bErr := WebURL(second)
	return aErr == nil && bErr == nil && a.Scheme == b.Scheme && originHost(a) == originHost(b)
}

// AllowsSecureUpgrade permits only the normal HTTP-to-HTTPS bootstrap
// redirect for an unchanged host on the default web ports.
func AllowsSecureUpgrade(first, second string) bool {
	a, aErr := WebURL(first)
	b, bErr := WebURL(second)
	return aErr == nil && bErr == nil && a.Scheme == "http" && b.Scheme == "https" &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		(a.Port() == "" || a.Port() == "80") && (b.Port() == "" || b.Port() == "443")
}

func originHost(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	} else if value, err := strconv.Atoi(port); err == nil {
		port = strconv.Itoa(value)
	}
	return net.JoinHostPort(strings.ToLower(u.Hostname()), port)
}

func appendConfig(dst *os.File, app App) error {
	app.ExePath = ""
	config, err := json.Marshal(app)
	if err != nil {
		return err
	}
	if len(config) > maxConfigBytes {
		return errors.New("the app configuration is too large")
	}
	var footer bytes.Buffer
	footer.WriteString(configMarker)
	footer.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(config))))
	_, err = io.Copy(dst, io.MultiReader(bytes.NewReader(config), &footer))
	return err
}

func ReadEmbeddedApp(exe string) (App, error) {
	file, err := os.Open(exe)
	if err != nil {
		return App{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return App{}, err
	}
	footer := make([]byte, len(configMarker)+8)
	offset := info.Size() - int64(len(footer))
	if offset < 0 {
		return App{}, errors.New("the executable does not contain a Waifer app")
	}
	if _, err = file.ReadAt(footer, offset); err != nil {
		return App{}, err
	}
	size := binary.LittleEndian.Uint64(footer[len(configMarker):])
	if !bytes.HasPrefix(footer, []byte(configMarker)) || size == 0 || size > maxConfigBytes || int64(size) > offset {
		return App{}, errors.New("the executable does not contain a Waifer app")
	}
	data := make([]byte, int(size))
	if _, err = file.ReadAt(data, offset-int64(size)); err != nil {
		return App{}, err
	}
	var embedded App
	if err = json.Unmarshal(data, &embedded); err != nil {
		return App{}, fmt.Errorf("read packaged app settings: %w", err)
	}
	app, err := embedded.Request.clean()
	if err != nil || app.Slug != embedded.Slug {
		return App{}, errors.New("the packaged app settings are invalid")
	}
	app.ExePath = exe
	return app, nil
}
