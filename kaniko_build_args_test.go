package kaniko

import (
	"os/exec"
	"strings"
	"testing"
)

func TestRedactBuildArgValuesHidesSecret(t *testing.T) {
	const password = "local-repro,aaa;bbb"
	cmd := exec.Command("/kaniko/executor",
		"--dockerfile=Dockerfile",
		"--build-arg", "ARTIFACTORY_PASSWORD="+password,
		"--build-arg", "ARTIFACTORY_USERNAME=local-user",
	)
	got := strings.Join(redactBuildArgValues(cmd.Args), " ")
	if strings.Contains(got, password) || strings.Contains(got, "local-user") {
		t.Fatalf("redacted command still contains a build arg value: %s", got)
	}
	if !strings.Contains(got, "--build-arg ARTIFACTORY_PASSWORD=***") {
		t.Fatalf("password arg was not redacted: %s", got)
	}
	if !strings.Contains(got, "--build-arg ARTIFACTORY_USERNAME=***") {
		t.Fatalf("username arg was not redacted: %s", got)
	}
}
