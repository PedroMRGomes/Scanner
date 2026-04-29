package test

import (
	"scanner/cmd/scanner/command"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSimpleCommand(t *testing.T) {
	portset := []string{}
	ports, protocol := command.ParseSimpleCommand("http:80", portset)

	assert.Equal(t, "http", protocol)
	require.Equal(t, 1, len(ports))
	assert.Equal(t, "80", ports[0])
}

func TestSimpleCommandMultiplePorts(t *testing.T) {
	requests := command.ParseComplexCommand("https:80-443")

	require.Len(t, requests, 1)

	assert.Equal(t, "https", requests[0].Protocol)
	assert.Equal(t, []string{"80", "443"}, requests[0].Ports)
}

func TestComplexCommand(t *testing.T) {
	requests := command.ParseComplexCommand("http:80,https:443")

	require.Len(t, requests, 2)

	assert.Equal(t, "http", requests[0].Protocol)
	assert.Equal(t, []string{"80"}, requests[0].Ports)

	assert.Equal(t, "https", requests[1].Protocol)
	assert.Equal(t, []string{"443"}, requests[1].Ports)
}

func TestComplexCommandMultiplePorts(t *testing.T) {
	requests := command.ParseComplexCommand("http:80-8080,https:443-8443")

	require.Len(t, requests, 2)

	assert.Equal(t, "http", requests[0].Protocol)
	assert.Equal(t, []string{"80", "8080"}, requests[0].Ports)

	assert.Equal(t, "https", requests[1].Protocol)
	assert.Equal(t, []string{"443", "8443"}, requests[1].Ports)
}