package stellar

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"sync"
	"time"
)

// A certificate authority that the browsers trust must write every
// certificate in public logs before issuing it, and each log answers with a
// signed receipt (a "signed certificate timestamp", RFC 6962) that the
// authority puts in the certificate. A receipt that verifies proves, with
// nothing but the certificate and the log's public key, that the
// certificate was made public and when.

// ctlogsJSON is the list of logs and their keys, written by tools/ctlogs.go.
//
//go:embed ctlogs.json
var ctlogsJSON []byte

type ctLog struct {
	name, operator string
	key            crypto.PublicKey
}

// ctLogs returns the known logs by their identifier, which is the SHA-256
// of their public key, and the day the list was taken.
var ctLogs = sync.OnceValues(func() (map[[32]byte]ctLog, time.Time) {
	var list struct {
		As   time.Time `json:"as_of"`
		Logs []struct {
			ID, Key, Name, Operator string
		} `json:"logs"`
	}
	logs := map[[32]byte]ctLog{}
	if err := json.Unmarshal(ctlogsJSON, &list); err != nil {
		return logs, time.Time{}
	}
	for _, l := range list.Logs {
		der, err := base64.StdEncoding.DecodeString(l.Key)
		if err != nil {
			continue
		}
		key, err := x509.ParsePKIXPublicKey(der)
		if err != nil {
			continue
		}
		logs[sha256.Sum256(der)] = ctLog{l.Name, l.Operator, key}
	}
	return logs, list.As
})

// LogsAsOf is the day the list of logs built into this program was taken.
// A receipt from a log opened since then cannot be checked.
func LogsAsOf() time.Time {
	_, as := ctLogs()
	return as
}

// Receipt is one log's word that it holds a certificate.
type Receipt struct {
	// Log and Operator name the log, e.g. "Google 'Argon2027h1'" run by
	// "Google". Both are empty when this program does not know the log.
	Log, Operator string
	// At is when the log says it received the certificate.
	At time.Time
	// Known reports whether the log is in the list built into this
	// program, and Verified whether its signature holds for this
	// certificate. A receipt that is known and not verified was not made
	// for this certificate, or could not be checked for want of the
	// issuer's certificate.
	Known, Verified bool
}

// sctList is where a certificate carries its receipts.
var sctList = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 11129, 2, 4, 2}

// Receipts reads the receipts a certificate carries and checks each one.
// The issuer's certificate is needed, because a log signs the name of the
// issuer's key along with the certificate; with a nil issuer the receipts
// are read and none verifies. delivered are receipts the server gave during
// the handshake instead (tls.ConnectionState.SignedCertificateTimestamps).
func Receipts(cert, issuer *x509.Certificate, delivered [][]byte) []Receipt {
	var out []Receipt
	for _, ext := range cert.Extensions {
		if !ext.Id.Equal(sctList) {
			continue
		}
		var list []byte
		if _, err := asn1.Unmarshal(ext.Value, &list); err != nil || len(list) < 2 {
			break
		}
		list = list[2:] // the length of the whole list, already known
		precert := precertificate(cert)
		for len(list) >= 2 {
			n := int(binary.BigEndian.Uint16(list))
			if len(list) < 2+n {
				break
			}
			if r, ok := receipt(list[2:2+n], func(prefix, extensions []byte) []byte {
				if issuer == nil || precert == nil {
					return nil
				}
				hash := sha256.Sum256(issuer.RawSubjectPublicKeyInfo)
				return signed(prefix, 1, append(hash[:], long(precert)...), extensions)
			}); ok {
				out = append(out, r)
			}
			list = list[2+n:]
		}
	}
	for _, raw := range delivered {
		if r, ok := receipt(raw, func(prefix, extensions []byte) []byte {
			return signed(prefix, 0, long(cert.Raw), extensions)
		}); ok {
			out = append(out, r)
		}
	}
	return out
}

// receipt reads one receipt and checks its signature over what sign builds
// from the receipt's own first fields and extensions.
func receipt(raw []byte, sign func(prefix, extensions []byte) []byte) (Receipt, bool) {
	// version, log identifier, timestamp, extensions, then the signature:
	// hash, algorithm, and the signature itself.
	if len(raw) < 1+32+8+2 || raw[0] != 0 {
		return Receipt{}, false
	}
	id := [32]byte(raw[1:33])
	millis := binary.BigEndian.Uint64(raw[33:41])
	rest := raw[41:]
	n := int(binary.BigEndian.Uint16(rest))
	if len(rest) < 2+n+4 {
		return Receipt{}, false
	}
	extensions, rest := rest[2:2+n], rest[2+n:]
	hashAlg, sigAlg := rest[0], rest[1]
	n = int(binary.BigEndian.Uint16(rest[2:]))
	if len(rest) != 4+n {
		return Receipt{}, false
	}
	signature := rest[4:]

	r := Receipt{At: time.UnixMilli(int64(millis)).UTC()}
	logs, _ := ctLogs()
	log, ok := logs[id]
	if !ok {
		return r, true
	}
	r.Log, r.Operator, r.Known = log.name, log.operator, true
	// Every log signs with SHA-256 (4), and ECDSA (3) or RSA (1).
	message := sign(append([]byte{0, 0}, raw[33:41]...), extensions)
	if message == nil || hashAlg != 4 {
		return r, true
	}
	digest := sha256.Sum256(message)
	switch key := log.key.(type) {
	case *ecdsa.PublicKey:
		r.Verified = sigAlg == 3 && ecdsa.VerifyASN1(key, digest[:], signature)
	case *rsa.PublicKey:
		r.Verified = sigAlg == 1 && rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) == nil
	}
	return r, true
}

// signed is what a log signs: the version and the kind of signature, the
// timestamp, the kind of entry, the entry, and the receipt's extensions.
func signed(prefix []byte, entry uint16, body, extensions []byte) []byte {
	out := append([]byte{}, prefix...)
	out = binary.BigEndian.AppendUint16(out, entry)
	out = append(out, body...)
	out = binary.BigEndian.AppendUint16(out, uint16(len(extensions)))
	return append(out, extensions...)
}

// long prefixes data with its length on three bytes.
func long(data []byte) []byte {
	return append([]byte{byte(len(data) >> 16), byte(len(data) >> 8), byte(len(data))}, data...)
}

// precertificate returns what the logs were shown before the certificate
// existed: its body without the receipts, which could not be in it yet. It
// returns nil when the body cannot be taken apart.
func precertificate(cert *x509.Certificate) []byte {
	var fields []asn1.RawValue
	if rest, err := asn1.Unmarshal(cert.RawTBSCertificate, &fields); err != nil || len(rest) != 0 {
		return nil
	}
	var body []byte
	for _, field := range fields {
		// The extensions are the field tagged [3].
		if field.Class != asn1.ClassContextSpecific || field.Tag != 3 {
			body = append(body, field.FullBytes...)
			continue
		}
		var extensions []asn1.RawValue
		if rest, err := asn1.Unmarshal(field.Bytes, &extensions); err != nil || len(rest) != 0 {
			return nil
		}
		var kept []byte
		for _, ext := range extensions {
			var id asn1.ObjectIdentifier
			if _, err := asn1.Unmarshal(ext.Bytes, &id); err != nil {
				return nil
			}
			if !id.Equal(sctList) {
				kept = append(kept, ext.FullBytes...)
			}
		}
		list, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: kept})
		if err != nil {
			return nil
		}
		tagged, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 3, IsCompound: true, Bytes: list})
		if err != nil {
			return nil
		}
		body = append(body, tagged...)
	}
	out, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: body})
	if err != nil {
		return nil
	}
	return out
}
