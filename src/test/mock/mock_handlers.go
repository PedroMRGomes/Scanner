package mock

import( 
	"github.com/stretchr/testify/mock"

	"scanner"
)
type MockProtocolHandler struct {
	mock.Mock
}

func (m *MockProtocolHandler) HandleHTTP(netOps scanner.NetOperations, ip string, port string) (string, bool) {
	args := m.Called(netOps, ip, port)
	return args.String(0), args.Bool(1)
}

func (m *MockProtocolHandler) HandleHTTPS(netOps scanner.NetOperations, ip string, port string) (string, bool) {
	args := m.Called(netOps, ip, port)
	return args.String(0), args.Bool(1)
}