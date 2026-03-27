package test

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	
	"scanner"
)


//expandCIDR tests
func TestExpandCIDR(t *testing.T) {
	result, err := scanner.ExpandCIDR("192.168.1.0/30")

	require.NoError(t, err)

	expected := []string{
		"192.168.1.0",
		"192.168.1.1",
		"192.168.1.2",
		"192.168.1.3",
	}

	assert.Equal(t, expected, result)
}

func TestExpandCIDRInvalid(t *testing.T) {
	result, err := scanner.ExpandCIDR("invalid")

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestExpandCIDRSingleIP(t *testing.T) {
	result, err := scanner.ExpandCIDR("192.168.1.5/32")

	require.NoError(t, err)

	expected := []string{
		"192.168.1.5",
	}

	assert.Equal(t, expected, result)
}

func TestExpandCIDRTwoIPs(t *testing.T) {
	result, err := scanner.ExpandCIDR("192.168.1.0/31")

	require.NoError(t, err)

	expected := []string{
		"192.168.1.0",
		"192.168.1.1",
	}

	assert.Equal(t, expected, result)
}

func TestExpandCIDRSize(t *testing.T) {
	result, err := scanner.ExpandCIDR("192.168.1.0/24")

	require.NoError(t, err)

	assert.Equal(t, 256, len(result))
}


//incIP tests
func TestIncIP(t *testing.T) {
	ip := net.ParseIP("192.168.1.1").To4()

	require.NotNil(t, ip)

	scanner.IncIP(ip)

	expected := "192.168.1.2"
	result := ip.String()

	assert.Equal(t, expected, result)
}

func TestIncIPCarry(t *testing.T) {
	ip := net.ParseIP("192.168.1.255").To4()

	require.NotNil(t, ip)

	scanner.IncIP(ip)

	expected := "192.168.2.0"
	result := ip.String()

	assert.Equal(t, expected, result)
}

func TestIncIPOverflow(t *testing.T) {
	ip := net.ParseIP("255.255.255.255").To4()

	require.NotNil(t, ip)

	scanner.IncIP(ip)

	expected := "0.0.0.0"
	result := ip.String()

	assert.Equal(t, expected, result)
}


//errString tests
func TestErrStringNil(t *testing.T) {
	result := scanner.ErrString(nil)

	expected := ""

	assert.Equal(t, expected, result)
}

func TestErrStringWithError(t *testing.T) {
	err := errors.New("test error")

	result := scanner.ErrString(err)

	expected := "test error"

	assert.Equal(t, expected, result)
}

func TestErrStringEmptyError(t *testing.T) {
	err := errors.New("")

	result := scanner.ErrString(err)

	expected := ""

	assert.Equal(t, expected, result)
}
