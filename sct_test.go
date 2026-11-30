package stellar

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"
)

// The list built into the program is read whole, and each log is filed
// under the digest of its own key.
func TestLogList(t *testing.T) {
	logs, as := ctLogs()
	if len(logs) < 20 || as.IsZero() {
		t.Fatalf("%d logs as of %s", len(logs), as)
	}
	for _, log := range logs {
		if log.name == "" || log.operator == "" || log.key == nil {
			t.Errorf("a log is incomplete: %+v", log)
		}
	}
}

// A receipt is checked as a log makes it: over the certificate as it was
// before the receipts were put in, and the digest of the issuer's key. The
// test plays the authority and the log, since no real log signs for it.
func TestReceipts(t *testing.T) {
	logKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	logDER, err := x509.MarshalPKIXPublicKey(&logKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	id := sha256.Sum256(logDER)
	logs, _ := ctLogs()
	logs[id] = ctLog{"Test Log", "Test", &logKey.PublicKey}
	defer delete(logs, id)

	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}, NotBefore: time.Unix(1700000000, 0), NotAfter: time.Unix(1900000000, 0), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := x509.ParseCertificate(caDER)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	leaf := func(extra ...pkix.Extension) *x509.Certificate {
		tmpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "example.com"}, DNSNames: []string{"example.com"}, NotBefore: time.Unix(1700000000, 0), NotAfter: time.Unix(1800000000, 0), ExtraExtensions: extra}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return cert
	}

	// What the log is shown, then its receipt, then the certificate that
	// carries it.
	at := time.Date(2026, 11, 20, 8, 52, 0, 0, time.UTC)
	stamp := binary.BigEndian.AppendUint64(nil, uint64(at.UnixMilli()))
	issuerHash := sha256.Sum256(ca.RawSubjectPublicKeyInfo)
	message := signed(append([]byte{0, 0}, stamp...), 1, append(issuerHash[:], long(leaf().RawTBSCertificate)...), nil)
	digest := sha256.Sum256(message)
	signature, err := ecdsa.SignASN1(rand.Reader, logKey, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	sct := func(log [32]byte) []byte {
		out := append([]byte{0}, log[:]...)
		out = append(out, stamp...)
		out = append(out, 0, 0, 4, 3)
		out = binary.BigEndian.AppendUint16(out, uint16(len(signature)))
		return append(out, signature...)
	}
	carry := func(scts ...[]byte) pkix.Extension {
		var list []byte
		for _, s := range scts {
			list = append(binary.BigEndian.AppendUint16(list, uint16(len(s))), s...)
		}
		value, err := asn1.Marshal(append(binary.BigEndian.AppendUint16(nil, uint16(len(list))), list...))
		if err != nil {
			t.Fatal(err)
		}
		return pkix.Extension{Id: sctList, Value: value}
	}

	stranger := sha256.Sum256([]byte("a log nobody knows"))
	cert := leaf(carry(sct(id), sct(stranger)))
	got := Receipts(cert, ca, nil)
	if len(got) != 2 {
		t.Fatalf("%d receipts read, want 2", len(got))
	}
	if r := got[0]; !r.Known || !r.Verified || r.Log != "Test Log" || r.Operator != "Test" || !r.At.Equal(at) {
		t.Errorf("the receipt of a known log is read as %+v", r)
	}
	if r := got[1]; r.Known || r.Verified || !r.At.Equal(at) {
		t.Errorf("the receipt of an unknown log is read as %+v", r)
	}
	// Without the issuer nothing can be checked, and with another issuer
	// or another certificate the same receipt does not hold.
	if r := Receipts(cert, nil, nil)[0]; !r.Known || r.Verified {
		t.Errorf("without the issuer the receipt is read as %+v", r)
	}
	if r := Receipts(cert, cert, nil)[0]; r.Verified {
		t.Error("a receipt verifies under the wrong issuer")
	}
	other := &x509.Certificate{SerialNumber: big.NewInt(3), Subject: pkix.Name{CommonName: "example.org"}, NotBefore: time.Unix(1700000000, 0), NotAfter: time.Unix(1800000000, 0), ExtraExtensions: []pkix.Extension{carry(sct(id))}}
	otherDER, err := x509.CreateCertificate(rand.Reader, other, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	moved, _ := x509.ParseCertificate(otherDER)
	if r := Receipts(moved, ca, nil)[0]; !r.Known || r.Verified {
		t.Errorf("a receipt moved to another certificate is read as %+v", r)
	}
	if got := Receipts(leaf(), ca, nil); len(got) != 0 {
		t.Errorf("a certificate without receipts gives %d", len(got))
	}
	// Nonsense where the receipts should be is read as nothing, quietly.
	if got := Receipts(leaf(pkix.Extension{Id: sctList, Value: []byte{4, 3, 0, 9, 9}}), ca, nil); len(got) != 0 {
		t.Errorf("nonsense gives %d receipts", len(got))
	}
}

// testdata/receipts-v1.json holds certificates and receipts made once for
// the tests, with the log that signed them: this package and the Firefox
// extension (extension/test.js) must read them alike.
func TestReceiptsFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/receipts-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		At  int64
		Log struct {
			ID, Key, Name, Operator string
		}
		Issuer string
		Cases  []struct {
			Name, Certificate string
			Want              []struct{ Known, Verified bool }
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	der := func(text string) []byte {
		out, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	logDER := der(fixture.Log.Key)
	logKey, err := x509.ParsePKIXPublicKey(logDER)
	if err != nil {
		t.Fatal(err)
	}
	id := sha256.Sum256(logDER)
	logs, _ := ctLogs()
	logs[id] = ctLog{fixture.Log.Name, fixture.Log.Operator, logKey}
	defer delete(logs, id)
	issuer, err := x509.ParseCertificate(der(fixture.Issuer))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range fixture.Cases {
		cert, err := x509.ParseCertificate(der(c.Certificate))
		if err != nil {
			t.Fatal(err)
		}
		got := Receipts(cert, issuer, nil)
		if len(got) != len(c.Want) {
			t.Errorf("%s: %d receipts, want %d", c.Name, len(got), len(c.Want))
			continue
		}
		for i, r := range got {
			if r.Known != c.Want[i].Known || r.Verified != c.Want[i].Verified || r.At.UnixMilli() != fixture.At {
				t.Errorf("%s: receipt %d is read as %+v", c.Name, i, r)
			}
		}
	}
}

// The extension carries its own copy of the list of logs: the same one.
func TestExtensionLogList(t *testing.T) {
	copied, err := os.ReadFile("extension/ctlogs.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(copied) != string(ctlogsJSON) {
		t.Error("extension/ctlogs.json is not ctlogs.json: run make ctlogs")
	}
}
