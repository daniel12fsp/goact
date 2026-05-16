// Package main implements the project verifier (./scripts/verify.sh shim).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type config struct {
	rootDir string

	coverageThreshold  float64
	skipCoverageGate   bool
	taskTimeout        time.Duration
	unitTimeout        time.Duration
	integrationTimeout time.Duration
	coverageProfile    string

	enforceGofmt   bool
	runIntegration bool

	verbose   bool
	tailLines int
	logDir    string
	jobs      int

	strictParser           bool
	failOnUnregisteredStep bool
}

func loadConfig(rootDir string) (config, error) {
	c := config{rootDir: rootDir}

	c.coverageThreshold = float64(envInt("COVERAGE_THRESHOLD", 0))
	c.skipCoverageGate = c.coverageThreshold <= 0
	c.coverageProfile = envString("COVERPROFILE", "/tmp/verify.cover.out")

	taskTimeout, err := envDuration("TASK_TIMEOUT", 3*time.Minute)
	if err != nil {
		return config{}, fmt.Errorf("verify/config: TASK_TIMEOUT: %w", err)
	}
	c.taskTimeout = taskTimeout

	unitTimeout, err := envDuration("UNIT_TIMEOUT", 3*time.Minute)
	if err != nil {
		return config{}, fmt.Errorf("verify/config: UNIT_TIMEOUT: %w", err)
	}
	c.unitTimeout = unitTimeout

	integrationTimeout, err := envDuration("INTEGRATION_TIMEOUT", 3*time.Minute)
	if err != nil {
		return config{}, fmt.Errorf("verify/config: INTEGRATION_TIMEOUT: %w", err)
	}
	c.integrationTimeout = integrationTimeout

	c.enforceGofmt = envBool("ENFORCE_GOFMT", true)
	c.runIntegration = envBool("RUN_INTEGRATION", true)

	c.verbose = envBool("VERIFY_VERBOSE", false)
	c.strictParser = envBool("VERIFY_STRICT_PARSER", false)
	c.failOnUnregisteredStep = envBool("VERIFY_FAIL_ON_UNREGISTERED_STEP", false)

	c.tailLines = envInt("VERIFY_TAIL_LINES", 80)
	c.logDir = envString("VERIFY_LOG_DIR", "/tmp/verify-logs")

	jobs := envInt("VERIFY_JOBS", 0)
	if jobs <= 0 {
		jobs = runtime.NumCPU()
		if jobs > 4 {
			jobs = 4
		}
		if jobs < 1 {
			jobs = 1
		}
	}
	c.jobs = jobs
	return c, nil
}

func envString(key, def string) string {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

func envInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

func envBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "t", "yes", "y", "on":
		return true
	case "0", "false", "f", "no", "n", "off":
		return false
	default:
		return def
	}
}

func envDuration(key string, def time.Duration) (time.Duration, error) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def, nil
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, err
	}
	return d, nil
}
