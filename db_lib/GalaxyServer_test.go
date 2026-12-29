package db_lib

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollectionsEnv(t *testing.T) {
	vars := []string{"A=1", "ANSIBLE_GALAXY_SERVER_LIST=other"}

	assert.Equal(t, vars, collectionsEnv(LocalAppInstallingArgs{EnvironmentVars: vars}), "off by default")

	env := collectionsEnv(LocalAppInstallingArgs{
		EnvironmentVars: vars,
		GalaxyServer:    &GalaxyServer{URL: "https://semaphore.example.com/api/galaxy/", Token: "secret"},
	})
	assert.Equal(t, []string{
		"A=1", "ANSIBLE_GALAXY_SERVER_LIST=other",
		"ANSIBLE_GALAXY_SERVER_LIST=semaphore",
		"ANSIBLE_GALAXY_SERVER_SEMAPHORE_URL=https://semaphore.example.com/api/galaxy/",
		"ANSIBLE_GALAXY_SERVER_SEMAPHORE_TOKEN=secret",
	}, env, "the last value of a variable wins")
	assert.Len(t, vars, 2, "roles get the untouched variables")
}
