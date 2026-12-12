package server

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"strings"
	"time"
)

// addressesFromListenAddr определяет IP-адреса и DNS-имена для сертификата
// по адресу прослушивания сервера (host:port).
//   - пустой хост или 0.0.0.0/:: — слушаются все интерфейсы: loopback и адреса всех интерфейсов;
//   - IP-адрес — только он;
//   - имя хоста — DNS-имя и IP-адреса, в которые оно разрешается.
func addressesFromListenAddr(listenAddr string) ([]net.IP, []string, error) {
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return nil, nil, err
	}
	host = strings.Trim(host, "[]")

	ip := net.ParseIP(host)

	if ip != nil && !ip.IsUnspecified() {
		return []net.IP{ip}, nil, nil
	}

	if host != "" && ip == nil {
		ips, err := net.LookupIP(host)
		if err != nil {
			return nil, []string{host}, nil
		}
		return ips, []string{host}, nil
	}

	// слушаем все интерфейсы
	ips := []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, nil, err
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsUnspecified() {
			ips = append(ips, ipNet.IP)
		}
	}
	return ips, []string{"localhost"}, nil
}

// Создает файлы сертификата и публичного ключа с указанными именами.
// Сертификат выпускается для адресов, на которых сервер слушает (listenAddr).
func generatePemFiles(certificatePemPath string, keyPemPath string, listenAddr string) error {
	ipAddresses, dnsNames, err := addressesFromListenAddr(listenAddr)
	if err != nil {
		return err
	}

	// создаём шаблон сертификата
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1658),
		Subject: pkix.Name{
			Organization: []string{"MyCert"},
			Country:      []string{"RU"},
		},
		DNSNames:     dnsNames,
		IPAddresses:  ipAddresses,
		NotBefore:    time.Now(),
		NotAfter:     time.Now().AddDate(10, 0, 0),
		SubjectKeyId: []byte{1, 2, 3, 4, 6},
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return err
	}

	// создаём сертификат x.509
	certBytes, err := x509.CreateCertificate(rand.Reader, cert, cert, &privateKey.PublicKey, privateKey)
	if err != nil {
		return err
	}

	// кодируем сертификат и ключ в формате PEM, который
	// используется для хранения и обмена криптографическими ключами
	var certPEM bytes.Buffer
	err = pem.Encode(&certPEM, &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certBytes,
	})
	if err != nil {
		return err
	}

	var privateKeyPEM bytes.Buffer
	err = pem.Encode(&privateKeyPEM, &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})
	if err != nil {
		return err
	}

	// Сохраняем сертификат и приватный ключ
	if err = os.WriteFile(certificatePemPath, certPEM.Bytes(), 0644); err != nil {
		return err
	}

	if err = os.WriteFile(keyPemPath, privateKeyPEM.Bytes(), 0644); err != nil {
		return err
	}

	return nil
}
