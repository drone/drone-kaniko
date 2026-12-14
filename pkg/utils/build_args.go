package utils

import (
	"sort"
	"strconv"
	"strings"
)

// BuildArgEnvPrefix is the prefix of the envs that each carry one build arg
// as KEY=value, numbered from 0: PLUGIN_BUILD_ARG_0, PLUGIN_BUILD_ARG_1, ...
const BuildArgEnvPrefix = "PLUGIN_BUILD_ARG_"

// BuildArgsPerEnv returns the build args found in environ (formatted like
// os.Environ) under PLUGIN_BUILD_ARG_<n>, ordered by n. Each value is
// returned unchanged, so commas, semicolons and '=' inside it are kept.
func BuildArgsPerEnv(environ []string) []string {
	type indexedArg struct {
		index int
		arg   string
	}
	var found []indexedArg
	for _, env := range environ {
		name, value, ok := strings.Cut(env, "=")
		if !ok || value == "" || !strings.HasPrefix(name, BuildArgEnvPrefix) {
			continue
		}
		index, ok := parseBuildArgIndex(strings.TrimPrefix(name, BuildArgEnvPrefix))
		if !ok {
			continue
		}
		found = append(found, indexedArg{index: index, arg: value})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].index < found[j].index })

	args := make([]string, 0, len(found))
	for _, f := range found {
		args = append(args, f.arg)
	}
	return args
}

// parseBuildArgIndex accepts only plain digits, so names such as
// PLUGIN_BUILD_ARG_FOO or PLUGIN_BUILD_ARG_+1 are not read as build args.
func parseBuildArgIndex(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	index, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return index, true
}
