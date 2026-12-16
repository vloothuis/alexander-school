# Installeren met login op één Linux-server

Deze handleiding gebruikt Debian of Ubuntu met systemd. Vervang overal `oefen.example.org` door je eigen adres.
Het ontwerp en de dreigingen staan in [VOORTGANG.md](VOORTGANG.md).

## 1. Wat er draait

```text
browser ── https, poort 443 ──> Pratique ── 127.0.0.1:8090 ──> voordeur ── 127.0.0.1:8081 ──> rela
                                   │                           └─────── programma oefentoets ───────┘
                                   └──> PostgreSQL                               └──> leerdata.db
```

- **Pratique** regelt het inloggen en TLS. Alleen Pratique is van buiten bereikbaar.
- **oefentoets** toont de toetsen. De voordeur en rela zitten in dit ene programma.
- **PostgreSQL** bewaart de accounts van Pratique. De voortgang staat in `leerdata.db`.

## 2. Nodig vooraf

- **Domeinnaam.** `oefen.example.org` wijst naar deze server.
- **Firewall.** Alleen 443/tcp en 80/tcp staan open, plus SSH voor jezelf. Pratique vraagt via poort 80 het
  certificaat aan. Er mag geen andere webserver op 80 of 443 draaien.
- **PostgreSQL** op deze server, alleen bereikbaar via `127.0.0.1`. Pratique ontwikkelt met versie 16.
- **Mailserver** voor de inlogcodes. Pratique kan zich niet aanmelden met een naam en wachtwoord. Gebruik
  daarom een mailserver op deze server, zoals Postfix, die de mail doorstuurt naar je mailprovider. Laat hem
  alleen op `127.0.0.1` luisteren.
- **NTP.** Een verkeerde klok breekt certificaten, inlogcodes en tokens. `timedatectl` moet
  `System clock synchronized: yes` tonen.

Biedt de mailserver STARTTLS aan, dan eist Pratique een geldig certificaat. Een lokale Postfix heeft dat meestal
niet. Zet STARTTLS dan uit voor binnenkomende mail. Doe dit alleen als Postfix geen mail van buiten ontvangt:
```bash
sudo postconf -e 'smtpd_tls_security_level = none' && sudo systemctl reload postfix
```

Laat de server zijn eigen adres via loopback vinden. De app haalt daar de sleutels van Pratique op:
```bash
echo '127.0.0.1 oefen.example.org' | sudo tee -a /etc/hosts
```

### De programma's bouwen

Bouw op een computer met Go 1.26 en Node 22. Gebruik `GOARCH=arm64` voor een ARM-server. In de map van Pratique:
```bash
(cd admin-ui && npm ci && npm run build) && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags embedui -trimpath -o dist/pratique ./cmd/pratique
```

In de map `sail/`:
```bash
(cd ui/web && npm ci && npm run build) && GOWORK=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/oefentoets ./cmd/oefentoets
```

Kopieer naar de server: beide programma's, `deploy/systemd/` van Pratique en de map `toetsen/`. Kopieer geen
git-clone. Voer de rest van deze handleiding uit op de server, in de map met deze bestanden.
```bash
sudo install -m 0755 pratique oefentoets /usr/local/bin/
```

Elk programma krijgt een eigen gebruiker:
```bash
for u in pratique oefentoets; do sudo useradd --system --no-create-home --shell /usr/sbin/nologin $u; done
```

## 3. Pratique

### Database

Maak de twee rollen. `pratique_owner` beheert de tabellen. `pratique_app` is de beperkte rol van de draaiende
server. Maak `pratique_app` zelf, want anders maakt Pratique hem met een bekend wachtwoord.
`BYPASSRLS` is nodig: zonder dat recht vindt Pratique geen uitnodigingen.
```bash
sudo -u postgres psql -c 'CREATE ROLE pratique_owner LOGIN BYPASSRLS' -c 'CREATE ROLE pratique_app LOGIN'
```

Maak drie geheimen: twee wachtwoorden en de sleutel `encryption_key`.
```bash
for i in 1 2 3; do openssl rand -hex 32; done
```

Stel het eerste wachtwoord in voor `pratique_owner` en het tweede voor `pratique_app`. De opdracht vraagt erom:
```bash
for r in pratique_owner pratique_app; do sudo -u postgres psql -c "\password $r"; done
```
```bash
sudo -u postgres createdb --owner=pratique_owner pratique
```

### Configuratie

Maak de map en twee lege bestanden. De systemd-unit eist dat `pratique.env` bestaat.
```bash
sudo install -d -o pratique -g pratique -m 0750 /etc/pratique
```
```bash
for f in pratique.yaml pratique.env; do sudo install -o pratique -g pratique -m 0640 /dev/null /etc/pratique/$f; done
```

Vul het configuratiebestand in met `sudoedit /etc/pratique/pratique.yaml`:
```yaml
listen: ":443"
tls:
  auto:
    enabled: true
    domains: ["oefen.example.org"]
    email: "beheer@example.org"
    storage_dir: "/var/lib/pratique/certs"
postgres:
  dsn: "postgres://pratique_owner:WACHTWOORD_1@127.0.0.1:5432/pratique?sslmode=disable"
  app_dsn: "postgres://pratique_app:WACHTWOORD_2@127.0.0.1:5432/pratique?sslmode=disable"
signing:
  issuer: "https://oefen.example.org"
  encryption_key: "GEHEIM_3"
smtp:
  host: "127.0.0.1"
  port: 25
  from: "oefentoetsen@example.org"
security_posture: strict
upstream:
  target: "127.0.0.1:8090"
  audience: "app://oefentoets"
  anonymous_paths:
    - "/api/halyard/*"
signup:
  self_serve_orgs: false
rbac:
  default_role: owner
  roles:
    owner: ["*"]
    member: []
branding:
  name: "Oefentoetsen"
```

| Instelling | Waarom |
|---|---|
| `tls.auto` | Pratique haalt en vernieuwt het certificaat zelf. Met TLS krijgt het login-cookie `Secure`. |
| `signing.issuer` | Dit staat als afzender in elk token. Gebruik precies dezelfde tekst in `--jwt-issuer`. |
| `upstream.audience` | Een token geldt alleen voor deze app. Gebruik precies dezelfde tekst in `--jwt-audience`. |
| `upstream.target` | Dit is de voordeur, niet rela. De voordeur haalt het login-cookie weg. |
| `anonymous_paths` | Een verlopen login geeft hier 401 van de app, in plaats van een doorverwijzing die de webclient niet volgt. Zonder token geeft de app geen gegevens. |
| `security_posture: strict` | Opnieuw inloggen na 8 uur zonder gebruik, en altijd na 24 uur. Dat past bij een gedeelde computer. |
| `self_serve_orgs: false` | Alleen de beheerder geeft toegang. Een vreemde kan wel een inlogcode vragen, maar komt niet in de app. |
| `sslmode=disable` | De verbinding blijft op deze server. Gebruik `verify-full` als PostgreSQL ergens anders staat. |

De schermen en mails van Pratique zijn in het Engels.

### Geheimen

Pratique vult geen omgevingsvariabelen in de yaml in. De wachtwoorden en `encryption_key` staan dus in
`pratique.yaml` zelf. Zet dat bestand nooit in git en houd de rechten op 0640. `pratique.env` blijft leeg. De app
oefentoets heeft geen geheimen.

Bewaar `encryption_key` ook in een wachtwoordkluis, los van de back-ups. Verander hem niet. Zonder deze sleutel
kan Pratique de bewaarde ondertekensleutels niet lezen en werkt de login niet meer.

### Starten

Maak de tabellen. Maak daarna, één keer, de eerste ondertekensleutel:
```bash
sudo -u pratique pratique migrate -config /etc/pratique/pratique.yaml
```
```bash
sudo -u pratique pratique keygen -config /etc/pratique/pratique.yaml
```

Installeer de units:
```bash
sudo install -m 0644 deploy/systemd/pratique.service deploy/systemd/pratique-keyrotate.service deploy/systemd/pratique-keyrotate.timer /etc/systemd/system/
```

Pratique stopt als PostgreSQL bij de start niet bereikbaar is. Laat systemd het blijven proberen. Zet dit in een
aanvulling met `sudo systemctl edit pratique`:
```ini
[Unit]
Wants=postgresql.service
After=postgresql.service
StartLimitIntervalSec=0
```

Start Pratique en de timer die elke week de ondertekensleutel vernieuwt:
```bash
sudo systemctl enable --now pratique.service pratique-keyrotate.timer
```

Het eerste certificaat kan een minuut duren. Ga verder als deze opdracht `"status":"ready"` toont:
```bash
curl https://oefen.example.org/readyz
```

## 4. oefentoets

rela schrijft een zoekindex en slotbestanden in `.rela`. Alleen die map mag schrijfbaar zijn. Deze opdracht
maakt ook de mappen erboven, met root als eigenaar:
```bash
sudo install -d -o oefentoets -g oefentoets -m 0700 /srv/oefentoets/toetsen/.rela
```

Kopieer de toetsen. `--exclude=.rela` laat de map van de server met rust:
```bash
sudo rsync -rt --delete --exclude=.rela toetsen/ /srv/oefentoets/toetsen/
```

Zet dit in `/etc/systemd/system/oefentoets.service`:
```ini
[Unit]
Description=Oefentoetsen
Wants=network-online.target pratique.service
After=network-online.target pratique.service
StartLimitIntervalSec=0

[Service]
User=oefentoets
Group=oefentoets
Environment=OEFENTOETS_VOORDEUR=127.0.0.1:8090
Environment=OEFENTOETS_LEERDATA=/var/lib/oefentoets/leerdata.db
ExecStart=/usr/local/bin/oefentoets \
  --project=/srv/oefentoets/toetsen --port=8081 --read-only \
  --allowed-origin=https://oefen.example.org \
  --jwt-issuer=https://oefen.example.org --jwt-audience=app://oefentoets \
  --jwt-jwks-url=https://oefen.example.org/.well-known/pratique/jwks.json \
  --jwt-header=Authorization
Restart=always
RestartSec=5s
RestartPreventExitStatus=2
StateDirectory=oefentoets
StateDirectoryMode=0700
UMask=0077
ProtectSystem=strict
ReadWritePaths=/srv/oefentoets/toetsen/.rela
ProtectHome=true
PrivateTmp=true
PrivateDevices=true
IPAddressDeny=any
IPAddressAllow=localhost
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
NoNewPrivileges=true
CapabilityBoundingSet=
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectKernelLogs=true
ProtectControlGroups=true
ProtectClock=true
ProtectHostname=true
ProtectProc=invisible
RestrictNamespaces=true
RestrictRealtime=true
RestrictSUIDSGID=true
LockPersonality=true
MemoryDenyWriteExecute=true
SystemCallArchitectures=native
SystemCallFilter=@system-service
SystemCallFilter=~@privileged
SystemCallErrorNumber=EPERM

[Install]
WantedBy=multi-user.target
```

De app haalt bij de start de sleutels van Pratique op. Lukt dat niet, dan stopt hij. `After=` wacht niet tot
Pratique klaar is. Daarom start systemd de app elke 5 seconden opnieuw, zonder maximum. Code 2 betekent een
foute vlag of variabele. Dan helpt opnieuw starten niet, en blijft de app uit.

De app mag alleen binnen deze server verbindingen maken (`IPAddressDeny=any`). Dat werkt alleen met de regel in
`/etc/hosts` uit hoofdstuk 2.
```bash
sudo systemctl daemon-reload && sudo systemctl enable --now oefentoets
```

## 5. Leerlingen

Een leerling moet lid zijn van een organisatie in Pratique. Maak er een. De uitvoer is een id dat met `org_`
begint:
```bash
sudo -u pratique pratique admin create-org -config /etc/pratique/pratique.yaml -slug oefentoetsen -name Oefentoetsen
```

Voeg jezelf toe als beheerder:
```bash
sudo -u pratique pratique admin add-member -config /etc/pratique/pratique.yaml -org org_xxx -email beheer@example.org -roles owner
```

**Let op:** elk lid van een organisatie kan via `https://oefen.example.org/__pratique/admin/` de e-mailadressen
van alle leden zien. Mag dat niet, maak dan per leerling een eigen organisatie met een eigen slug.

### Uitnodigen

Voeg de leerling toe. Schrijf het e-mailadres in kleine letters. Deze opdracht stuurt geen mail:
```bash
sudo -u pratique pratique admin add-member -config /etc/pratique/pratique.yaml -org org_xxx -email leerling@example.org -roles member
```

Stuur de leerling zelf het adres `https://oefen.example.org/`. De leerling vult het e-mailadres in en krijgt een
code per mail.

Je kunt ook uitnodigen via het beheerscherm, onder "Invitations". De link in die mail werkt 7 dagen. Na het
inloggen komt de leerling eerst in het beheerscherm van Pratique en moet dan zelf de app openen.

### Stoppen

1. Laat de leerling zo nodig eerst de eigen gegevens downloaden en wissen in de app, onder "Mijn gegevens".
   Anders wist de app ze een jaar na het laatste gebruik.
2. Open `https://oefen.example.org/__pratique/admin/`. Kies onder "Members" voor "Remove". Het volgende verzoek
   van de leerling werkt dan niet meer. Had de leerling een eigen organisatie, ga dan meteen naar stap 3.
3. Het account met het e-mailadres blijft bestaan. Voeg je de leerling later weer toe, dan hoort de oude
   voortgang er weer bij. Moet het e-mailadres ook weg, verwijder het account dan uit de database. Dit kan
   niet ongedaan worden gemaakt:
```bash
sudo -u postgres psql --single-transaction pratique -c "DELETE FROM users WHERE email = 'leerling@example.org'" -c "DELETE FROM email_codes WHERE email = 'leerling@example.org'" -c "DELETE FROM invitations WHERE email = 'leerling@example.org'"
```

Het adres staat daarna nog in de back-ups van PostgreSQL, tot je die weggooit.

## 6. Back-ups

### Voortgang

De app maakt elke nacht na 3 uur zelf een back-up in `/var/lib/oefentoets/backup/`, zoals
`leerdata-2027-01-15.db`. Na 14 dagen verwijdert hij die. Je hoeft daar niets voor te doen.

Kopieer elke nacht de nieuwste back-up zonder `.v1` in de naam (zie hoofdstuk 7) en `/var/lib/oefentoets/gewist.jsonl` versleuteld naar een andere plek:
- Gooi de kopieën van de back-ups na 14 dagen weg.
- Bewaar van `gewist.jsonl` alleen de nieuwste kopie. Daarin staan de id's van gewiste leerlingen. Zonder die
  lijst brengt een back-up hen terug.

Kopieer `leerdata.db` zelf niet terwijl de app draait. Maakt je hostingpartij snapshots van de schijf, dan staan
gewiste gegevens daar langer in. Kies een korte termijn, of zet ze uit.

Een back-up terugzetten **vervangt** de huidige voortgang. Zet hem klaar met de naam `leerdata.db.terug` en start de
app opnieuw. De app controleert het bestand, ruimt de oude database op en wist wie op de lijst staat:
```bash
sudo install -o oefentoets -g oefentoets -m 0600 /var/lib/oefentoets/backup/leerdata-2027-01-15.db /var/lib/oefentoets/leerdata.db.terug && sudo systemctl restart oefentoets
```

Op een nieuwe server: zet eerst de nieuwste `gewist.jsonl` terug, ook met eigenaar `oefentoets` en rechten 0600.
Doe dat voordat de app voor het eerst start, en start dan pas met de back-up.

Ontbreekt `gewist.jsonl` bij een bestaande database, dan start de app niet. Heb je echt geen kopie, dan kun je
een leeg bestand maken. Gewiste leerlingen kunnen dan terugkomen, en moeten opnieuw wissen:
```bash
sudo install -o oefentoets -g oefentoets -m 0600 /dev/null /var/lib/oefentoets/gewist.jsonl && sudo systemctl restart oefentoets
```

### PostgreSQL van Pratique

De voortgang hangt aan het id van een account in Pratique. Raak je deze database kwijt, dan hoort de voortgang
bij niemand meer. Maak daarom elke nacht van beide een back-up.
```bash
sudo -u postgres pg_dump --format=custom pratique | sudo sh -c 'umask 077; cat > /var/backups/pratique-$(date +%F).dump'
```

De back-up bevat e-mailadressen. Kopieer hem alleen versleuteld naar een andere plek en gooi hem na 14 dagen
weg, net als de back-ups van de app. Bewaar `pratique.yaml` en `encryption_key` apart.

Terugzetten op een nieuwe server: maak eerst de rollen en de lege database uit hoofdstuk 3. Voer `migrate` en
`keygen` niet uit. Zet dan de back-up terug, en gebruik dezelfde `encryption_key`:
```bash
sudo cat /var/backups/pratique-2027-01-15.dump | sudo -u postgres pg_restore --exit-on-error --dbname=pratique
```

Start daarna Pratique en dan oefentoets. Oefen het terugzetten één keer voordat je het nodig hebt.

## 7. Bijwerken

Werk bij als niemand oefent. Een lopende toets gaat verloren als oefentoets opnieuw start.

1. Maak beide back-ups uit hoofdstuk 6.
2. Installeer de nieuwe programma's met `sudo install`, zoals in hoofdstuk 2.
3. Werk de database van Pratique bij en start Pratique opnieuw. Sla dit over als Pratique niet verandert.
```bash
sudo -u pratique pratique migrate -config /etc/pratique/pratique.yaml && sudo systemctl restart pratique
```

4. Wacht tot `https://oefen.example.org/readyz` de status `ready` geeft. Start dan de app opnieuw:
```bash
sudo systemctl restart oefentoets
```

Pratique gaat eerst, want de app haalt bij de start de sleutels op. Een draaiende app hoeft niet opnieuw te
starten als alleen Pratique herstart.

Een nieuwe versie kan de database van de app aanpassen. De app doet dat zelf bij de start, en maakt eerst een
back-up zoals `leerdata-2027-01-15.v1.db`. De `v1` is de versie van de database. Ook die back-up verdwijnt na 14
dagen. Lukt het aanpassen niet, dan start de app niet en staat de reden in het logboek, bij `leerdata openen`. De oude
versie van het programma werkt dan nog.

Terug naar de vorige versie van de app? Het oude programma kent de aangepaste database niet. Stop de app, installeer
het oude programma en zet de back-up met `.v1` terug zoals in hoofdstuk 6. Wat daarna bewaard is, gaat verloren.

Alleen nieuwe vragen? Voer dan de `rsync`-opdracht uit hoofdstuk 4 uit. De app leest ze binnen een minuut.

## 8. Controleren na installatie

Op de server. Verwacht: drie keer `active`.
```bash
systemctl is-active postgresql pratique oefentoets
```

Verwacht: een regel met `voordeur open`.
```bash
sudo journalctl -u oefentoets -n 30
```

Verwacht: 8081 en 8090 staan alleen op `127.0.0.1`.
```bash
sudo ss -ltn
```

Verwacht: `404`, want de voordeur laat alleen `/api/halyard/` door.
```bash
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8090/api/v1/_me
```

Op een andere computer, buiten het netwerk van de server. Verwacht: `401`.
```bash
curl -s -o /dev/null -w '%{http_code}\n' https://oefen.example.org/api/halyard/shell
```

Verwacht: `302` en een adres dat begint met `https://oefen.example.org/__pratique/auth/login`.
```bash
curl -s -o /dev/null -w '%{http_code} %{redirect_url}\n' https://oefen.example.org/
```

Verwacht: beide poorten zijn niet bereikbaar.
```bash
for p in 8081 8090; do nc -vz -w 5 oefen.example.org $p; done
```

In de browser:
- Een toegevoegde leerling logt in en ziet de toetsen.
- Een e-mailadres zonder toegang krijgt na de code de melding dat het account nergens lid van is.
- De leerling maakt een vraag. Die staat daarna onder "Voortgang". Na "Wis mijn gegevens" is hij weg.
- Na "Uitloggen" in het menu vraagt de app weer om in te loggen.

## 9. Problemen oplossen

Lees eerst het logboek met `sudo journalctl -u pratique -n 50` of `sudo journalctl -u oefentoets -n 50`.

| Wat je ziet | Oorzaak en oplossing |
|---|---|
| oefentoets start steeds opnieuw met `load jwks` | De sleutels zijn onbereikbaar. Controleer `readyz`, het certificaat en de regel in `/etc/hosts`. |
| oefentoets stopt met code 2 | Een vlag of variabele klopt niet. Schrijf vlaggen als `--naam=waarde`. Zet geen andere variabelen die met `RELA_` beginnen. |
| oefentoets start steeds opnieuw met `leerdata openen` | De rest van de regel noemt de oorzaak. Meestal ontbreekt `gewist.jsonl` (zie hoofdstuk 6), of is de map leesbaar voor anderen. |
| Een toets meldt "Je voortgang wordt nu niet bewaard." | De schijf is vol of de database is stuk. Zoek in het logboek naar `voortgang niet bewaard`. |
| `status=226/NAMESPACE` bij oefentoets | De map `.rela` bestaat niet. Maak hem opnieuw, zie hoofdstuk 4. |
| De browser toont een TLS-fout | Er is geen certificaat. Controleer de DNS en of poort 80 vrij en open is. Start Pratique daarna opnieuw. |
| `http://oefen.example.org` werkt niet | Pratique stuurt niet door van http naar https. Gebruik een link met `https://`. |
| `readyz` geeft 503 | De uitvoer noemt de oorzaak: de database of de ondertekensleutel. Controleer PostgreSQL en `encryption_key`. |
| Geen inlogcode | Bekijk het logboek van Pratique en van de mailserver. Bij een TLS-fout: zie STARTTLS in hoofdstuk 2. Na 5 codes in een uur moet je wachten. |
| "De oefentoetsen zijn even niet bereikbaar." | De app start nog. Duurt het langer dan een minuut, lees dan het logboek van oefentoets. |
| Na het inloggen blijft de app 401 geven | Vergelijk `issuer` en `audience` in de yaml met de vlaggen. Controleer ook de klok. |
| 403 op `/api/halyard/` | `--allowed-origin` is niet precies het adres in de browser. |
| Een verwijderde leerling ziet een fout 502 | Dat klopt. De oude sessie bestaat nog, maar geeft geen toegang. Uitloggen haalt de melding weg. |
