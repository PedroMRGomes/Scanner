package scanner

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"
)

type ScanResult struct {
	IP        string `json:"ip"`
	Port      string `json:"port"`
	Protocol  string `json:"protocol"`
	Errors    bool   `json:"errors"`
	Payload   string `json:"payload"`
	ScannedAt string `json:"scannedAt"`
}

type NetOperations struct {
	connectTimeout time.Time
}

func NewNetOperations() *NetOperations {
	return &netOperations{
		connectTimeout: 700 * time.Millisecond,
	}
}

func (n *NetOperations) DialTimeout(protocol, address string) (*net.Connection, error) {
	conn, err := net.DialTimeout(protocol, address, n.connectTimeout)
	return conn, err
}

// scan(IPRange, PortSet, Protocol): percorre o range e chama scanTarget
func Scan(ipRange string, portSet []string, protocol string) {
	ips, err := expandCIDR(ipRange)
	if err != nil {
		fmt.Println("Erro no CIDR:", err)
		return
	}

	for _, ip := range ips {
		for _, port := range portSet {
			scanTarget(ip, port, protocol)
		}
	}
}

// scanTarget(IP, Port, Protocol): conecta, envia request e cria JSON com o resultado
func scanTarget(ip string, port string, protocol string) {
	protocol = strings.ToUpper(strings.TrimSpace(protocol))
	address := ip + ":" + port

	fmt.Println("==> Scanning", address, "Protocol:", protocol)

	var payload string
	var errorFound bool

	if protocol == "HTTP" {
		payload, errorFound = handleHTTP(ip, port)
	} else if protocol == "HTTPS" {
		payload, errorFound = handleHTTPS(ip, port)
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
}

func handleHTTP(net *netOperations, ip string, port string) (string, bool) {
	address := ip + ":" + port
	connectTimeout := 700 * time.Millisecond
	readTimeout := 1500 * time.Millisecond

	conn, err := net.DialTimeout("tcp", address, connectTimeout)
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
		_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
		n, rerr := conn.Read(buffer)

		if n > 0 {
			payload.Write(buffer[:n])
		}

		if rerr != nil {
			if errString(rerr) != "" {
				fmt.Println("\n[read end]:", rerr)
			}
			break
		}
	}

	return payload.String(), false
}

func handleHTTPS(ip string, port string) (string, bool) {
	address := ip + ":" + port
	connectTimeout := 700 * time.Millisecond
	readTimeout := 1500 * time.Millisecond

	dialer := &net.Dialer{Timeout: connectTimeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         ip,
	})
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
		_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
		n, rerr := conn.Read(buffer)

		if n > 0 {
			payload.Write(buffer[:n])
		}

		if rerr != nil {
			if errString(rerr) != "" {
				fmt.Println("\n[read end]:", rerr)
			}
			break
		}
	}

	return payload.String(), false
}

// helpers

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// CIDR utils

func expandCIDR(cidr string) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}

	var ips []string
	for ip := ip.Mask(ipNet.Mask); ipNet.Contains(ip); incIP(ip) {
		ips = append(ips, ip.String())
	}
	return ips, nil
}

func incIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] != 0 {
			break
		}
	}
}
