package utils

import (
	"reflect"
	"testing"
)

func TestUseBuildArgsPerEnv(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    bool
	}{
		{name: "absent", environ: []string{"PATH=/bin"}, want: false},
		{name: "true", environ: []string{"PLUGIN_BUILD_PER_ENV_APPROACH=true"}, want: true},
		{name: "false", environ: []string{"PLUGIN_BUILD_PER_ENV_APPROACH=false"}, want: false},
		{name: "empty", environ: []string{"PLUGIN_BUILD_PER_ENV_APPROACH="}, want: false},
		{name: "not exactly true", environ: []string{"PLUGIN_BUILD_PER_ENV_APPROACH=TRUE"}, want: false},
		{
			name:    "per-arg envs without the approach env",
			environ: []string{"PLUGIN_BUILD_ARG_PER_ENV_1=A=1"},
			want:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UseBuildArgsPerEnv(tt.environ); got != tt.want {
				t.Errorf("UseBuildArgsPerEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildArgsPerEnv(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    []string
	}{
		{
			name:    "no build arg envs",
			environ: []string{"PATH=/bin", "PLUGIN_BUILD_ARGS=A=1,B=2", "PLUGIN_BUILD_PER_ENV_APPROACH=true"},
			want:    []string{},
		},
		{
			name: "values with separators are kept whole",
			environ: []string{
				"PLUGIN_BUILD_ARG_PER_ENV_2=ARTIFACTORY_USERNAME=local-user",
				"PLUGIN_BUILD_ARG_PER_ENV_1=ARTIFACTORY_PASSWORD=local-repro,aaa;bbb",
			},
			want: []string{
				"ARTIFACTORY_PASSWORD=local-repro,aaa;bbb",
				"ARTIFACTORY_USERNAME=local-user",
			},
		},
		{
			name: "ordered numerically, not lexically",
			environ: []string{
				"PLUGIN_BUILD_ARG_PER_ENV_10=K10=v",
				"PLUGIN_BUILD_ARG_PER_ENV_2=K2=v",
				"PLUGIN_BUILD_ARG_PER_ENV_1=K1=v",
			},
			want: []string{"K1=v", "K2=v", "K10=v"},
		},
		{
			name: "equals signs, empty values and newlines are kept",
			environ: []string{
				"PLUGIN_BUILD_ARG_PER_ENV_1=A=x=y",
				"PLUGIN_BUILD_ARG_PER_ENV_2=B=",
				"PLUGIN_BUILD_ARG_PER_ENV_3=C=line1\nline2",
			},
			want: []string{"A=x=y", "B=", "C=line1\nline2"},
		},
		{
			name: "non-numeric suffixes, empty values and the old prefix are ignored",
			environ: []string{
				"PLUGIN_BUILD_ARG_PER_ENV_FOO=X=1",
				"PLUGIN_BUILD_ARG_PER_ENV_=X=2",
				"PLUGIN_BUILD_ARG_PER_ENV_+1=X=3",
				"PLUGIN_BUILD_ARG_PER_ENV_-1=X=4",
				"PLUGIN_BUILD_ARG_PER_ENV_2=",
				"PLUGIN_BUILD_ARG_0=X=5",
				"PLUGIN_BUILD_ARG_PER_ENV_1=OK=1",
			},
			want: []string{"OK=1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildArgsPerEnv(tt.environ)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BuildArgsPerEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}
