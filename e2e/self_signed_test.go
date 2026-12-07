/*
 * Copyright 2026 steadybit GmbH. All rights reserved.
 */

package e2e

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/steadybit/action-kit/go/action_kit_test/e2e"
	"github.com/steadybit/extension-kit/extlogging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const selfSignedCaConfigMap = "grafana-self-signed-ca"

// The TestWithMinikubeSelfSignedCertificate* tests run the extension against a Grafana served over HTTPS
// with a self-signed certificate: it must refuse the connection by default, and accept it once the operator
// either skips verification or mounts the CA. Each configuration gets its own cluster, as the e2e harness
// cannot reconfigure a Deployment in place (it waits on the terminating pod of the previous revision). They
// are separate tests so CI runs each in its own job, in parallel.

func TestWithMinikubeSelfSignedCertificateRejected(t *testing.T) {
	withSelfSignedGrafana(t, "rejects self-signed certificate by default", nil, testNoAlertRulesDiscovered)
}

func TestWithMinikubeSelfSignedCertificateInsecureSkipVerify(t *testing.T) {
	withSelfSignedGrafana(t, "accepts self-signed certificate with insecureSkipVerify",
		[]string{"--set", "grafana.insecureSkipVerify=true"},
		func(*mockServer) func(t *testing.T, m *e2e.Minikube, e *e2e.Extension) { return testDiscovery })
}

func TestWithMinikubeSelfSignedCertificateMountedCA(t *testing.T) {
	withSelfSignedGrafana(t, "accepts self-signed certificate with mounted CA",
		[]string{
			"--set", "extraEnv[0].name=SSL_CERT_DIR",
			"--set", "extraEnv[0].value=/etc/ssl/extra-certs:/etc/ssl/certs",
			"--set", "extraVolumeMounts[0].name=extra-certs",
			"--set", "extraVolumeMounts[0].mountPath=/etc/ssl/extra-certs",
			"--set", "extraVolumeMounts[0].readOnly=true",
			"--set", "extraVolumes[0].name=extra-certs",
			"--set", "extraVolumes[0].configMap.name=" + selfSignedCaConfigMap,
		},
		func(*mockServer) func(t *testing.T, m *e2e.Minikube, e *e2e.Extension) { return testDiscovery })
}

// withSelfSignedGrafana starts a mock Grafana with a fresh self-signed certificate, deploys the extension with
// the given Helm args into a new cluster that has the CA as a ConfigMap, and runs the test built by newTest.
func withSelfSignedGrafana(t *testing.T, name string, args []string, newTest func(server *mockServer) func(t *testing.T, m *e2e.Minikube, e *e2e.Extension)) {
	cert, caFile := generateSelfSignedCert(t)
	server := createMockGrafanaServerWithTLS(&cert)
	defer server.http.Close()
	split := strings.SplitAfter(server.http.URL, ":")
	port := split[len(split)-1]

	extlogging.InitZeroLog()

	installCaConfigMap := func(m *e2e.Minikube) error {
		return m.CreateConfigMap("default", selfSignedCaConfigMap, caFile)
	}

	extFactory := e2e.HelmExtensionFactory{
		Name: "extension-grafana",
		Port: 8083,
		ExtraArgs: func(m *e2e.Minikube) []string {
			return append([]string{
				"--set", fmt.Sprintf("grafana.apiBaseUrl=https://host.minikube.internal:%s", port),
				"--set", "grafana.serviceToken=service-token-123",
				"--set", "logging.level=trace",
			}, args...)
		},
	}
	e2e.WithMinikube(t, e2e.DefaultMinikubeOpts().AfterStart(installCaConfigMap), &extFactory, []e2e.WithMinikubeTestCase{
		{Name: name, Test: newTest(server)},
	})
}

// testNoAlertRulesDiscovered asserts the extension reached the mock but aborted the TLS handshake, and so
// discovered nothing. With every source failing, discovery answers with an error naming the certificate; the
// handshake errors on the mock prove the certificate was rejected. Targets are refreshed on startup, so the
// window covers the first refresh.
func testNoAlertRulesDiscovered(server *mockServer) func(t *testing.T, m *e2e.Minikube, e *e2e.Extension) {
	return func(t *testing.T, _ *e2e.Minikube, e *e2e.Extension) {
		responded := false
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
			targets, err := e.DiscoverTargets("com.steadybit.extension_grafana.alert-rule")
			if err != nil {
				if strings.Contains(err.Error(), "certificate") {
					responded = true
				}
				continue
			}
			responded = true
			require.Empty(t, targets, "no alert rule must be discovered from a server with an untrusted certificate")
		}
		assert.True(t, responded, "discovery never answered")
		assert.Positive(t, server.tlsHandshakeErrors.Load(), "the extension must have reached the mock and rejected its certificate")
	}
}

// generateSelfSignedCert returns a certificate valid for host.minikube.internal, and the path of its PEM file
// to mount as CA.
func generateSelfSignedCert(t *testing.T) (tls.Certificate, string) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: "host.minikube.internal"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"host.minikube.internal", "localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	require.NoError(t, err)

	caFile := filepath.Join(t.TempDir(), "self-signed-ca.crt")
	require.NoError(t, os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600))
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, caFile
}
