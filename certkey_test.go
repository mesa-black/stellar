package stellar

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"math/big"
	"testing"
	"time"
)

// The key of a certificate is named, and a post-quantum one is told from
// a classical one. No authority issues a post-quantum certificate to
// borrow, so the test builds one: an ordinary certificate whose key is
// replaced by one under the ML-DSA-65 identifier.
func TestCertificateKey(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "example.com"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if name, quantum := CertificateKey(der); name != "ECDSA P-256" || quantum {
		t.Errorf("a classical certificate is read as %q, post-quantum %v", name, quantum)
	}
	if name, quantum := CertificateKey([]byte("not a certificate")); name != "" || quantum {
		t.Errorf("nonsense is read as %q, post-quantum %v", name, quantum)
	}

	var cert struct {
		TBS       asn1.RawValue
		Algorithm asn1.RawValue
		Signature asn1.BitString
	}
	if _, err := asn1.Unmarshal(der, &cert); err != nil {
		t.Fatal(err)
	}
	var fields []asn1.RawValue
	if _, err := asn1.Unmarshal(cert.TBS.FullBytes, &fields); err != nil {
		t.Fatal(err)
	}
	// version, serial, signature, issuer, validity, subject, then the key.
	spki, err := asn1.Marshal(struct {
		Algorithm pkix.AlgorithmIdentifier
		Key       asn1.BitString
	}{pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, 18}}, asn1.BitString{Bytes: make([]byte, 1952), BitLength: 1952 * 8}})
	if err != nil {
		t.Fatal(err)
	}
	fields[6] = asn1.RawValue{FullBytes: spki}
	tbs, err := asn1.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	cert.TBS = asn1.RawValue{FullBytes: tbs}
	quantumDER, err := asn1.Marshal(cert)
	if err != nil {
		t.Fatal(err)
	}
	if name, quantum := CertificateKey(quantumDER); name != "ML-DSA-65" || !quantum {
		t.Errorf("a post-quantum certificate is read as %q, post-quantum %v", name, quantum)
	}
}
