// The receipts of the public logs, checked in the browser.
//
// A certificate from a public authority carries signed receipts from the
// Certificate Transparency logs it was written in (RFC 6962). This reads
// them and checks each signature against the key of its log, the way
// Stellar does on its server (sct.go), from the certificate this browser
// received and the one above it. A certificate that a proxy or somebody in
// the way made for the occasion has no receipt that verifies.
//
// Nothing is asked of anybody: the keys of the logs are in ctlogs.json.
(function (root) {
  "use strict";

  // One piece of DER: its tag, where it starts, and where its content is.
  function piece(der, at) {
    var tag = der[at], length = der[at + 1], from = at + 2;
    if (length & 0x80) {
      var count = length & 0x7f;
      length = 0;
      for (var i = 0; i < count; i++) length = length * 256 + der[from++];
    }
    if (tag === undefined || from + length > der.length) throw new Error("not DER");
    return { tag: tag, start: at, from: from, to: from + length };
  }
  function pieces(der, parent) {
    var out = [];
    for (var at = parent.from; at < parent.to;) {
      var p = piece(der, at);
      out.push(p);
      at = p.to;
    }
    return out;
  }
  function join(parts) {
    var size = 0;
    parts.forEach(function (p) { size += p.length; });
    var out = new Uint8Array(size), at = 0;
    parts.forEach(function (p) { out.set(p, at); at += p.length; });
    return out;
  }
  function wrap(tag, content) {
    var head = [tag];
    if (content.length < 0x80) head.push(content.length);
    else {
      var bytes = [];
      for (var n = content.length; n > 0; n = Math.floor(n / 256)) bytes.unshift(n % 256);
      head.push(0x80 | bytes.length);
      head = head.concat(bytes);
    }
    return join([Uint8Array.from(head), content]);
  }
  function same(a, b) {
    if (a.length !== b.length) return false;
    for (var i = 0; i < a.length; i++) if (a[i] !== b[i]) return false;
    return true;
  }
  function base64(bytes) {
    var s = "";
    for (var i = 0; i < bytes.length; i++) s += String.fromCharCode(bytes[i]);
    return btoa(s);
  }
  function unbase64(text) {
    var s = atob(text), out = new Uint8Array(s.length);
    for (var i = 0; i < s.length; i++) out[i] = s.charCodeAt(i);
    return out;
  }
  function uint(bytes, at, size) {
    var n = 0;
    for (var i = 0; i < size; i++) n = n * 256 + bytes[at + i];
    return n;
  }

  // Where a certificate carries its receipts: 1.3.6.1.4.1.11129.2.4.2.
  var sctList = [0x2b, 0x06, 0x01, 0x04, 0x01, 0xd6, 0x79, 0x02, 0x04, 0x02];

  // The body of a certificate (what its authority signed), taken apart.
  function body(der) {
    var tbs = pieces(der, piece(der, 0))[0];
    return { tbs: tbs, fields: pieces(der, tbs) };
  }

  // The receipts a certificate carries, as raw bytes, and what the logs
  // were shown before the certificate existed: its body without them.
  function carried(der) {
    var cert = body(der), receipts = [], parts = [];
    cert.fields.forEach(function (field) {
      if (field.tag !== 0xa3) { // the extensions are the field tagged [3]
        parts.push(der.subarray(field.start, field.to));
        return;
      }
      var kept = [];
      pieces(der, pieces(der, field)[0]).forEach(function (extension) {
        var inside = pieces(der, extension), id = inside[0], value = inside[inside.length - 1];
        if (!same(der.subarray(id.from, id.to), sctList)) {
          kept.push(der.subarray(extension.start, extension.to));
          return;
        }
        // An octet string in the extension's own, then the list: its
        // length on two bytes, and each receipt after its own length.
        var list = piece(der, value.from);
        for (var at = list.from + 2; at + 2 <= list.to;) {
          var size = uint(der, at, 2);
          if (at + 2 + size > list.to) break;
          receipts.push(der.subarray(at + 2, at + 2 + size));
          at += 2 + size;
        }
      });
      parts.push(wrap(0xa3, wrap(0x30, join(kept))));
    });
    return { receipts: receipts, precertificate: wrap(0x30, join(parts)) };
  }

  // The key of the authority above, as its certificate gives it.
  function keyOf(der) {
    var fields = body(der).fields, at = fields[0].tag === 0xa0 ? 6 : 5;
    return der.subarray(fields[at].start, fields[at].to);
  }

  // A signature as the logs write it, two numbers in DER, turned into the
  // two numbers side by side that the browser wants.
  function plain(signature) {
    var out = new Uint8Array(64);
    pieces(signature, piece(signature, 0)).forEach(function (number, i) {
      var bytes = signature.subarray(number.from, number.to);
      while (bytes.length > 32 && bytes[0] === 0) bytes = bytes.subarray(1);
      if (bytes.length > 32 || i > 1) throw new Error("not a P-256 signature");
      out.set(bytes, 32 * i + 32 - bytes.length);
    });
    return out;
  }

  // read returns one entry for each receipt in the certificate: the log
  // and who runs it, when the log says it received the certificate,
  // whether the log is a known one, and whether its signature holds.
  // issuer is the certificate above, without which nothing can be checked;
  // logs is the content of ctlogs.json.
  async function read(certificate, issuer, logs) {
    certificate = Uint8Array.from(certificate);
    var found = carried(certificate), out = [];
    var issuerHash = issuer ? new Uint8Array(await crypto.subtle.digest("SHA-256", keyOf(Uint8Array.from(issuer)))) : null;
    for (var i = 0; i < found.receipts.length; i++) {
      var raw = found.receipts[i];
      // version, log, time, extensions, then hash, algorithm, signature.
      if (raw.length < 47 || raw[0] !== 0) continue;
      var id = base64(raw.subarray(1, 33)), stamp = raw.subarray(33, 41);
      var extensionsEnd = 43 + uint(raw, 41, 2);
      if (extensionsEnd + 4 > raw.length) continue;
      var entry = { at: uint(raw, 33, 8), known: false, verified: false };
      out.push(entry);
      var log = logs.find(function (l) { return l.id === id; });
      if (!log) continue;
      entry.log = log.name;
      entry.operator = log.operator;
      entry.known = true;
      // Every log signs with SHA-256 (4) and ECDSA (3), on the curve P-256.
      if (!issuerHash || raw[extensionsEnd] !== 4 || raw[extensionsEnd + 1] !== 3) continue;
      try {
        var size = found.precertificate.length;
        var message = join([
          Uint8Array.from([0, 0]), stamp, Uint8Array.from([0, 1]), issuerHash,
          Uint8Array.from([size >> 16, (size >> 8) & 255, size & 255]), found.precertificate,
          raw.subarray(41, extensionsEnd),
        ]);
        var key = await crypto.subtle.importKey("spki", unbase64(log.key), { name: "ECDSA", namedCurve: "P-256" }, false, ["verify"]);
        entry.verified = await crypto.subtle.verify({ name: "ECDSA", hash: "SHA-256" }, key, plain(raw.subarray(extensionsEnd + 4)), message);
      } catch (e) {
        // A key or a signature that cannot be read verifies nothing.
      }
    }
    return out;
  }

  // sum says in one word what the receipts are worth, as the website does:
  // "ok" when at least one verifies and none fails, "none", "unknown" for
  // logs this version does not know, "blind" when the certificate above
  // was not there to check with, "bad" when one does not verify.
  function sum(receipts, blind) {
    var verified = 0, failed = 0;
    receipts.forEach(function (r) { if (r.verified) verified++; else if (r.known) failed++; });
    if (!receipts.length) return "none";
    if (failed) return blind ? "blind" : "bad";
    return verified ? "ok" : "unknown";
  }

  root.Receipts = { read: read, sum: sum };
})(typeof globalThis !== "undefined" ? globalThis : this);
