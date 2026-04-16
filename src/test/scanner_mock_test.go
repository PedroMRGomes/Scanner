package test

import (
	"errors"
	"io"
	"testing"
	"time"
	"context"
	"fmt"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"

	"scanner"
	"scanner/test/mock"
	"scanner/settings"

)

func openTestDB(t *testing.T) *bun.DB {
	conn := fmt.Sprintf(
		"postgres://%s:%s@%s/%s?%s",
		settings.TEST_DATABASE_USER,
		settings.TEST_DATABASE_PASS,
		settings.TEST_DATABASE_HOST,
		settings.TEST_DATABASE_NAME,
		settings.TEST_DATABASE_SSL,
	)

	db, err := scanner.ConnectToDB(conn)
	assert.NoError(t, err)
	return db
}

// handlehttp
func TestHandleHTTPSuccessWithMocks(t *testing.T) {
	mockNetOps := new(mock.MockNetOperations)
	mockConn := new(mock.MockConn)

	mockNetOps.On("DialTimeout", "tcp", "127.0.0.1:80").Return(mockConn, nil).Once()

	mockNetOps.On("GetReadTimeout").Return(1500 * time.Millisecond).Twice()

	mockConn.On("SetWriteDeadline", mock.Anything).Return(nil).Once()

	mockConn.On("Write", mock.Anything).Return(35, nil).Once()

	mockConn.On("SetReadDeadline", mock.Anything).Return(nil).Twice()

	mockConn.On("Read", mock.Anything).Return([]byte("HTTP/1.1 200 OK\r\n\r\nhello from mock http"), nil).Once()

	mockConn.On("Read", mock.Anything).Return([]byte{}, io.EOF).Once()

	mockConn.On("Close").Return(nil).Once()

	payload, errorFound := scanner.HandleHTTP(mockNetOps, "127.0.0.1", "80")

	assert.False(t, errorFound)
	assert.Contains(t, payload, "200 OK")
	assert.Contains(t, payload, "hello from mock http")

	mockNetOps.AssertExpectations(t)
	mockConn.AssertExpectations(t)
}

func TestHandleHTTPDialTimeoutErrorWithMocks(t *testing.T) {
	mockNetOps := new(mock.MockNetOperations)

	mockNetOps.On("DialTimeout", "tcp", "127.0.0.1:80").Return(nil, errors.New("dial timeout")).Once()

	payload, errorFound := scanner.HandleHTTP(mockNetOps, "127.0.0.1", "80")

	assert.True(t, errorFound)
	assert.Equal(t, "dial timeout", payload)

	mockNetOps.AssertExpectations(t)
}

func TestHandleHTTPWriteErrorWithMocks(t *testing.T) {
	mockNetOps := new(mock.MockNetOperations)
	mockConn := new(mock.MockConn)

	mockNetOps.On("DialTimeout", "tcp", "127.0.0.1:80").Return(mockConn, nil).Once()

	mockConn.On("SetWriteDeadline", mock.Anything).Return(nil).Once()

	mockConn.On("Write", mock.Anything).Return(0, errors.New("write failed")).Once()

	mockConn.On("Close").Return(nil).Once()

	payload, errorFound := scanner.HandleHTTP(mockNetOps, "127.0.0.1", "80")

	assert.True(t, errorFound)
	assert.Equal(t, "write failed", payload)

	mockNetOps.AssertExpectations(t)
	mockConn.AssertExpectations(t)
}

// handlehttps
func TestHandleHTTPSSuccessWithMocks(t *testing.T) {
	mockNetOps := new(mock.MockNetOperations)
	mockConn := new(mock.MockConn)

	mockNetOps.On("TLSDial", "tcp", "127.0.0.1:443", "127.0.0.1").Return(mockConn, nil).Once()

	mockNetOps.On("GetReadTimeout").Return(1500 * time.Millisecond).Twice()

	mockConn.On("SetWriteDeadline", mock.Anything).Return(nil).Once()

	mockConn.On("Write", mock.Anything).Return(35, nil).Once()

	mockConn.On("SetReadDeadline", mock.Anything).Return(nil).Twice()

	mockConn.On("Read", mock.Anything).Return([]byte("HTTP/1.1 200 OK\r\n\r\nhello from mock https"), nil).Once()

	mockConn.On("Read", mock.Anything).Return([]byte{}, io.EOF).Once()

	mockConn.On("Close").Return(nil).Once()

	payload, errorFound := scanner.HandleHTTPS(mockNetOps, "127.0.0.1", "443")

	assert.False(t, errorFound)
	assert.Contains(t, payload, "200 OK")
	assert.Contains(t, payload, "hello from mock https")

	mockNetOps.AssertExpectations(t)
	mockConn.AssertExpectations(t)
}

func TestHandleHTTPSTLSDialErrorWithMocks(t *testing.T) {
	mockNetOps := new(mock.MockNetOperations)

	mockNetOps.On("TLSDial", "tcp", "127.0.0.1:443", "127.0.0.1").Return(nil, errors.New("tls dial failed")).Once()

	payload, errorFound := scanner.HandleHTTPS(mockNetOps, "127.0.0.1", "443")

	assert.True(t, errorFound)
	assert.Equal(t, "tls dial failed", payload)

	mockNetOps.AssertExpectations(t)
}

func TestHandleHTTPSWriteErrorWithMocks(t *testing.T) {
	mockNetOps := new(mock.MockNetOperations)
	mockConn := new(mock.MockConn)

	mockNetOps.On("TLSDial", "tcp", "127.0.0.1:443", "127.0.0.1").Return(mockConn, nil).Once()

	mockConn.On("SetWriteDeadline", mock.Anything).Return(nil).Once()

	mockConn.On("Write", mock.Anything).Return(0, errors.New("https write failed")).Once()

	mockConn.On("Close").Return(nil).Once()

	payload, errorFound := scanner.HandleHTTPS(mockNetOps, "127.0.0.1", "443")

	assert.True(t, errorFound)
	assert.Equal(t, "https write failed", payload)

	mockNetOps.AssertExpectations(t)
	mockConn.AssertExpectations(t)
}

// scantarget
func TestScanTargetHTTPWithMockHandler(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	ctx := context.Background()
	mockNetOps := new(mock.MockNetOperations)
	mockHandler := new(mock.MockProtocolHandler)

	mockHandler.On("HandleHTTP", mockNetOps, "192.168.1.10", "80").
		Return("mock http payload", false).
		Once()

	output := scanner.CaptureOutput(func() {
		scanner.ScanTarget(db, ctx, mockNetOps, mockHandler, "192.168.1.10", "80", "HTTP")
	})

	assert.Contains(t, output, `"ip": "192.168.1.10"`)
	assert.Contains(t, output, `"port": "80"`)
	assert.Contains(t, output, `"protocol": "HTTP"`)
	assert.Contains(t, output, `"errors": false`)
	assert.Contains(t, output, `mock http payload`)

	mockHandler.AssertExpectations(t)
}

func TestScanTargetHTTPSWithMockHandler(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	ctx := context.Background()
	mockNetOps := new(mock.MockNetOperations)
	mockHandler := new(mock.MockProtocolHandler)

	mockHandler.On("HandleHTTPS", mockNetOps, "192.168.1.20", "443").
		Return("mock https payload", false).
		Once()

	output := scanner.CaptureOutput(func() {
		scanner.ScanTarget(db, ctx, mockNetOps, mockHandler, "192.168.1.20", "443", "HTTPS")
	})

	assert.Contains(t, output, `"ip": "192.168.1.20"`)
	assert.Contains(t, output, `"port": "443"`)
	assert.Contains(t, output, `"protocol": "HTTPS"`)
	assert.Contains(t, output, `"errors": false`)
	assert.Contains(t, output, `mock https payload`)

	mockHandler.AssertExpectations(t)
}

func TestScanTargetUnsupportedProtocolWithMockHandler(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	ctx := context.Background()
	mockNetOps := new(mock.MockNetOperations)
	mockHandler := new(mock.MockProtocolHandler)

	output := scanner.CaptureOutput(func() {
		scanner.ScanTarget(db, ctx, mockNetOps, mockHandler, "192.168.1.30", "21", "FTP")
	})

	assert.Contains(t, output, `"ip": "192.168.1.30"`)
	assert.Contains(t, output, `"port": "21"`)
	assert.Contains(t, output, `"protocol": "FTP"`)
	assert.Contains(t, output, `"errors": true`)
	assert.Contains(t, output, `Protocolo não suportado`)
}
