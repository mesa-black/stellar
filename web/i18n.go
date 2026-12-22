package web

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
)

// The site speaks three languages. English governs: a key missing from
// another language falls back to it, and a test refuses a catalogue whose
// keys or placeholders differ from the English one.
var languages = []string{"en", "fr", "es"}

var languageNames = map[string]string{"en": "English", "fr": "Français", "es": "Español"}

// Sentences may carry markup (<strong>, <code>): they are constants of this
// file, never a visitor's words. What a visitor or a certificate supplies is
// passed as an argument and escaped (see view.T).
var messages = map[string]map[string]string{
	"en": {
		"meta.description":     "Every website key has a sky. Stellar draws a site's public key as a constellation you can recognise at a glance.",
		"tagline":              "Every key has its stargate.",
		"form.label":           "Website, or a <code>SHA256:</code> fingerprint",
		"form.submit":          "Show its sky",
		"result.remember":      "Remember the new sky",
		"result.forget":        "Forget this site",
		"fact.keyof":           "Key of",
		"fact.kind":            "Kind",
		"fact.fingerprint":     "Fingerprint",
		"fact.certificate":     "Certificate",
		"fact.connection":      "Connection",
		"fact.stardate":        "Stardate",
		"fact.logged":          "Public logs",
		"about.logged":         "Before it issues a certificate, an authority must write it in public registers. Each register hands back a signed receipt, which is put in the certificate. Stellar checks the signature of each receipt: when it holds, the certificate is public, and dated.",
		"logged.ok":            "Verified receipts: %s (%s), since %s",
		"logged.none":          "No receipt in this certificate: nothing shows it was made public",
		"logged.blind":         "Receipts are there, but the site did not send what is needed to check them",
		"logged.bad":           "Receipts that do not verify: %s of %s",
		"logged.unknown":       "Receipts from logs this version of Stellar does not know: %s",
		"logged.log.unknown":   "A log Stellar does not know",
		"logged.state.ok":      "signature verified, received on %s",
		"logged.state.bad":     "signature not verified, dated %s",
		"logged.state.unknown": "not checked, dated %s",
		"about.open":           "What is this: %s",
		"about.kind":           "What Stellar read. Most often a certificate: the identity card of a site. It holds a key, and the sky is drawn from that key.",
		"about.fingerprint":    "A short code that stands for the key. Same key, same code. Two different keys never share one. To compare two keys, compare this.",
		"about.certificate":    "Three things: the type of key, the date after which the certificate is no longer valid, and who issued it. When the site renews it, the key often changes, and the sky too.",
		"about.connection":     "How our server and the site encrypted their exchange. TLS is what puts the padlock in your browser; 1.3 is its latest version.",
		"about.stardate":       "The date of this reading, Star Trek style. %s: the year %s, %s%% of it already gone. Just a wink.",
		"about.key.ordinary":   "An ordinary key, as on every site: no authority issues keys that resist a quantum computer yet.",
		"about.key.quantum":    "A new kind of key, made to resist a quantum computer as well.",
		"cert.until":           ", valid until %s",
		"cert.issuer":          ", issued by %s",
		"conn.exchange":        ", key exchange %s",
		"kind.certificate":     "X.509 certificate",
		"kind.publickey":       "public key",
		"kind.fingerprint":     "fingerprint",
		"pq.yes":               "<strong>Post-quantum key exchange: yes.</strong> What travels to this site today stays secret even if it is recorded now and a quantum computer is pointed at it later.",
		"pq.no":                "<strong>Post-quantum key exchange: no.</strong> What travels to this site today can be recorded now and read later by a quantum computer.",
		"pq.key":               "The key drawn here is another matter: it is of today's ordinary kind, strong against the computers that exist, like every certificate issued today, and it only says who answers now.",
		"dane.yes":             "<strong>Announced by the owner: yes.</strong> The domain's DNS publishes this very key (a DANE record), so this sky is the one its owner says to expect.",
		"dane.other":           "<strong>Announced by the owner: another key.</strong> The domain's DNS publishes %s, and this key is not among them. Either the record is out of date, or someone else is answering.",
		"dane.signed":          "<strong>And the record is signed.</strong> The resolver this server asks checked the domain's DNSSEC signature; Stellar relies on it and does not check a second time.",
		"dane.trust":           "As far as the DNS can be trusted: the record is not signed (DNSSEC), or the resolver this server asks did not check it.",
		"dane.unread":          "This domain publishes DANE records of a form Stellar does not read.",
		"dane.owner.summary":   "For the owner: announce this sky",
		"dane.owner.text":      "A domain can say in its DNS which key to expect from it. This record announces the key drawn here; anyone, Stellar included, can then tell that this sky is the right one. It has to follow the key: publish the new one before the site changes its key.",
		"logs.title":           "In the public logs",
		"logs.offer":           "Every certificate issued for a name is written in public logs. Stellar can read them and draw the keys that hold a valid certificate for this site today. To do so it sends this site's name to Cert Spotter (SSLMate), the service that reads the logs.",
		"logs.ask":             "Look in the public logs",
		"logs.shown":           "The keys that hold a certificate valid today for this name, most recent first. More than one is ordinary around a renewal. A sky nobody recognises is a certificate somebody obtained for this name.",
		"logs.absent":          "The key this site showed is not among them.",
		"logs.current":         "shown now",
		"logs.span":            "%s to %s",
		"logs.source":          "Read through Cert Spotter (SSLMate), which answers with the certificates that have not expired: this is the present, not a history.",
		"logs.today":           "today",
		"logs.frieze":          "One line for each certificate, from the day it was issued to the day it expires; the vertical mark is today. The one in green is the one this site showed just now. It is often not the latest, and that is normal: a site obtains its certificates ahead of time, often two at once (one for each type of key), and keeps spares from other authorities. A large site also serves several at a time, depending on which of its servers answers.",
		"logs.key.classical":   "%s, ordinary key",
		"logs.key.quantum":     "%s, resists a quantum computer",
		"logs.quantum.none":    "All these keys are of today's ordinary kind: strong against the computers that exist, not against a quantum computer, a machine nobody has built yet. That is normal: every certificate issued today is so, and a site can do nothing about it. What protects what travels right now is the key exchange, told above: that one can already resist such a machine.",
		"logs.quantum.some":    "Keys among these that resist a quantum computer: %s of %s.",
		"logs.empty":           "The public logs hold no valid certificate for this name.",
		"logs.busy":            "The service that reads the logs accepts no more questions for now. Try again in an hour.",
		"logs.failed":          "The public logs could not be read just now.",
		"share.label":          "Share this sky",
		"share.button":         "Send on Threema",
		"embed.summary":        "Embed this sky",
		"embed.text":           "The image follows the key: if the site changes its key, the sky changes.",
		"self.caption":         "The sky of this very site: <strong>%s</strong>, the key %s answers with.",
		"self.label":           "The sky of %s",
		"about.what":           "A website proves who it is with a public key. Its fingerprint is 43 characters nobody reads. Stellar draws those characters as a constellation with a name, so a change is something you can see.",
		"about.names":          "The names are invented, and so are the drawings: none is a real constellation. The sky has only 88 of those, far too few for every key to have its own, and a name anybody could pick would prove nothing. So each name is built from the key itself, with a Latin sound, to be said aloud: \"on my side your site is %s; and on yours?\"",
		"about.step1":          "Stellar asks the site for its certificate and hashes the public key inside.",
		"about.step2":          "The hash decides every star: where it sits, how bright it is, what it joins.",
		"about.step3":          "Your browser remembers the sky. Come back later and it tells you whether it is still the same; if it has changed, the one it remembers shows faintly behind the new one. That is this browser's memory, not the site's history, which the public logs tell.",
		"about.which":          "A site name shows the sky of the key that site answers with. A document signed with other keys has another sky: to see that one, paste the <code>SHA256:</code> line the document prints.",
		"paste.summary":        "Or paste a public key",
		"paste.label":          "OpenSSH public key, PEM public key, PEM certificate, or SHA256 fingerprint",
		"footer.text":          "Stellar is a visual fingerprint, not a cipher. A sky is a quick way to notice a change; when it matters, compare the full fingerprint.",
		"footer.proofs":        "Each release and the 32 reference skies are timestamped in Bitcoin (OpenTimestamps): nobody, us included, can change them afterwards and keep the date. <a href=\"https://github.com/mesa-black/stellar/releases/latest\" rel=\"noopener noreferrer\" target=\"_blank\">See the proofs</a>.",
		"footer.design":        "Product design thought through with <a href=\"mailto:chauvin.remi@gmail.com\">Rémi Chauvin</a>.",
		"footer.etat":          "This site's availability over 90 days, measured from outside every five minutes and written in the <a href=\"https://registre.mesa.black/\" rel=\"noopener noreferrer\" target=\"_blank\">ledger</a>:",
		"footer.etat.alt":      "the strip of the last 90 days",
		"gate.label":           "Gate",
		"gate.origin":          "origin",
		"gate.arrival":         "Arrival: the sky above, that of the key.",
		"gate.text":            "Six signs name this key, in this order. They come from a catalogue of 64 signs shared by every site: they do not look like the sky above, they lead to it, as coordinates do. The seventh, under the chevron, is the sky of this site, which read the key. Same six signs in the same order: same key, as far as an aid can tell. The fingerprint decides.",
		"gate.text.alone":      "Six signs name this key, in this order. They come from a catalogue of 64 signs shared by every site: they do not look like the sky above, they lead to it, as coordinates do. Same six signs in the same order: same key, as far as an aid can tell. The fingerprint decides.",
		"download.label":       "Download the sky map",
		"chart.label":          "Map",
		"verify.label":         "The key you were given",
		"verify.summary":       "Check a key you were given",
		"verify.why":           "Were you given the key of %s by another road, as a file, a line of text or a fingerprint? Paste it here. The site compares it, whole, with the key %s serves right now, and says whether they are the same. Its six signs light up one by one, green where this site has the same sign at that place. Only a public key: a private key is refused before it is read.",
		"verify.submit":        "Check this key",
		"verify.yes":           "<strong>Key confirmed.</strong> It is the key %s serves: the two fingerprints are the same, to the last bit.",
		"verify.no":            "<strong>This is not the key %s serves.</strong> The two fingerprints differ, and %s of the six signs with them.",
		"verify.near":          "<strong>This is not the key %s serves.</strong> The six signs are the same and the fingerprints are not: signs carry 36 bits, a fingerprint 256. The fingerprint decides.",
		"verify.given":         "The key you gave: %s,",
		"verify.logs.offer":    "A difference is not always an interception: a large site may serve several keys. Every certificate a public authority issues is written in public logs, and Stellar can look for the key you gave there. To do so it sends this site's name to Cert Spotter (SSLMate).",
		"verify.logs.ask":      "Look for this key in the public logs",
		"verify.logs.yes":      "<strong>This key is in the public logs.</strong> An authority did issue a certificate, valid today, for this name with this key: this site most likely serves several keys, and yours is one of them.",
		"verify.logs.no":       "<strong>This key holds no valid certificate for this name in the public logs.</strong> The certificate of somebody intercepting a connection is never written there, nor is that of a company's inspecting proxy. Take this difference seriously. Two reservations: a certificate issued minutes ago may not be there yet, and Stellar reads only what Cert Spotter answers.",
		"verify.private":       "This is a private key. It was sent to this server, which neither read nor kept it; a private key that has left its machine should be replaced.",
		"verify.private.kept":  "This is a private key: it has not been sent. Stellar only reads public keys, and a private key should never be pasted anywhere.",
		"chart.download":       "Download this map",
		"chart.with.label":     "Place another site on this map",
		"chart.with.submit":    "Compare",
		"chart.with.far":       "<strong>%s</strong>, whose sky is %s, stands %s radius from here: the green point.",
		"chart.with.same":      "<strong>%s</strong> serves the same key: the two places are one.",
		"chart.arrival":        "arrival",
		"chart.text":           "The small points are the 64 signs of the catalogue: each has a fixed place on a sphere, the same for every key. The six signs of the gate are lit and numbered; taken two by two (1–2, 3–4, 5–6), they draw three lines. Three lines in space seldom cross: the point of arrival is the one nearest the three of them, and a dotted stroke ties it to the nearest point of each line. It stands in the middle of those three points. The point of origin stands outside the sphere: it is that of this site, found the same way from its own key, then pushed out in the same direction. Drag to turn the map.",
		"chart.text.alone":     "The small points are the 64 signs of the catalogue: each has a fixed place on a sphere, the same for every key. The six signs of the gate are lit and numbered; taken two by two (1–2, 3–4, 5–6), they draw three lines. Three lines in space seldom cross: the point of arrival is the one nearest the three of them, and a dotted stroke ties it to the nearest point of each line. It stands in the middle of those three points. Drag to turn the map.",
		"chart.celestial":      "Reading something on a sphere is also, on a far larger scale and far more seriously, the idea of <a href=\"https://arxiv.org/abs/2111.11392\" rel=\"noopener noreferrer\" target=\"_blank\">celestial holography</a>: physicists, Sabrina Pasterski among them, are trying to describe the whole of spacetime from the sphere of the sky seen at infinity, to reconcile gravity and quantum mechanics. Stellar does none of that: just a wink.",
		"sound.first":          "♪ Sound at the first click · cut",
		"sound.cut":            "♪ Cut the sound",
		"sound.back":           "♪ Sound back on",
		"error.host":           "Enter a public host name, such as example.com.",
		"error.private":        "That name does not lead to a public address.",
		"error.busy":           "Stellar is busy. Try again in a moment.",
		"error.unknown":        "No such host.",
		"error.cert":           "The host answered, but its certificate could not be verified: it is expired, self-signed, or issued for another name. Stellar only draws keys it can verify.",
		"error.timeout":        "The host took too long to answer on port 443.",
		"error.reach":          "Could not reach that host over TLS on port 443.",
		"error.key":            "That is not a public key Stellar can read.",
		"error.print":          "That is not a fingerprint Stellar can read: it takes SHA256: followed by 43 characters.",
		"seen.new":             "First time this browser sees this sky. It will remember it.",
		"seen.same":            "Same sky as on your earlier visits. First seen on {date}. If it changes one day, this one will show faintly behind the new one.",
		"seen.changed":         "This sky has changed. On {date} this site was {name}. A site gets a new sky when it replaces its key, which is routine at certificate renewal, and also when someone else answers in its place.",
		"seen.accepted":        "Remembered. {name} is now the sky this browser expects.",
		"seen.forgotten":       "Forgotten. This browser keeps nothing of this site any more.",
		"seen.ghost":           "Behind it, faint and shifted, the sky from before.",
		"share.host":           "Stellar · %s\n\nThe sky of its key is %s.\n",
		"share.key":            "Stellar · %s\n\n",
		"footer.legal":         "Legal notice and privacy",
		"legal.title":          "Legal notice and privacy",
		"legal.h.publisher":    "Publisher",
		"legal.publisher":      "BLACKMESA, a simplified joint-stock company (SAS) with a share capital of €1, registered in the French national business register (RNE) under SIREN number 982 207 466, whose registered office is at 9 rue des Colonnes, 75002 Paris, France. Intra-EU VAT number: FR60 982 207 466.",
		"legal.director":       "Publication director: Jérôme Nadaud, president. Contact: <a href=\"mailto:hello@mesa.black\">hello@mesa.black</a>, or by post at BlackMesa, 9 rue des Colonnes, 75002 Paris, France.",
		"legal.h.host":         "Host",
		"legal.host":           "OVH SAS (OVHcloud), 2 rue Kellermann, 59100 Roubaix, France. SIREN 424 761 419. The server is in France.",
		"legal.h.source":       "Source code",
		"legal.source":         "Stellar is public on <a href=\"https://github.com/mesa-black/stellar\" rel=\"noopener noreferrer\" target=\"_blank\">github.com/mesa-black/stellar</a>, under the MIT licence.",
		"legal.h.server":       "What the server keeps",
		"legal.server.log":     "No cookie, no audience measurement, no script or font from elsewhere. Your browser does keep what it needs to compare skies, told below. The server's entry point (Traefik) logs the requests of BlackMesa's other sites, one line each and never the IP; for Stellar it writes nothing at all: neither the address of the page asked for, nor <strong>your IP address</strong>, nor anything else.",
		"legal.server.host":    "So the name of the site you look up, although it is part of the page's address (<code>?host=…</code>), is kept nowhere. Neither is the fingerprint of a key checked through a link, such as the one the browser extension opens.",
		"legal.server.memory":  "To draw a sky, our server connects to the site you name and asks the DNS about it: that site sees our server, not you. What it read stays in the server's memory, five minutes for a key and four hours for what the public logs said, so as not to ask twice; nothing is written to disk. A key you paste is read to draw its sky, and not kept.",
		"legal.h.browser":      "What your browser keeps",
		"legal.browser":        "For each site you look up, your browser keeps the name, the fingerprint and the drawing of the sky it showed, and the days you first and last saw it: that is how it tells you, next time, whether the sky has changed.",
		"legal.browser.sound":  "It also keeps whether you cut the music, a choice you made, and, while the tab stays open, where the music had got to.",
		"legal.browser.erase":  "All this stays in your browser, in its storage for this site, and is never sent to us.",
		"legal.browser.law":    "That storage is not a cookie, but the law treats it as one: without your consent, it is allowed only when it is strictly necessary to the service you ask for or keeps a choice you made (ePrivacy directive, article 5(3); in France, article 82 of the loi Informatique et Libertés). That is the case here: without it, Stellar could not tell you whether a sky has changed. Hence no banner asking for your consent.",
		"legal.browser.forget": "<em>Forget this site</em>, under a result, erases what your browser keeps for that site; <em>Forget everything</em>, below, erases all of it, as clearing this site's data does.",
		"legal.forget":         "Forget everything",
		"legal.forgotten":      "Done: this browser keeps nothing of Stellar any more.",
		"legal.h.third":        "Who receives what",
		"legal.third.ovh":      "<strong>OVH SAS</strong> (France), the host: the connections to the site. Always.",
		"legal.third.gandi":    "<strong>Gandi</strong> (France), domain names and DNS: the DNS questions about our names, asked by your resolver. Always.",
		"legal.third.github":   "<strong>GitHub</strong> (United States), source code and reports of flaws: what you publish there. If you go there.",
		"legal.third.archive":  "<strong>Internet Archive</strong> (United States), the music: your IP address, not the page you are on. When the music plays: from your first click or key press on the site, unless you cut it with the ♪ button, which your browser then remembers.",
		"legal.third.logs":     "<strong>SSLMate, Cert Spotter</strong> (United States), the public certificate logs: the name of the site looked up, sent by our server, not your IP address. Its answer is kept four hours, during which the name is not sent again. Only if you ask for it.",
		"legal.third.threema":  "<strong>Threema</strong> (Switzerland), sharing a sky: the message the button prepares, carried in the link. Only if you click it.",
		"legal.third.ots":      "<strong>OpenTimestamps calendars</strong>, anchoring in Bitcoin: a digest of the files of each release, nothing about you. At each release.",
		"legal.third.none":     "None of them receives a cookie, an identifier or a profile of you: there are none.",
		"legal.h.extension":    "The browser extension",
		"legal.extension":      "The Firefox extension collects nothing by itself. It keeps in your browser the name and the fingerprint of the sky each site showed last time. It sends something only when you press “Compare with what the server sees”: the name of the site in the tab and the fingerprint of its key, to this site, which then treats them as above. <a href=\"https://github.com/mesa-black/stellar/blob/main/extension/LISTING.md#privacy-policy\" rel=\"noopener noreferrer\" target=\"_blank\">Its privacy policy</a> says it in full.",
		"legal.h.rights":       "Your rights",
		"legal.rights":         "Stellar keeps nothing that leads back to you. For any question about personal data, write to <a href=\"mailto:hello@mesa.black\">hello@mesa.black</a>, or by post to BlackMesa, 9 rue des Colonnes, 75002 Paris, France. You can also lodge a complaint with the CNIL, the French data protection authority.",
		"legal.h.security":     "Security",
		"legal.security":       "To report a flaw: <a href=\"/.well-known/security.txt\"><code>/.well-known/security.txt</code></a>, in the format of RFC 9116, leads to the private report on GitHub.",
		"legal.audit":          "The cryptographic inventory of the site, signed and timestamped by Sablier, is <a href=\"%s\">published here</a>.",
	},
	"fr": {
		"meta.description":     "Chaque clé de site web a un ciel. Stellar dessine la clé publique d'un site sous la forme d'une constellation qu'on reconnaît d'un coup d'œil.",
		"tagline":              "À chaque clé sa porte des étoiles.",
		"form.label":           "Site web, ou empreinte <code>SHA256:</code>",
		"form.submit":          "Voir son ciel",
		"result.remember":      "Retenir le nouveau ciel",
		"result.forget":        "Oublier ce site",
		"fact.keyof":           "Clé de",
		"fact.kind":            "Nature",
		"fact.fingerprint":     "Empreinte",
		"fact.certificate":     "Certificat",
		"fact.connection":      "Connexion",
		"fact.stardate":        "Date stellaire",
		"fact.logged":          "Journaux publics",
		"about.logged":         "Avant de délivrer un certificat, une autorité doit l'inscrire dans des registres publics. Chaque registre lui remet un reçu signé, glissé dans le certificat. Stellar vérifie la signature de chaque reçu : si elle est bonne, le certificat est public, et daté.",
		"logged.ok":            "Reçus vérifiés : %s (%s), depuis le %s",
		"logged.none":          "Aucun reçu dans ce certificat : rien ne montre qu'il a été rendu public",
		"logged.blind":         "Des reçus sont là, mais le site n'a pas envoyé de quoi les vérifier",
		"logged.bad":           "Reçus qui ne se vérifient pas : %s sur %s",
		"logged.unknown":       "Reçus de journaux que cette version de Stellar ne connaît pas : %s",
		"logged.log.unknown":   "Un journal que Stellar ne connaît pas",
		"logged.state.ok":      "signature vérifiée, reçu le %s",
		"logged.state.bad":     "signature non vérifiée, daté du %s",
		"logged.state.unknown": "non contrôlé, daté du %s",
		"about.open":           "Qu'est-ce que c'est : %s",
		"about.kind":           "Ce que Stellar a lu. Le plus souvent un certificat : la carte d'identité d'un site. Elle contient une clé, et le ciel est dessiné à partir de cette clé.",
		"about.fingerprint":    "Un code court qui désigne la clé. Même clé, même code. Deux clés différentes n'ont jamais le même. Pour comparer deux clés, c'est lui qu'on compare.",
		"about.certificate":    "Trois informations : le type de clé, la date après laquelle le certificat n'est plus valable, et qui l'a délivré. Quand le site le renouvelle, la clé change souvent, et le ciel aussi.",
		"about.connection":     "Comment notre serveur et le site ont chiffré leur échange. TLS est ce qui affiche le cadenas dans votre navigateur ; 1.3 est sa version la plus récente.",
		"about.stardate":       "La date de cette lecture, façon Star Trek. %s : l'année %s, dont %s %% sont déjà passés. Juste un clin d'œil.",
		"about.key.ordinary":   "Clé ordinaire, comme sur tous les sites : aucune autorité ne délivre encore de clé qui résiste à un ordinateur quantique.",
		"about.key.quantum":    "Un nouveau type de clé, fait pour résister aussi à un ordinateur quantique.",
		"cert.until":           ", valide jusqu'au %s",
		"cert.issuer":          ", émis par %s",
		"conn.exchange":        ", échange de clés %s",
		"kind.certificate":     "certificat X.509",
		"kind.publickey":       "clé publique",
		"kind.fingerprint":     "empreinte",
		"pq.yes":               "<strong>Échange de clés post-quantique : oui.</strong> Ce qui circule vers ce site aujourd'hui reste secret, même enregistré maintenant et soumis plus tard à un ordinateur quantique.",
		"pq.no":                "<strong>Échange de clés post-quantique : non.</strong> Ce qui circule vers ce site aujourd'hui peut être enregistré maintenant et lu plus tard par un ordinateur quantique.",
		"pq.key":               "La clé dessinée ici est une autre affaire : elle est du type ordinaire d'aujourd'hui, solide face aux ordinateurs qui existent, comme dans tout certificat émis aujourd'hui, et dit seulement qui répond maintenant.",
		"dane.yes":             "<strong>Annoncé par le propriétaire\u00a0: oui.</strong> Le DNS du domaine publie cette clé même (un enregistrement DANE)\u00a0: ce ciel est celui que son propriétaire dit d'attendre.",
		"dane.other":           "<strong>Annoncé par le propriétaire\u00a0: une autre clé.</strong> Le DNS du domaine publie %s, et cette clé n'en fait pas partie. Soit l'enregistrement est périmé, soit quelqu'un d'autre répond.",
		"dane.signed":          "<strong>Et l'enregistrement est signé.</strong> Le résolveur que ce serveur interroge a vérifié la signature DNSSEC du domaine\u00a0; Stellar s'y fie et ne vérifie pas une seconde fois.",
		"dane.trust":           "Dans la mesure où le DNS est fiable\u00a0: l'enregistrement n'est pas signé (DNSSEC), ou le résolveur que ce serveur interroge ne l'a pas vérifié.",
		"dane.unread":          "Ce domaine publie des enregistrements DANE d'une forme que Stellar ne lit pas.",
		"dane.owner.summary":   "Pour le propriétaire\u00a0: annoncer ce ciel",
		"dane.owner.text":      "Un domaine peut dire dans son DNS quelle clé attendre de lui. Cet enregistrement annonce la clé dessinée ici\u00a0; chacun, Stellar compris, peut alors dire que ce ciel est le bon. Il doit suivre la clé\u00a0: publiez le nouveau avant que le site ne change de clé.",
		"logs.title":           "Dans les journaux publics",
		"logs.offer":           "Tout certificat émis pour un nom est inscrit dans des journaux publics. Stellar peut les lire et dessiner les clés qui détiennent aujourd'hui un certificat valide pour ce site. Pour cela, il envoie le nom de ce site à Cert Spotter (SSLMate), le service qui lit les journaux.",
		"logs.ask":             "Regarder dans les journaux publics",
		"logs.shown":           "Les clés qui détiennent un certificat valide aujourd'hui pour ce nom, de la plus récente à la plus ancienne. En voir plusieurs est courant autour d'un renouvellement. Un ciel que personne ne reconnaît, c'est un certificat que quelqu'un a obtenu pour ce nom.",
		"logs.absent":          "La clé que ce site a montrée n'en fait pas partie.",
		"logs.current":         "montrée maintenant",
		"logs.span":            "du %s au %s",
		"logs.source":          "Lu par l'intermédiaire de Cert Spotter (SSLMate), qui répond avec les certificats non expirés\u00a0: c'est le présent, pas un historique.",
		"logs.today":           "aujourd'hui",
		"logs.frieze":          "Un trait par certificat, du jour où il a été délivré au jour où il expire ; la marque verticale, c'est aujourd'hui. Le trait vert est celui que ce site vient de montrer. Ce n'est souvent pas le plus récent, et c'est normal : un site obtient ses certificats à l'avance, souvent deux à la fois (un par type de clé), et en garde en réserve chez d'autres autorités. Un grand site en sert aussi plusieurs en même temps, selon celui de ses serveurs qui répond.",
		"logs.key.classical":   "%s, clé ordinaire",
		"logs.key.quantum":     "%s, résiste à un ordinateur quantique",
		"logs.quantum.none":    "Toutes ces clés sont du type ordinaire d'aujourd'hui : solides face aux ordinateurs qui existent, pas face à un ordinateur quantique, une machine que personne n'a encore construite. C'est normal : tous les certificats délivrés aujourd'hui sont ainsi, et un site n'y peut rien. Ce qui protège dès maintenant ce qui circule, c'est l'échange de clés, dit plus haut : lui peut déjà résister à une telle machine.",
		"logs.quantum.some":    "Clés qui résistent à un ordinateur quantique parmi celles-ci : %s sur %s.",
		"logs.empty":           "Les journaux publics ne contiennent aucun certificat valide pour ce nom.",
		"logs.busy":            "Le service qui lit les journaux n'accepte plus de questions pour l'instant. Réessayez dans une heure.",
		"logs.failed":          "Les journaux publics n'ont pas pu être lus à l'instant.",
		"share.label":          "Partager ce ciel",
		"share.button":         "Envoyer sur Threema",
		"embed.summary":        "Intégrer ce ciel",
		"embed.text":           "L'image suit la clé : si le site change de clé, le ciel change.",
		"self.caption":         "Le ciel de ce site même : <strong>%s</strong>, la clé avec laquelle %s répond.",
		"self.label":           "Le ciel de %s",
		"about.what":           "Un site web prouve qui il est avec une clé publique. Son empreinte fait 43 caractères que personne ne lit. Stellar dessine ces caractères sous la forme d'une constellation qui porte un nom : un changement devient quelque chose qui se voit.",
		"about.names":          "Les noms sont inventés, les dessins aussi : aucun n'est une vraie constellation. Le ciel n'en compte que 88, bien trop peu pour que chaque clé ait la sienne, et un nom que n'importe qui pourrait choisir ne prouverait rien. Chaque nom est donc tiré de la clé elle-même, avec une sonorité latine, pour être dit à voix haute : « chez moi, votre site s'appelle %s ; et chez vous ? »",
		"about.step1":          "Stellar demande au site son certificat et calcule l'empreinte de la clé publique qu'il contient.",
		"about.step2":          "L'empreinte décide de chaque étoile : sa place, son éclat, ce à quoi elle se relie.",
		"about.step3":          "Votre navigateur retient le ciel. Revenez plus tard : il vous dira si c'est toujours le même et, s'il a changé, montrera en filigrane derrière le nouveau celui qu'il avait retenu. C'est la mémoire de ce navigateur, pas l'histoire du site, que racontent les journaux publics.",
		"about.which":          "Un nom de site montre le ciel de la clé avec laquelle ce site répond. Un document signé avec d'autres clés a un autre ciel : pour le voir, collez la ligne <code>SHA256:</code> que le document imprime.",
		"paste.summary":        "Ou coller une clé publique",
		"paste.label":          "Clé publique OpenSSH, clé publique PEM, certificat PEM ou empreinte SHA256",
		"footer.text":          "Stellar est une empreinte visuelle, pas un chiffrement. Un ciel est un moyen rapide de remarquer un changement ; quand l'enjeu est réel, comparez l'empreinte complète.",
		"footer.proofs":        "Chaque version et les 32 ciels de référence sont horodatés dans Bitcoin (OpenTimestamps) : personne, nous compris, ne peut les modifier après coup en gardant la date. <a href=\"https://github.com/mesa-black/stellar/releases/latest\" rel=\"noopener noreferrer\" target=\"_blank\">Voir les preuves</a>.",
		"footer.design":        "Design produit pensé avec <a href=\"mailto:chauvin.remi@gmail.com\">Rémi Chauvin</a>.",
		"footer.etat":          "Disponibilité de ce site sur 90 jours, mesurée de l'extérieur toutes les cinq minutes et inscrite au <a href=\"https://registre.mesa.black/\" rel=\"noopener noreferrer\" target=\"_blank\">registre</a> :",
		"footer.etat.alt":      "la bande des 90 derniers jours",
		"gate.label":           "Porte",
		"gate.origin":          "origine",
		"gate.arrival":         "Arrivée : le ciel ci-dessus, celui de la clé.",
		"gate.text":            "Six signes désignent cette clé, dans cet ordre. Ils viennent d'un catalogue de 64 signes commun à tous les sites : ils ne ressemblent pas au ciel ci-dessus, ils y mènent, comme des coordonnées. Le septième, sous le chevron, est le ciel de ce site, qui a lu la clé. Mêmes six signes dans le même ordre : même clé, pour autant qu'une aide puisse le dire. C'est l'empreinte qui tranche.",
		"gate.text.alone":      "Six signes désignent cette clé, dans cet ordre. Ils viennent d'un catalogue de 64 signes commun à tous les sites : ils ne ressemblent pas au ciel ci-dessus, ils y mènent, comme des coordonnées. Mêmes six signes dans le même ordre : même clé, pour autant qu'une aide puisse le dire. C'est l'empreinte qui tranche.",
		"download.label":       "Télécharger la carte du ciel",
		"chart.label":          "Carte",
		"verify.label":         "La clé qu'on vous a donnée",
		"verify.summary":       "Vérifier une clé qu'on vous a donnée",
		"verify.why":           "On vous a donné la clé de %s par un autre chemin, en fichier, en ligne de texte ou en empreinte ? Collez-la ici. Le site la compare, en entier, à la clé que %s sert en ce moment, et dit si c'est la même. Ses six signes s'allument un à un, en vert là où ce site porte le même signe à la même place. Une clé publique seulement : une clé privée est refusée avant d'être lue.",
		"verify.submit":        "Vérifier cette clé",
		"verify.yes":           "<strong>Clé validée.</strong> C'est bien la clé que sert %s : les deux empreintes sont identiques, au bit près.",
		"verify.no":            "<strong>Ce n'est pas la clé que sert %s.</strong> Les deux empreintes diffèrent, et %s des six signes avec elles.",
		"verify.near":          "<strong>Ce n'est pas la clé que sert %s.</strong> Les six signes sont les mêmes et les empreintes ne le sont pas : les signes portent 36 bits, une empreinte 256. C'est l'empreinte qui tranche.",
		"verify.given":         "La clé que vous avez donnée : %s,",
		"verify.logs.offer":    "Une différence n'est pas toujours une interception : un grand site peut servir plusieurs clés. Tout certificat émis par une autorité publique est inscrit dans des journaux publics, et Stellar peut y chercher la clé que vous avez donnée. Pour cela, il envoie le nom de ce site à Cert Spotter (SSLMate).",
		"verify.logs.ask":      "Chercher cette clé dans les journaux publics",
		"verify.logs.yes":      "<strong>Cette clé est dans les journaux publics.</strong> Une autorité a bien émis pour ce nom un certificat, valide aujourd'hui, avec cette clé : ce site sert très probablement plusieurs clés, et la vôtre est l'une d'elles.",
		"verify.logs.no":       "<strong>Cette clé n'a aucun certificat valide pour ce nom dans les journaux publics.</strong> Le certificat de quelqu'un qui intercepte une connexion n'y est jamais inscrit, celui du proxy d'inspection d'une entreprise non plus. Prenez cette différence au sérieux. Deux réserves : un certificat émis il y a quelques minutes peut ne pas y être encore, et Stellar ne lit que ce que Cert Spotter lui répond.",
		"verify.private":       "Ceci est une clé privée. Elle a été envoyée à ce serveur, qui ne l'a ni lue ni gardée ; une clé privée qui a quitté sa machine doit être remplacée.",
		"verify.private.kept":  "Ceci est une clé privée : elle n'a pas été envoyée. Stellar ne lit que des clés publiques, et une clé privée ne se colle nulle part.",
		"chart.download":       "Télécharger cette carte",
		"chart.with.label":     "Placer un autre site sur cette carte",
		"chart.with.submit":    "Comparer",
		"chart.with.far":       "<strong>%s</strong>, dont le ciel est %s, se trouve à %s rayon d'ici : le point vert.",
		"chart.with.same":      "<strong>%s</strong> sert la même clé : les deux points n'en font qu'un.",
		"chart.arrival":        "arrivée",
		"chart.text":           "Les petits points sont les 64 signes du catalogue : chacun a une place fixe sur une sphère, la même pour toutes les clés. Les six signes de la porte sont allumés et numérotés ; pris deux par deux (1–2, 3–4, 5–6), ils tracent trois lignes. Trois lignes dans l'espace ne se croisent presque jamais : le point d'arrivée est celui qui passe au plus près des trois, et un trait pointillé le relie au point le plus proche de chaque ligne. Il est au milieu de ces trois points. Le point d'origine est hors de la sphère : c'est celui de ce site, trouvé de la même façon à partir de sa propre clé, puis repoussé au-dehors dans la même direction. Faites glisser pour tourner la carte.",
		"chart.text.alone":     "Les petits points sont les 64 signes du catalogue : chacun a une place fixe sur une sphère, la même pour toutes les clés. Les six signes de la porte sont allumés et numérotés ; pris deux par deux (1–2, 3–4, 5–6), ils tracent trois lignes. Trois lignes dans l'espace ne se croisent presque jamais : le point d'arrivée est celui qui passe au plus près des trois, et un trait pointillé le relie au point le plus proche de chaque ligne. Il est au milieu de ces trois points. Faites glisser pour tourner la carte.",
		"chart.celestial":      "Lire quelque chose sur une sphère, c'est aussi, en bien plus grand et bien plus sérieusement, l'idée de l'<a href=\"https://arxiv.org/abs/2111.11392\" rel=\"noopener noreferrer\" target=\"_blank\">holographie céleste</a> : des physiciennes et physiciens, dont Sabrina Pasterski, cherchent à décrire tout l'espace-temps depuis la sphère du ciel vu à l'infini, pour réconcilier la gravitation et la mécanique quantique. Stellar n'en fait rien : juste un clin d'œil.",
		"sound.first":          "♪ Son au premier clic · couper",
		"sound.cut":            "♪ Couper le son",
		"sound.back":           "♪ Remettre le son",
		"error.host":           "Saisissez un nom de site public, par exemple example.com.",
		"error.private":        "Ce nom ne mène pas à une adresse publique.",
		"error.busy":           "Stellar est occupé. Réessayez dans un instant.",
		"error.unknown":        "Ce site n'existe pas.",
		"error.cert":           "Le site a répondu, mais son certificat n'a pas pu être vérifié : il est expiré, auto-signé ou émis pour un autre nom. Stellar ne dessine que les clés qu'il peut vérifier.",
		"error.timeout":        "Le site a mis trop de temps à répondre sur le port 443.",
		"error.reach":          "Impossible de joindre ce site en TLS sur le port 443.",
		"error.key":            "Ce n'est pas une clé publique que Stellar sait lire.",
		"error.print":          "Ce n'est pas une empreinte que Stellar sait lire : il faut SHA256: suivi de 43 caractères.",
		"seen.new":             "Première fois que ce navigateur voit ce ciel. Il le retiendra.",
		"seen.same":            "Même ciel que lors de vos visites précédentes. Vu pour la première fois le {date}. S'il change un jour, celui-ci restera en filigrane derrière le nouveau.",
		"seen.changed":         "Ce ciel a changé. Le {date}, ce site était {name}. Un site change de ciel quand il remplace sa clé, ce qui est courant au renouvellement du certificat, et aussi quand quelqu'un d'autre répond à sa place.",
		"seen.accepted":        "C'est noté. {name} est désormais le ciel que ce navigateur attend.",
		"seen.forgotten":       "Oublié. Ce navigateur ne garde plus rien de ce site.",
		"seen.ghost":           "Derrière lui, en filigrane et décalé, le ciel d'avant.",
		"share.host":           "Stellar · %s\n\nLe ciel de sa clé s'appelle %s.\n",
		"share.key":            "Stellar · %s\n\n",
		"footer.legal":         "Mentions légales et confidentialité",
		"legal.title":          "Mentions légales et confidentialité",
		"legal.h.publisher":    "Éditeur",
		"legal.publisher":      "BLACKMESA, société par actions simplifiée au capital de 1 €, immatriculée au Registre national des entreprises sous le numéro SIREN 982 207 466, dont le siège est au 9 rue des Colonnes, 75002 Paris. TVA intracommunautaire : FR60 982 207 466.",
		"legal.director":       "Directeur de la publication : Jérôme Nadaud, président. Contact : <a href=\"mailto:hello@mesa.black\">hello@mesa.black</a>, ou par courrier au 9 rue des Colonnes, 75002 Paris.",
		"legal.h.host":         "Hébergeur",
		"legal.host":           "OVH SAS (OVHcloud), 2 rue Kellermann, 59100 Roubaix, France. SIREN 424 761 419. Le serveur est en France.",
		"legal.h.source":       "Code source",
		"legal.source":         "Stellar est public sur <a href=\"https://github.com/mesa-black/stellar\" rel=\"noopener noreferrer\" target=\"_blank\">github.com/mesa-black/stellar</a>, sous licence MIT.",
		"legal.h.server":       "Ce que le serveur garde",
		"legal.server.log":     "Aucun cookie, aucune mesure d'audience, aucun script ni police venant d'ailleurs. Votre navigateur garde en revanche de quoi comparer les ciels, dit plus bas. Le point d'entrée du serveur (Traefik) journalise les requêtes des autres sites de BlackMesa, une ligne chacune et jamais l'IP ; pour Stellar, il n'écrit rien du tout : ni l'adresse de la page demandée, ni <strong>votre adresse IP</strong>, ni quoi que ce soit d'autre.",
		"legal.server.host":    "Le nom de site que vous cherchez, bien qu'il fasse partie de l'adresse de la page (<code>?host=…</code>), n'est donc gardé nulle part. L'empreinte d'une clé vérifiée par un lien, comme celui qu'ouvre l'extension du navigateur, non plus.",
		"legal.server.memory":  "Pour dessiner un ciel, notre serveur se connecte au site que vous nommez et interroge le DNS à son sujet : ce site voit notre serveur, pas vous. Ce qu'il a lu reste dans la mémoire du serveur, cinq minutes pour une clé et quatre heures pour ce qu'ont dit les journaux publics, pour ne pas demander deux fois ; rien n'est écrit sur disque. Une clé que vous collez est lue pour dessiner son ciel, et n'est pas gardée.",
		"legal.h.browser":      "Ce que garde votre navigateur",
		"legal.browser":        "Pour chaque site cherché, votre navigateur garde le nom, l'empreinte et le dessin du ciel qu'il montrait, et les jours où vous l'avez vu la première et la dernière fois : c'est ainsi qu'il vous dit, la fois suivante, si le ciel a changé.",
		"legal.browser.sound":  "Il garde aussi si vous avez coupé la musique, un choix que vous avez fait, et, tant que l'onglet reste ouvert, où elle en était.",
		"legal.browser.erase":  "Tout cela reste dans votre navigateur, dans son stockage pour ce site, et ne nous est jamais envoyé.",
		"legal.browser.law":    "Ce stockage n'est pas un cookie, mais la loi le traite comme tel : sans votre accord, il n'est permis que s'il est strictement nécessaire au service que vous demandez ou s'il garde un choix que vous avez fait (directive ePrivacy, article 5(3) ; en France, article 82 de la loi Informatique et Libertés). C'est le cas ici : sans lui, Stellar ne pourrait pas vous dire si un ciel a changé. D'où l'absence de bandeau vous demandant votre accord.",
		"legal.browser.forget": "<em>Oublier ce site</em>, sous un résultat, efface ce que votre navigateur garde pour ce site ; <em>Tout oublier</em>, ci-dessous, efface le tout, comme le fait l'effacement des données de ce site.",
		"legal.forget":         "Tout oublier",
		"legal.forgotten":      "C'est fait : ce navigateur ne garde plus rien de Stellar.",
		"legal.h.third":        "Qui reçoit quoi",
		"legal.third.ovh":      "<strong>OVH SAS</strong> (France), l'hébergement : les connexions au site. Toujours.",
		"legal.third.gandi":    "<strong>Gandi</strong> (France), noms de domaine et DNS : les questions DNS sur nos noms, posées par votre résolveur. Toujours.",
		"legal.third.github":   "<strong>GitHub</strong> (États-Unis), code source et signalement de failles : ce que vous y publiez. Si vous y allez.",
		"legal.third.archive":  "<strong>Internet Archive</strong> (États-Unis), la musique : votre adresse IP, pas la page où vous êtes. Quand la musique joue : dès votre premier clic ou votre première touche sur le site, sauf si vous la coupez avec le bouton ♪, ce que votre navigateur retient ensuite.",
		"legal.third.logs":     "<strong>SSLMate, Cert Spotter</strong> (États-Unis), les journaux publics des certificats : le nom de site cherché, envoyé par notre serveur, pas votre adresse IP. Sa réponse est gardée quatre heures, pendant lesquelles le nom n'est pas renvoyé. Seulement si vous le demandez.",
		"legal.third.threema":  "<strong>Threema</strong> (Suisse), le partage d'un ciel : le message que prépare le bouton, porté par le lien. Seulement si vous cliquez.",
		"legal.third.ots":      "<strong>Calendriers OpenTimestamps</strong>, ancrage dans Bitcoin : une empreinte des fichiers de chaque version, rien de vous. À chaque version.",
		"legal.third.none":     "Aucun de ces tiers ne reçoit de cookie, d'identifiant ou de profil de vous : il n'y en a pas.",
		"legal.h.extension":    "L'extension pour navigateur",
		"legal.extension":      "L'extension pour Firefox ne recueille rien d'elle-même. Elle garde dans votre navigateur le nom et l'empreinte du ciel que chaque site montrait la dernière fois. Elle n'envoie quelque chose que si vous appuyez sur « Comparer avec ce que voit le serveur » : le nom du site de l'onglet et l'empreinte de sa clé, à ce site, qui les traite alors comme ci-dessus. <a href=\"https://github.com/mesa-black/stellar/blob/main/extension/LISTING.md#privacy-policy\" rel=\"noopener noreferrer\" target=\"_blank\">Sa politique de confidentialité</a> (en anglais) le dit en entier.",
		"legal.h.rights":       "Vos droits",
		"legal.rights":         "Stellar ne garde rien qui ramène à vous. Pour toute question sur des données personnelles, écrivez à <a href=\"mailto:hello@mesa.black\">hello@mesa.black</a>, ou par courrier à BlackMesa, 9 rue des Colonnes, 75002 Paris. Vous pouvez aussi saisir la CNIL.",
		"legal.h.security":     "Sécurité",
		"legal.security":       "Pour signaler une faille : le fichier <a href=\"/.well-known/security.txt\"><code>/.well-known/security.txt</code></a>, au format de la RFC 9116, renvoie au signalement privé sur GitHub.",
		"legal.audit":          "L'inventaire cryptographique du site, signé et horodaté par Sablier, est <a href=\"%s\">publié ici</a>.",
	},
	"es": {
		"meta.description":     "Cada clave de un sitio web tiene un cielo. Stellar dibuja la clave pública de un sitio como una constelación que se reconoce de un vistazo.",
		"tagline":              "Cada clave tiene su stargate.",
		"form.label":           "Sitio web, o huella <code>SHA256:</code>",
		"form.submit":          "Ver su cielo",
		"result.remember":      "Recordar el nuevo cielo",
		"result.forget":        "Olvidar este sitio",
		"fact.keyof":           "Clave de",
		"fact.kind":            "Tipo",
		"fact.fingerprint":     "Huella",
		"fact.certificate":     "Certificado",
		"fact.connection":      "Conexión",
		"fact.stardate":        "Fecha estelar",
		"fact.logged":          "Registros públicos",
		"about.logged":         "Antes de emitir un certificado, una autoridad debe inscribirlo en registros públicos. Cada registro le entrega un recibo firmado, que se incluye en el certificado. Stellar comprueba la firma de cada recibo: si es buena, el certificado es público, y tiene fecha.",
		"logged.ok":            "Recibos verificados: %s (%s), desde el %s",
		"logged.none":          "Ningún recibo en este certificado: nada muestra que se haya hecho público",
		"logged.blind":         "Hay recibos, pero el sitio no ha enviado lo necesario para comprobarlos",
		"logged.bad":           "Recibos que no se verifican: %s de %s",
		"logged.unknown":       "Recibos de registros que esta versión de Stellar no conoce: %s",
		"logged.log.unknown":   "Un registro que Stellar no conoce",
		"logged.state.ok":      "firma verificada, recibido el %s",
		"logged.state.bad":     "firma no verificada, con fecha del %s",
		"logged.state.unknown": "no comprobado, con fecha del %s",
		"about.open":           "Qué es esto: %s",
		"about.kind":           "Lo que Stellar ha leído. Casi siempre un certificado: el documento de identidad de un sitio. Contiene una clave, y el cielo se dibuja a partir de esa clave.",
		"about.fingerprint":    "Un código corto que designa la clave. Misma clave, mismo código. Dos claves distintas nunca tienen el mismo. Para comparar dos claves, se compara este código.",
		"about.certificate":    "Tres datos: el tipo de clave, la fecha a partir de la cual el certificado deja de ser válido, y quién lo emitió. Cuando el sitio lo renueva, la clave suele cambiar, y el cielo también.",
		"about.connection":     "Cómo nuestro servidor y el sitio han cifrado su intercambio. TLS es lo que muestra el candado en su navegador; 1.3 es su versión más reciente.",
		"about.stardate":       "La fecha de esta lectura, al estilo Star Trek. %s: el año %s, del que ya ha pasado el %s %%. Solo un guiño.",
		"about.key.ordinary":   "Clave ordinaria, como en todos los sitios: ninguna autoridad emite todavía claves que resistan a un ordenador cuántico.",
		"about.key.quantum":    "Un nuevo tipo de clave, hecho para resistir también a un ordenador cuántico.",
		"cert.until":           ", válido hasta el %s",
		"cert.issuer":          ", emitido por %s",
		"conn.exchange":        ", intercambio de claves %s",
		"kind.certificate":     "certificado X.509",
		"kind.publickey":       "clave pública",
		"kind.fingerprint":     "huella",
		"pq.yes":               "<strong>Intercambio de claves poscuántico: sí.</strong> Lo que viaja hoy hacia este sitio sigue siendo secreto, aunque se grabe ahora y se someta más tarde a un ordenador cuántico.",
		"pq.no":                "<strong>Intercambio de claves poscuántico: no.</strong> Lo que viaja hoy hacia este sitio puede grabarse ahora y leerse más tarde con un ordenador cuántico.",
		"pq.key":               "La clave dibujada aquí es otro asunto: es del tipo ordinario de hoy, sólida frente a los ordenadores que existen, como en todo certificado emitido hoy, y solo dice quién responde ahora.",
		"dane.yes":             "<strong>Anunciado por el propietario: sí.</strong> El DNS del dominio publica esta misma clave (un registro DANE), así que este cielo es el que su propietario dice que hay que esperar.",
		"dane.other":           "<strong>Anunciado por el propietario: otra clave.</strong> El DNS del dominio publica %s, y esta clave no está entre ellas. O el registro está desactualizado, o responde otro.",
		"dane.signed":          "<strong>Y el registro está firmado.</strong> El resolutor que este servidor consulta ha verificado la firma DNSSEC del dominio; Stellar se fía de él y no la verifica una segunda vez.",
		"dane.trust":           "En la medida en que el DNS sea fiable: el registro no está firmado (DNSSEC), o el resolutor que este servidor consulta no lo ha verificado.",
		"dane.unread":          "Este dominio publica registros DANE de una forma que Stellar no lee.",
		"dane.owner.summary":   "Para el propietario: anunciar este cielo",
		"dane.owner.text":      "Un dominio puede decir en su DNS qué clave esperar de él. Este registro anuncia la clave dibujada aquí; cualquiera, Stellar incluido, puede entonces decir que este cielo es el correcto. Debe seguir a la clave: publique el nuevo antes de que el sitio cambie de clave.",
		"logs.title":           "En los registros públicos",
		"logs.offer":           "Todo certificado emitido para un nombre queda inscrito en registros públicos. Stellar puede leerlos y dibujar las claves que tienen hoy un certificado válido para este sitio. Para ello envía el nombre de este sitio a Cert Spotter (SSLMate), el servicio que lee los registros.",
		"logs.ask":             "Mirar en los registros públicos",
		"logs.shown":           "Las claves que tienen un certificado válido hoy para este nombre, de la más reciente a la más antigua. Ver varias es habitual cerca de una renovación. Un cielo que nadie reconoce es un certificado que alguien obtuvo para este nombre.",
		"logs.absent":          "La clave que este sitio mostró no está entre ellas.",
		"logs.current":         "mostrada ahora",
		"logs.span":            "del %s al %s",
		"logs.source":          "Leído a través de Cert Spotter (SSLMate), que responde con los certificados no caducados: es el presente, no un historial.",
		"logs.today":           "hoy",
		"logs.frieze":          "Una línea por certificado, desde el día en que se emitió hasta el día en que caduca; la marca vertical es hoy. La línea verde es el que este sitio acaba de mostrar. A menudo no es el más reciente, y es normal: un sitio obtiene sus certificados por adelantado, con frecuencia dos a la vez (uno por tipo de clave), y guarda otros de reserva en otras autoridades. Un sitio grande también sirve varios al mismo tiempo, según cuál de sus servidores responda.",
		"logs.key.classical":   "%s, clave ordinaria",
		"logs.key.quantum":     "%s, resiste a un ordenador cuántico",
		"logs.quantum.none":    "Todas estas claves son del tipo ordinario de hoy: sólidas frente a los ordenadores que existen, no frente a un ordenador cuántico, una máquina que nadie ha construido todavía. Es normal: todos los certificados emitidos hoy son así, y un sitio no puede hacer nada al respecto. Lo que protege desde ahora lo que circula es el intercambio de claves, mencionado más arriba: ese ya puede resistir a una máquina así.",
		"logs.quantum.some":    "Claves que resisten a un ordenador cuántico entre estas: %s de %s.",
		"logs.empty":           "Los registros públicos no contienen ningún certificado válido para este nombre.",
		"logs.busy":            "El servicio que lee los registros no acepta más preguntas por ahora. Vuelva a intentarlo en una hora.",
		"logs.failed":          "Los registros públicos no han podido leerse en este momento.",
		"share.label":          "Compartir este cielo",
		"share.button":         "Enviar por Threema",
		"embed.summary":        "Insertar este cielo",
		"embed.text":           "La imagen sigue a la clave: si el sitio cambia de clave, el cielo cambia.",
		"self.caption":         "El cielo de este mismo sitio: <strong>%s</strong>, la clave con la que responde %s.",
		"self.label":           "El cielo de %s",
		"about.what":           "Un sitio web demuestra quién es con una clave pública. Su huella son 43 caracteres que nadie lee. Stellar dibuja esos caracteres como una constelación con nombre, para que un cambio sea algo que se ve.",
		"about.names":          "Los nombres son inventados, y los dibujos también: ninguno es una constelación real. El cielo solo tiene 88, demasiado pocas para que cada clave tenga la suya, y un nombre que cualquiera pudiera elegir no probaría nada. Por eso cada nombre se construye a partir de la propia clave, con sonoridad latina, para decirlo en voz alta: «en mi pantalla su sitio se llama %s; ¿y en la suya?»",
		"about.step1":          "Stellar pide al sitio su certificado y calcula la huella de la clave pública que contiene.",
		"about.step2":          "La huella decide cada estrella: dónde está, cuánto brilla, con qué se une.",
		"about.step3":          "Su navegador recuerda el cielo. Vuelva más tarde y le dirá si sigue siendo el mismo; si ha cambiado, mostrará tenue, detrás del nuevo, el que recordaba. Es la memoria de este navegador, no la historia del sitio, que cuentan los registros públicos.",
		"about.which":          "Un nombre de sitio muestra el cielo de la clave con la que ese sitio responde. Un documento firmado con otras claves tiene otro cielo: para verlo, pegue la línea <code>SHA256:</code> que el documento imprime.",
		"paste.summary":        "O pegar una clave pública",
		"paste.label":          "Clave pública OpenSSH, clave pública PEM, certificado PEM o huella SHA256",
		"footer.text":          "Stellar es una huella visual, no un cifrado. Un cielo es una forma rápida de advertir un cambio; cuando importa, compare la huella completa.",
		"footer.proofs":        "Cada versión y los 32 cielos de referencia tienen sello de tiempo en Bitcoin (OpenTimestamps): nadie, nosotros incluidos, puede cambiarlos después conservando la fecha. <a href=\"https://github.com/mesa-black/stellar/releases/latest\" rel=\"noopener noreferrer\" target=\"_blank\">Ver las pruebas</a>.",
		"footer.design":        "Diseño de producto pensado con <a href=\"mailto:chauvin.remi@gmail.com\">Rémi Chauvin</a>.",
		"footer.etat":          "Disponibilidad de este sitio en 90 días, medida desde fuera cada cinco minutos y anotada en el <a href=\"https://registre.mesa.black/\" rel=\"noopener noreferrer\" target=\"_blank\">registro</a>:",
		"footer.etat.alt":      "la franja de los últimos 90 días",
		"gate.label":           "Puerta",
		"gate.origin":          "origen",
		"gate.arrival":         "Llegada: el cielo de arriba, el de la clave.",
		"gate.text":            "Seis signos designan esta clave, en este orden. Vienen de un catálogo de 64 signos común a todos los sitios: no se parecen al cielo de arriba, llevan a él, como unas coordenadas. El séptimo, bajo el cheurón, es el cielo de este sitio, que leyó la clave. Los mismos seis signos en el mismo orden: la misma clave, hasta donde una ayuda puede decirlo. La huella decide.",
		"gate.text.alone":      "Seis signos designan esta clave, en este orden. Vienen de un catálogo de 64 signos común a todos los sitios: no se parecen al cielo de arriba, llevan a él, como unas coordenadas. Los mismos seis signos en el mismo orden: la misma clave, hasta donde una ayuda puede decirlo. La huella decide.",
		"download.label":       "Descargar el mapa del cielo",
		"chart.label":          "Mapa",
		"verify.label":         "La clave que le dieron",
		"verify.summary":       "Comprobar una clave que le dieron",
		"verify.why":           "¿Le dieron la clave de %s por otro camino, en un archivo, en una línea de texto o como huella? Péguela aquí. El sitio la compara, entera, con la clave que %s sirve ahora mismo, y dice si es la misma. Sus seis signos se encienden uno a uno, en verde donde este sitio lleva el mismo signo en el mismo lugar. Solo una clave pública: una clave privada se rechaza antes de leerla.",
		"verify.submit":        "Comprobar esta clave",
		"verify.yes":           "<strong>Clave confirmada.</strong> Es la clave que sirve %s: las dos huellas son idénticas, hasta el último bit.",
		"verify.no":            "<strong>Esta no es la clave que sirve %s.</strong> Las dos huellas difieren, y %s de los seis signos con ellas.",
		"verify.near":          "<strong>Esta no es la clave que sirve %s.</strong> Los seis signos son los mismos y las huellas no: los signos llevan 36 bits, una huella 256. La huella decide.",
		"verify.given":         "La clave que usted dio: %s,",
		"verify.logs.offer":    "Una diferencia no siempre es una interceptación: un sitio grande puede servir varias claves. Todo certificado emitido por una autoridad pública se inscribe en registros públicos, y Stellar puede buscar en ellos la clave que usted dio. Para ello envía el nombre de este sitio a Cert Spotter (SSLMate).",
		"verify.logs.ask":      "Buscar esta clave en los registros públicos",
		"verify.logs.yes":      "<strong>Esta clave está en los registros públicos.</strong> Una autoridad emitió para este nombre un certificado, válido hoy, con esta clave: lo más probable es que este sitio sirva varias claves, y la suya sea una de ellas.",
		"verify.logs.no":       "<strong>Esta clave no tiene ningún certificado válido para este nombre en los registros públicos.</strong> El certificado de quien intercepta una conexión nunca se inscribe en ellos, ni el del proxy de inspección de una empresa. Tómese en serio esta diferencia. Dos reservas: un certificado emitido hace unos minutos puede no estar todavía, y Stellar solo lee lo que Cert Spotter le responde.",
		"verify.private":       "Esto es una clave privada. Se envió a este servidor, que ni la leyó ni la guardó; una clave privada que ha salido de su máquina debe sustituirse.",
		"verify.private.kept":  "Esto es una clave privada: no se ha enviado. Stellar solo lee claves públicas, y una clave privada no se pega en ningún sitio.",
		"chart.download":       "Descargar este mapa",
		"chart.with.label":     "Situar otro sitio en este mapa",
		"chart.with.submit":    "Comparar",
		"chart.with.far":       "<strong>%s</strong>, cuyo cielo es %s, está a %s radios de aquí: el punto verde.",
		"chart.with.same":      "<strong>%s</strong> sirve la misma clave: los dos puntos son uno solo.",
		"chart.arrival":        "llegada",
		"chart.text":           "Los puntos pequeños son los 64 signos del catálogo: cada uno tiene un lugar fijo en una esfera, el mismo para todas las claves. Los seis signos de la puerta están encendidos y numerados; tomados de dos en dos (1–2, 3–4, 5–6), trazan tres líneas. Tres líneas en el espacio casi nunca se cruzan: el punto de llegada es el que queda más cerca de las tres, y un trazo punteado lo une al punto más cercano de cada línea. Está en medio de esos tres puntos. El punto de origen queda fuera de la esfera: es el de este sitio, hallado del mismo modo a partir de su propia clave, y luego llevado hacia fuera en la misma dirección. Arrastre para girar el mapa.",
		"chart.text.alone":     "Los puntos pequeños son los 64 signos del catálogo: cada uno tiene un lugar fijo en una esfera, el mismo para todas las claves. Los seis signos de la puerta están encendidos y numerados; tomados de dos en dos (1–2, 3–4, 5–6), trazan tres líneas. Tres líneas en el espacio casi nunca se cruzan: el punto de llegada es el que queda más cerca de las tres, y un trazo punteado lo une al punto más cercano de cada línea. Está en medio de esos tres puntos. Arrastre para girar el mapa.",
		"chart.celestial":      "Leer algo en una esfera es también, a una escala mucho mayor y mucho más en serio, la idea de la <a href=\"https://arxiv.org/abs/2111.11392\" rel=\"noopener noreferrer\" target=\"_blank\">holografía celeste</a>: físicas y físicos, entre ellos Sabrina Pasterski, intentan describir todo el espacio-tiempo desde la esfera del cielo visto en el infinito, para reconciliar la gravedad y la mecánica cuántica. Stellar no hace nada de eso: solo un guiño.",
		"sound.first":          "♪ Sonido al primer clic · cortar",
		"sound.cut":            "♪ Cortar el sonido",
		"sound.back":           "♪ Volver a poner el sonido",
		"error.host":           "Escriba un nombre de sitio público, por ejemplo example.com.",
		"error.private":        "Ese nombre no lleva a una dirección pública.",
		"error.busy":           "Stellar está ocupado. Vuelva a intentarlo en un momento.",
		"error.unknown":        "Ese sitio no existe.",
		"error.cert":           "El sitio respondió, pero su certificado no pudo verificarse: está caducado, autofirmado o emitido para otro nombre. Stellar solo dibuja las claves que puede verificar.",
		"error.timeout":        "El sitio tardó demasiado en responder en el puerto 443.",
		"error.reach":          "No se pudo conectar con ese sitio por TLS en el puerto 443.",
		"error.key":            "Eso no es una clave pública que Stellar sepa leer.",
		"error.print":          "Eso no es una huella que Stellar sepa leer: hace falta SHA256: seguido de 43 caracteres.",
		"seen.new":             "Primera vez que este navegador ve este cielo. Lo recordará.",
		"seen.same":            "El mismo cielo que en sus visitas anteriores. Visto por primera vez el {date}. Si un día cambia, este quedará tenue detrás del nuevo.",
		"seen.changed":         "Este cielo ha cambiado. El {date}, este sitio era {name}. Un sitio cambia de cielo cuando sustituye su clave, algo habitual al renovar el certificado, y también cuando otro responde en su lugar.",
		"seen.accepted":        "Anotado. {name} es ahora el cielo que este navegador espera.",
		"seen.forgotten":       "Olvidado. Este navegador ya no guarda nada de este sitio.",
		"seen.ghost":           "Detrás, tenue y desplazado, el cielo de antes.",
		"share.host":           "Stellar · %s\n\nEl cielo de su clave se llama %s.\n",
		"share.key":            "Stellar · %s\n\n",
		"footer.legal":         "Aviso legal y privacidad",
		"legal.title":          "Aviso legal y privacidad",
		"legal.h.publisher":    "Editor",
		"legal.publisher":      "BLACKMESA, sociedad por acciones simplificada (SAS) con un capital de 1 €, inscrita en el Registro nacional de empresas francés (RNE) con el número SIREN 982 207 466, con domicilio social en 9 rue des Colonnes, 75002 París, Francia. NIF-IVA intracomunitario: FR60 982 207 466.",
		"legal.director":       "Director de la publicación: Jérôme Nadaud, presidente. Contacto: <a href=\"mailto:hello@mesa.black\">hello@mesa.black</a>, o por correo postal a BlackMesa, 9 rue des Colonnes, 75002 París, Francia.",
		"legal.h.host":         "Alojamiento",
		"legal.host":           "OVH SAS (OVHcloud), 2 rue Kellermann, 59100 Roubaix, Francia. SIREN 424 761 419. El servidor está en Francia.",
		"legal.h.source":       "Código fuente",
		"legal.source":         "Stellar es público en <a href=\"https://github.com/mesa-black/stellar\" rel=\"noopener noreferrer\" target=\"_blank\">github.com/mesa-black/stellar</a>, con licencia MIT.",
		"legal.h.server":       "Lo que guarda el servidor",
		"legal.server.log":     "Ninguna cookie, ninguna medición de audiencia, ningún script ni tipografía de otro sitio. Su navegador sí guarda lo necesario para comparar los cielos, como se dice más abajo. El punto de entrada del servidor (Traefik) registra las peticiones de los demás sitios de BlackMesa, una línea por petición y nunca la IP; para Stellar no escribe nada: ni la dirección de la página pedida, ni <strong>su dirección IP</strong>, ni nada más.",
		"legal.server.host":    "El nombre del sitio que busca, aunque forma parte de la dirección de la página (<code>?host=…</code>), no se guarda, pues, en ninguna parte. Tampoco la huella de una clave comprobada mediante un enlace, como el que abre la extensión del navegador.",
		"legal.server.memory":  "Para dibujar un cielo, nuestro servidor se conecta al sitio que usted nombra y consulta el DNS sobre él: ese sitio ve nuestro servidor, no a usted. Lo que leyó queda en la memoria del servidor, cinco minutos para una clave y cuatro horas para lo que dijeron los registros públicos, para no preguntar dos veces; nada se escribe en disco. Una clave que usted pega se lee para dibujar su cielo, y no se guarda.",
		"legal.h.browser":      "Lo que guarda su navegador",
		"legal.browser":        "Para cada sitio que busca, su navegador guarda el nombre, la huella y el dibujo del cielo que mostraba, y los días en que lo vio por primera y por última vez: así le dice, la próxima vez, si el cielo ha cambiado.",
		"legal.browser.sound":  "También guarda si usted cortó la música, una elección suya, y, mientras la pestaña siga abierta, por dónde iba.",
		"legal.browser.erase":  "Todo esto se queda en su navegador, en su almacenamiento para este sitio, y nunca se nos envía.",
		"legal.browser.law":    "Ese almacenamiento no es una cookie, pero la ley lo trata como tal: sin su consentimiento, solo se permite si es estrictamente necesario para el servicio que usted pide o si guarda una elección suya (directiva ePrivacy, artículo 5(3); en Francia, artículo 82 de la loi Informatique et Libertés). Es el caso aquí: sin él, Stellar no podría decirle si un cielo ha cambiado. Por eso ningún aviso le pide su consentimiento.",
		"legal.browser.forget": "<em>Olvidar este sitio</em>, bajo un resultado, borra lo que su navegador guarda de ese sitio; <em>Olvidarlo todo</em>, aquí abajo, lo borra todo, como borrar los datos de este sitio.",
		"legal.forget":         "Olvidarlo todo",
		"legal.forgotten":      "Hecho: este navegador ya no guarda nada de Stellar.",
		"legal.h.third":        "Quién recibe qué",
		"legal.third.ovh":      "<strong>OVH SAS</strong> (Francia), el alojamiento: las conexiones al sitio. Siempre.",
		"legal.third.gandi":    "<strong>Gandi</strong> (Francia), nombres de dominio y DNS: las preguntas DNS sobre nuestros nombres, hechas por su resolutor. Siempre.",
		"legal.third.github":   "<strong>GitHub</strong> (Estados Unidos), código fuente y avisos de fallos: lo que usted publique allí. Si va allí.",
		"legal.third.archive":  "<strong>Internet Archive</strong> (Estados Unidos), la música: su dirección IP, no la página en la que está. Cuando suena la música: desde su primer clic o su primera tecla en el sitio, salvo que la corte con el botón ♪, algo que su navegador recuerda después.",
		"legal.third.logs":     "<strong>SSLMate, Cert Spotter</strong> (Estados Unidos), los registros públicos de certificados: el nombre del sitio buscado, enviado por nuestro servidor, no su dirección IP. Su respuesta se guarda cuatro horas, durante las cuales el nombre no se vuelve a enviar. Solo si usted lo pide.",
		"legal.third.threema":  "<strong>Threema</strong> (Suiza), compartir un cielo: el mensaje que prepara el botón, llevado en el enlace. Solo si hace clic.",
		"legal.third.ots":      "<strong>Calendarios OpenTimestamps</strong>, anclaje en Bitcoin: una huella de los archivos de cada versión, nada de usted. En cada versión.",
		"legal.third.none":     "Ninguno de ellos recibe una cookie, un identificador o un perfil suyo: no los hay.",
		"legal.h.extension":    "La extensión para navegador",
		"legal.extension":      "La extensión para Firefox no recoge nada por sí misma. Guarda en su navegador el nombre y la huella del cielo que cada sitio mostraba la última vez. Solo envía algo cuando usted pulsa el botón que compara con lo que ve el servidor: el nombre del sitio de la pestaña y la huella de su clave, a este sitio, que los trata entonces como se dice arriba. <a href=\"https://github.com/mesa-black/stellar/blob/main/extension/LISTING.md#privacy-policy\" rel=\"noopener noreferrer\" target=\"_blank\">Su política de privacidad</a> (en inglés) lo detalla todo.",
		"legal.h.rights":       "Sus derechos",
		"legal.rights":         "Stellar no guarda nada que lleve hasta usted. Para cualquier pregunta sobre datos personales, escriba a <a href=\"mailto:hello@mesa.black\">hello@mesa.black</a>, o por correo postal a BlackMesa, 9 rue des Colonnes, 75002 París, Francia. También puede presentar una reclamación ante la CNIL, la autoridad francesa de protección de datos.",
		"legal.h.security":     "Seguridad",
		"legal.security":       "Para avisar de un fallo: el archivo <a href=\"/.well-known/security.txt\"><code>/.well-known/security.txt</code></a>, en el formato de la RFC 9116, lleva al aviso privado en GitHub.",
		"legal.audit":          "El inventario criptográfico del sitio, firmado y sellado en el tiempo por Sablier, está <a href=\"%s\">publicado aquí</a>.",
	},
}

var months = map[string][12]string{
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	"es": {"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
}

// message returns a sentence in a language, in English when that language
// lacks it, and the key itself when nobody has it: a visible gap.
func message(lang, key string) string {
	if m, ok := messages[lang][key]; ok {
		return m
	}
	if m, ok := messages["en"][key]; ok {
		return m
	}
	return key
}

// longDate writes a day the way the language does: 12 January 2027,
// 12 janvier 2027, 12 de enero de 2027.
func longDate(lang string, t time.Time) string {
	t = t.UTC()
	names, ok := months[lang]
	if !ok {
		lang, names = "en", months["en"]
	}
	month := names[t.Month()-1]
	switch lang {
	case "fr":
		day := fmt.Sprint(t.Day())
		if t.Day() == 1 {
			day = "1er"
		}
		return fmt.Sprintf("%s %s %d", day, month, t.Year())
	case "es":
		return fmt.Sprintf("%d de %s de %d", t.Day(), month, t.Year())
	}
	return fmt.Sprintf("%d %s %d", t.Day(), month, t.Year())
}

// pickLanguage chooses the language of a response. A `lang` parameter is a
// visitor's explicit choice and is carried from page to page; without it the
// browser's Accept-Language decides, and English if it names none of ours.
func pickLanguage(r *http.Request) (lang string, explicit bool) {
	if chosen := r.FormValue("lang"); isLanguage(chosen) {
		return chosen, true
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		primary, _, _ := strings.Cut(strings.ToLower(tag), "-")
		if isLanguage(primary) {
			return primary, false
		}
	}
	return "en", false
}

func isLanguage(code string) bool {
	for _, l := range languages {
		if l == code {
			return true
		}
	}
	return false
}

// T returns a sentence of the page's language as markup. The sentence is a
// constant of this package; its arguments are escaped.
func (v view) T(key string, args ...any) template.HTML {
	msg := message(v.Lang, key)
	if len(args) == 0 {
		return template.HTML(msg)
	}
	escaped := make([]any, len(args))
	for i, a := range args {
		escaped[i] = template.HTMLEscapeString(fmt.Sprint(a))
	}
	return template.HTML(fmt.Sprintf(msg, escaped...))
}

// S returns a sentence as plain text, for an attribute or a message: the
// template escapes it like any other string.
func (v view) S(key string, args ...any) string {
	msg := message(v.Lang, key)
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

// AboutStardate says what the stardate of the page means, with the page's
// own figures: the year, and how many hundredths of it are gone.
func (v view) AboutStardate() template.HTML {
	year, gone, _ := strings.Cut(v.Stardate, ".")
	if trimmed := strings.TrimLeft(gone, "0"); trimmed != "" {
		gone = trimmed
	} else {
		gone = "0"
	}
	return v.T("about.stardate", v.Stardate, year, gone)
}

// KindLabel names the kind of key in the page's language. OpenSSH key types
// (ssh-ed25519…) are names, not words, and stay as they are.
func (v view) KindLabel() string {
	switch v.Kind {
	case "X.509 certificate":
		return v.S("kind.certificate")
	case "public key":
		return v.S("kind.publickey")
	case "fingerprint":
		return v.S("kind.fingerprint")
	}
	return v.Kind
}

// langLink is one entry of the language switcher.
type langLink struct {
	Code, Name, URL string
	Current         bool
}
