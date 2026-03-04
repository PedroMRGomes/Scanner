package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"
)

func main() {
	ipRange := "51.38.148.0/24" 
	//portSet := []int{80, 8000, 8080, 9000} // HTTP
	portSet := []int{443} // HTTPS
	protocol := "HTTPS" // "HTTP" ou "HTTPS"

	scan(ipRange, portSet, protocol)
}

// scan(IPRange, PortSet, Protocol): percorre o range e chama scanTarget
func scan(ipRange string, portSet []int, protocol string) {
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

// scanTarget(IP, Port, Protocol): conecta, envia request e imprime HTML completo no terminal
func scanTarget(ip string, port int, protocol string) {
	protocol = strings.ToUpper(strings.TrimSpace(protocol))
	address := fmt.Sprintf("%s:%d", ip, port)

	fmt.Println("==> Scanning", address, "Protocol:", protocol)

	connectTimeout := 700 * time.Millisecond
	readTimeout := 1500 * time.Millisecond

	if protocol == "HTTP" {
		conn, err := net.DialTimeout("tcp", address, connectTimeout)
		if err != nil {
			fmt.Println("FAIL:", err)
			return
		}
		defer conn.Close()

		request := fmt.Sprintf(
			"GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n",
			ip,
		)

		_ = conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
		_, _ = conn.Write([]byte(request))

		buffer := make([]byte, 1024)
		for {
			_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
			n, rerr := conn.Read(buffer)
			if n > 0 {
				fmt.Print(string(buffer[:n]))
			}
			if rerr != nil {
				if errString(rerr) != "" {
					fmt.Println("\n[read end]:", rerr)
				}
				break
			}
		}
		return
	}

	if protocol == "HTTPS" {
		dialer := &net.Dialer{Timeout: connectTimeout}
		conn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
			InsecureSkipVerify: true, 
			ServerName: ip,
		})
		if err != nil {
			fmt.Println("FAIL:", err)
			return
		}
		defer conn.Close()

		request := fmt.Sprintf(
			"GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n",
			ip,
		)

		_ = conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
		_, _ = conn.Write([]byte(request))

		buffer := make([]byte, 1024)
		for {
			_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
			n, rerr := conn.Read(buffer)
			if n > 0 {
				fmt.Print(string(buffer[:n])) 
			}
			if rerr != nil {
				if errString(rerr) != "" {
					fmt.Println("\n[read end]:", rerr)
				}
				break
			}
		}
		return
	}

	fmt.Println("Protocolo não suportado:", protocol, "(usa HTTP ou HTTPS)")
}

//  helpers 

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
		ipCopy := make(net.IP, len(ip))
		copy(ipCopy, ip)
		ips = append(ips, ipCopy.String())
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