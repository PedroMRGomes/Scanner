package mock

import (
	"net"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockNetOperations struct {
	mock.Mock
}

func (m *MockNetOperations) DialTimeout(protocol, address string) (net.Conn, error) {
	args := m.Called(protocol, address)

	connArg := args.Get(0)

	if connArg == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(net.Conn), args.Error(1)
}

func (m *MockNetOperations) TLSDial(protocol, address, serverName string) (net.Conn, error) {
	args := m.Called(protocol, address, serverName)

	connArg := args.Get(0)

	if connArg == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(net.Conn), args.Error(1)
}

func (m *MockNetOperations) GetReadTimeout() time.Duration {
	args := m.Called()
	return args.Get(0).(time.Duration)
}