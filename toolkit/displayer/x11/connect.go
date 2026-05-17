package x11

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jezek/xgb"

	"toolkit/log"
)

// connectX11 establishes an X11 connection. It first tries the standard XGB dial
// path (unix socket file /tmp/.X11-unix/XN). If that fails because the socket
// file is missing (common when the server only exposes a Linux abstract socket),
// it retries via the abstract socket path.
func connectX11(display string) (*xgb.Conn, error) {
	conn, err := xgb.NewConnDisplay(display)
	if err == nil {
		return conn, nil
	}

	displayNum, ok := localDisplayNumber(display)
	if !ok {
		return nil, err
	}

	// Only fall back for the specific case we can recover from.
	if !isMissingX11SocketFile(err, displayNum) {
		return nil, err
	}

	abstract, aerr := connectX11Abstract(displayNum)
	if aerr != nil {
		return nil, fmt.Errorf("toolkit/displayer/x11: connect abstract: %w (original: %v)", aerr, err)
	}
	return abstract, nil
}

func connectX11Abstract(displayNum int) (*xgb.Conn, error) {
	nc, err := net.Dial("unix", abstractX11Socket(displayNum))
	if err != nil {
		return nil, err
	}

	cookieHex, err := readXAuthCookieHex(displayNum)
	if err == nil {
		c, connErr := xgb.NewConnNetWithCookieHex(nc, cookieHex)
		if connErr == nil {
			return c, nil
		}

		closeBestEffort(nc)
		nc, err = net.Dial("unix", abstractX11Socket(displayNum))
		if err != nil {
			return nil, connErr
		}
	}

	c, connErr := xgb.NewConnNet(nc)
	if connErr != nil {
		return nil, connErr
	}
	return c, nil
}

func closeBestEffort(c io.Closer) {
	if c == nil {
		return
	}
	if err := c.Close(); err != nil {
		log.Warn("x11: close failed", "error", err)
	}
}

func abstractX11Socket(displayNum int) string {
	// Linux abstract socket: leading NUL byte means it is not in the filesystem.
	return "\x00/tmp/.X11-unix/X" + strconv.Itoa(displayNum)
}

func isMissingX11SocketFile(err error, displayNum int) bool {
	// xgb wraps dial errors as:
	//   "cannot connect to :0: dial unix /tmp/.X11-unix/X0: connect: no such file or directory"
	s := err.Error()
	needle := "/tmp/.X11-unix/X" + strconv.Itoa(displayNum)
	return strings.Contains(s, needle) && strings.Contains(s, "no such file or directory")
}

func localDisplayNumber(display string) (int, bool) {
	display, ok := displayOrEnv(display)
	if !ok {
		return 0, false
	}
	return parseLocalDisplayNumber(display)
}

func displayOrEnv(display string) (string, bool) {
	if display != "" {
		return display, true
	}
	display = os.Getenv("DISPLAY")
	return display, display != ""
}

func parseLocalDisplayNumber(display string) (int, bool) {
	colonIdx, ok := lastColon(display)
	if !ok {
		return 0, false
	}
	if isExplicitUnixSocketPath(display) {
		return 0, false
	}
	if !isLocalDisplayHost(display[:colonIdx]) {
		return 0, false
	}

	numPart, ok := displayNumberPart(display[colonIdx+1:])
	if !ok {
		return 0, false
	}
	return parseNonNegativeInt(numPart)
}

func lastColon(display string) (int, bool) {
	idx := strings.LastIndex(display, ":")
	return idx, idx >= 0
}

func isExplicitUnixSocketPath(display string) bool {
	return len(display) > 0 && display[0] == '/'
}

func isLocalDisplayHost(hostPart string) bool {
	host := strings.TrimSpace(hostPart)
	if host == "" {
		return true
	}
	if slashIdx := strings.LastIndex(host, "/"); slashIdx >= 0 {
		host = host[slashIdx+1:]
		if host == "" {
			// Handles forms like "unix/:0".
			return true
		}
	}
	return host == "unix"
}

func displayNumberPart(tail string) (string, bool) {
	if tail == "" {
		return "", false
	}
	if dotIdx := strings.Index(tail, "."); dotIdx >= 0 {
		tail = tail[:dotIdx]
	}
	return tail, tail != ""
}

func parseNonNegativeInt(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func readXAuthCookieHex(displayNum int) (string, error) {
	fname, err := xauthorityPath()
	if err != nil {
		return "", err
	}

	f, err := os.Open(fname) // #nosec G304 -- Xauthority path is user-controlled by design.
	if err != nil {
		return "", err
	}
	defer closeBestEffort(f)

	host, err := os.Hostname()
	if err != nil {
		return "", err
	}

	cookie, found, err := findCookieHex(f, host, displayNum)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("toolkit/displayer/x11: xauthority cookie not found")
	}
	return cookie, nil
}

func xauthorityPath() (string, error) {
	fname := os.Getenv("XAUTHORITY")
	if fname != "" {
		return fname, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".Xauthority"), nil
}

func findCookieHex(r io.Reader, host string, displayNum int) (string, bool, error) {
	for {
		family, addr, disp, name, data, err := readXAuthEntry(r)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", false, nil
			}
			return "", false, err
		}

		if xauthEntryMatches(family, addr, disp, host, displayNum) && name == "MIT-MAGIC-COOKIE-1" {
			if len(data) != 16 {
				return "", false, fmt.Errorf("toolkit/displayer/x11: invalid Xauthority cookie length: %d", len(data))
			}
			return hex.EncodeToString(data), true, nil
		}
	}
}

func xauthEntryMatches(family uint16, addr, disp, host string, displayNum int) bool {
	// Families per Xauth.h.
	const familyLocal = 256
	const familyWild = 65535

	addrMatch := (family == familyWild) || (family == familyLocal && addr == host)
	dispMatch := disp == "" || disp == strconv.Itoa(displayNum)
	return addrMatch && dispMatch
}

func readXAuthEntry(r io.Reader) (family uint16, addr, disp, name string, data []byte, err error) {
	if err := binary.Read(r, binary.BigEndian, &family); err != nil {
		return 0, "", "", "", nil, err
	}
	addr, err = readXAuthString(r)
	if err != nil {
		return 0, "", "", "", nil, err
	}
	disp, err = readXAuthString(r)
	if err != nil {
		return 0, "", "", "", nil, err
	}
	name, err = readXAuthString(r)
	if err != nil {
		return 0, "", "", "", nil, err
	}
	data, err = readXAuthBytes(r)
	if err != nil {
		return 0, "", "", "", nil, err
	}
	return family, addr, disp, name, data, nil
}

func readXAuthBytes(r io.Reader) ([]byte, error) {
	var n uint16
	if err := binary.Read(r, binary.BigEndian, &n); err != nil {
		return nil, err
	}
	if n == 0 {
		return []byte{}, nil
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, err
	}
	return b, nil
}

func readXAuthString(r io.Reader) (string, error) {
	b, err := readXAuthBytes(r)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
