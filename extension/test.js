// Checks this port against the reference skies of the repository:
//   node extension/test.js            (from the root of the repository)
// It exits with an error if a single sky differs from testdata/v1.json.
"use strict";

var fs = require("fs"), path = require("path");
require("./stellar.js");

var vectors = JSON.parse(fs.readFileSync(path.join(__dirname, "..", "testdata", "v1.json"), "utf8"));
var failed = 0;
vectors.forEach(function (v) {
  var digest = Uint8Array.from(Buffer.from(v.digest, "hex"));
  var got = globalThis.Stellar.sky(digest);
  var same = got.name === v.name &&
    JSON.stringify(got.stars.map(function (s) { return [s.x, s.y, s.magnitude, s.class]; })) === JSON.stringify(v.stars) &&
    JSON.stringify(got.edges) === JSON.stringify(v.edges) &&
    JSON.stringify(got.field.map(function (s) { return [s.x, s.y, s.brightness]; })) === JSON.stringify(v.field);
  if (!same) {
    failed++;
    console.error("✗ the digest " + v.digest + " is not drawn as Stellar draws it: " + got.name + ", want " + v.name);
  }
});
if (failed) process.exit(1);
console.log("✓ " + vectors.length + " reference skies, drawn as Stellar draws them");

// The receipts of the public logs: testdata/receipts-v1.json holds
// certificates, receipts and the log that signed them, made once for the
// tests. They must be read here as the Go package reads them.
require("./receipts.js");
(async function () {
  var fixture = JSON.parse(fs.readFileSync(path.join(__dirname, "..", "testdata", "receipts-v1.json"), "utf8"));
  var der = function (text) { return Uint8Array.from(Buffer.from(text, "base64")); };
  var wrong = 0;
  for (var c of fixture.cases) {
    var got = await globalThis.Receipts.read(der(c.certificate), der(fixture.issuer), [fixture.log]);
    var read = JSON.stringify(got.map(function (r) { return { known: r.known, verified: r.verified }; }));
    if (read !== JSON.stringify(c.want) || got.some(function (r) { return r.at !== fixture.at; })) {
      wrong++;
      console.error("✗ " + c.name + ": read as " + read + ", want " + JSON.stringify(c.want));
    }
  }
  // Without the certificate above, a receipt is read and does not verify.
  var alone = await globalThis.Receipts.read(der(fixture.cases[0].certificate), null, [fixture.log]);
  if (alone.length !== 2 || alone[0].verified || globalThis.Receipts.sum(alone, true) !== "blind") {
    wrong++;
    console.error("✗ without the certificate above, a receipt is not said to be unchecked");
  }
  var sums = [globalThis.Receipts.sum(await globalThis.Receipts.read(der(fixture.cases[0].certificate), der(fixture.issuer), [fixture.log]), false),
    globalThis.Receipts.sum(await globalThis.Receipts.read(der(fixture.cases[1].certificate), der(fixture.issuer), [fixture.log]), false),
    globalThis.Receipts.sum([], false)].join(" ");
  if (sums !== "ok bad none") {
    wrong++;
    console.error("✗ the receipts are summed up as " + sums + ", want ok bad none");
  }
  // The list the extension ships is the one the program builds in.
  if (fs.readFileSync(path.join(__dirname, "ctlogs.json"), "utf8") !== fs.readFileSync(path.join(__dirname, "..", "ctlogs.json"), "utf8")) {
    wrong++;
    console.error("✗ extension/ctlogs.json is not ctlogs.json: run make ctlogs");
  }
  if (wrong) process.exit(1);
  console.log("✓ " + fixture.cases.length + " certificates, their receipts read as Stellar reads them");
})();
