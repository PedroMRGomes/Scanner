package scanner

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

type ScanResult struct {
	IP        string `json:"ip"`
	Port      string `json:"port"`
	Protocol  string `json:"protocol"`
	Errors    bool   `json:"errors"`
	Payload   string `json:"payload"`
	ScannedAt string `json:"scannedAt"`
}

type NetOperations interface {
	DialTimeout(protocol, address string) (net.Conn, error)
	TLSDial(protocol, address, serverName string) (net.Conn, error)
	GetReadTimeout() time.Duration
}

type NetOps struct {
	connectTimeout time.Duration
	readTimeout    time.Duration
}

func NewNetOperations() NetOperations {
	return &NetOps{
		connectTimeout: 700 * time.Millisecond,
		readTimeout:    1500 * time.Millisecond,
	}
}

func (n *NetOps) DialTimeout(protocol, address string) (net.Conn, error) {
	return net.DialTimeout(protocol, address, n.connectTimeout)
}

func (n *NetOps) TLSDial(protocol, address, serverName string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: n.connectTimeout}

	return tls.DialWithDialer(dialer, protocol, address, &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         serverName,
	})
}

func (n *NetOps) GetReadTimeout() time.Duration {
	return n.readTimeout
}

type ProtocolHandler interface {
	HandleHTTP(netOps NetOperations, ip string, port string) (string, bool)
	HandleHTTPS(netOps NetOperations, ip string, port string) (string, bool)
}

type ProtocolHandlerS struct{}

func (h *ProtocolHandlerS) HandleHTTP(netOps NetOperations, ip string, port string) (string, bool) {
	return HandleHTTP(netOps, ip, port)
}

func (h *ProtocolHandlerS) HandleHTTPS(netOps NetOperations, ip string, port string) (string, bool) {
	return HandleHTTPS(netOps, ip, port)
}

func Scan(db bun.IDB, ctx context.Context, ipRange string, portSet []string, protocol string) {
	netOps := NewNetOperations()
	handler := &ProtocolHandlerS{}

	ips, err := ExpandCIDR(ipRange)
	if err != nil {
		fmt.Println("Erro no CIDR:", err)
		return
	}

	for _, ip := range ips {
		for _, port := range portSet {
			ScanTarget(db, ctx, netOps, handler, ip, port, protocol)
		}
	}
}

func ScanTarget(
	db bun.IDB,
	ctx context.Context,
	netOps NetOperations,
	handler ProtocolHandler,
	ip string,
	port string,
	protocol string,
) {
	protocol = strings.ToUpper(strings.TrimSpace(protocol))
	address := ip + ":" + port

	fmt.Println("==> Scanning", address, "Protocol:", protocol)

	var payload string
	var errorFound bool

	if protocol == "HTTP" {
		payload, errorFound = handler.HandleHTTP(netOps, ip, port)
	} else if protocol == "HTTPS" {
		payload, errorFound = handler.HandleHTTPS(netOps, ip, port)
	} else {
		payload = "Protocolo não suportado"
		errorFound = true
	}

	result := ScanResult{
		IP:        ip,
		Port:      port,
		Protocol:  protocol,
		Errors:    errorFound,
		Payload:   payload,
		ScannedAt: time.Now().Format(time.RFC3339),
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Println("Erro a gerar JSON:", err)
		return
	}

	fmt.Println(string(jsonData))

	sc := ScanJSON{
		IP:         ip,
		PORT:       port,
		PROTOCOL:   protocol,
		PAYLOAD: 	[]byte(payload),
		SCANNED_AT: time.Now(),
	}

	serving := !errorFound

	err = SaveScan(db, ctx, sc, serving)
	if err != nil {
		fmt.Println("Erro ao guardar scan na base de dados:", err)
	}
}

func HandleHTTP(netOps NetOperations, ip string, port string) (string, bool) {
	address := ip + ":" + port

	conn, err := netOps.DialTimeout("tcp", address)
	if err != nil {
		return err.Error(), true
	}
	defer conn.Close()

	request := fmt.Sprintf(
		"GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n",
		ip,
	)

	_ = conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	_, err = conn.Write([]byte(request))
	if err != nil {
		return err.Error(), true
	}

	buffer := make([]byte, 1024)
	var payload strings.Builder

	for {
		_ = conn.SetReadDeadline(time.Now().Add(netOps.GetReadTimeout()))
		n, rerr := conn.Read(buffer)

		if n > 0 {
			payload.Write(buffer[:n])
		}

		if rerr != nil {
			if ErrString(rerr) != "" {
				fmt.Println("\n[read end]:", rerr)
			}
			break
		}
	}

	return payload.String(), false
}

func HandleHTTPS(netOps NetOperations, ip string, port string) (string, bool) {
	address := ip + ":" + port

	conn, err := netOps.TLSDial("tcp", address, ip)
	if err != nil {
		return err.Error(), true
	}
	defer conn.Close()

	request := fmt.Sprintf(
		"GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n",
		ip,
	)

	_ = conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	_, err = conn.Write([]byte(request))
	if err != nil {
		return err.Error(), true
	}

	buffer := make([]byte, 1024)
	var payload strings.Builder

	for {
		_ = conn.SetReadDeadline(time.Now().Add(netOps.GetReadTimeout()))
		n, rerr := conn.Read(buffer)

		if n > 0 {
			payload.Write(buffer[:n])
		}

		if rerr != nil {
			if ErrString(rerr) != "" {
				fmt.Println("\n[read end]:", rerr)
			}
			break
		}
	}

	return payload.String(), false
}

func ExpandCIDR(cidr string) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}

	var ips []string
	for ip := ip.Mask(ipNet.Mask); ipNet.Contains(ip); IncIP(ip) {
		ips = append(ips, ip.String())
	}
	return ips, nil
}

func IncIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] != 0 {
			break
		}
	}
}
