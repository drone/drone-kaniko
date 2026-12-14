package utils

import (
	"reflect"
	"testing"
)

func TestBuildArgsPerEnv(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    []string
	}{
		{
			name:    "no build arg envs",
			environ: []string{"PATH=/bin", "PLUGIN_BUILD_ARGS=A=1,B=2"},
			want:    []string{},
		},
		{
			name: "values with separators are kept whole",
			environ: []string{
				"PLUGIN_BUILD_ARG_1=ARTIFACTORY_USERNAME=local-user",
				"PLUGIN_BUILD_ARG_0=ARTIFACTORY_PASSWORD=local-repro,aaa;bbb",
			},
			want: []string{
				"ARTIFACTORY_PASSWORD=local-repro,aaa;bbb",
				"ARTIFACTORY_USERNAME=local-user",
			},
		},
		{
			name: "ordered numerically, not lexically",
			environ: []string{
				"PLUGIN_BUILD_ARG_10=K10=v",
				"PLUGIN_BUILD_ARG_2=K2=v",
				"PLUGIN_BUILD_ARG_0=K0=v",
			},
			want: []string{"K0=v", "K2=v", "K10=v"},
		},
		{
			name: "equals signs, empty values and newlines are kept",
			environ: []string{
				"PLUGIN_BUILD_ARG_0=A=x=y",
				"PLUGIN_BUILD_ARG_1=B=",
				"PLUGIN_BUILD_ARG_2=C=line1\nline2",
			},
			want: []string{"A=x=y", "B=", "C=line1\nline2"},
		},
		{
			name: "non-numeric suffixes and empty values are ignored",
			environ: []string{
				"PLUGIN_BUILD_ARG_FOO=X=1",
				"PLUGIN_BUILD_ARG_=X=2",
				"PLUGIN_BUILD_ARG_+1=X=3",
				"PLUGIN_BUILD_ARG_-1=X=4",
				"PLUGIN_BUILD_ARG_1=",
				"PLUGIN_BUILD_ARG_0=OK=1",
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
