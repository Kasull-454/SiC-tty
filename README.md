# SiC-tty

Un terminale per KDE (e altri desktop Linux) con interfaccia nativa MyGo e l'emulatore di Ghostty (libghostty-vt): schede in una barra laterale espandibile a sinistra, host SSH salvati, distrobox integrato, i colori di Konsole e una vasta scelta di temi.

Nasce da [sshgo](https://github.com/rzh0504/sshgo) (MIT), da cui riprende aspetto, palette, impostazioni e pulsanti della finestra. La copia di riferimento di sshgo è in `../sshgo`.

## Funzioni

- **Schede a sinistra**: ogni scheda mostra il titolo del programma e la cartella corrente; clic destro per duplicare, riavviare, spostare o chiudere. La barra si nasconde con Ctrl+Maiusc+B e si allarga trascinandone il bordo.
- **SSH**: host salvati nella sezione SSH della barra (icona del sistema, indirizzo, pallino se connesso); un clic apre una scheda connessa. Client SSH integrato, ripreso da sshgo: password, chiave privata (con passphrase) o agent SSH; password e passphrase nel portachiavi di sistema; chiavi degli host fidate in `~/.config/sic-tty/known_hosts`, con richiesta di conferma per una chiave nuova o cambiata. Al primo avvio SiC-tty riprende gli host di sshgo, le loro password salvate e le chiavi fidate. Le schede SSH riaperte all'avvio si connettono quando le selezioni.
- **Distrobox**: elenco dei container con stato (fermo, in avvio, in esecuzione) e icona del sistema; un clic apre una shell nel container, nella cartella della scheda attuale. Dal menu "+" o dalla sezione Distrobox: nuovo distrobox (nome e immagine, la creazione gira in una scheda), ferma, rimuovi. Opzione per fermare un distrobox quando si chiude la sua ultima scheda.
- **Temi**: gli 8 temi di sshgo; "Konsole" che segue lo schema del profilo predefinito di Konsole; tutti gli schemi `.colorscheme` di Konsole trovati; gli oltre 600 temi di Ghostty con ricerca. Con un tema di Konsole o Ghostty l'aspetto chiaro/scuro segue il tema.
- **Carattere di Konsole**: un pulsante copia carattere e dimensione dal profilo predefinito di Konsole.
- **Sessione**: alla riapertura tornano le schede dell'ultima volta, ognuna nella sua cartella.
- **Pulsanti della finestra**: tieni sopra, riduci, ingrandisci, chiudi, in 4 taglie (S/M/L/XL), come da specifica Chiyuki (`../../Chiyuki Look & Feel/window-controls`).
- Italiano e inglese.

## Scorciatoie

| Azione | Tasti |
|---|---|
| Nuova scheda come quella attuale | Ctrl+Maiusc+T |
| Chiudi scheda | Ctrl+Maiusc+W |
| Scheda successiva / precedente | Ctrl+PagGiù / Ctrl+PagSu (o Ctrl+Tab / Ctrl+Maiusc+Tab) |
| Sposta scheda | Ctrl+Maiusc+PagSu / PagGiù |
| Vai alla scheda | Alt+1…9 |
| Barra laterale | Ctrl+Maiusc+B |

## Sviluppo

Go 1.27.3 o successivo.

```sh
go tool mygo dev     # build di sviluppo che si ricompila a ogni modifica
go tool mygo build   # pacchetto in build/
go test ./...
```

Le impostazioni stanno in `~/.config/sic-tty/state.json`.

## Limiti noti

- "Tieni sopra" usa GTK3: su Wayland nativo KWin non lo applica (serve XWayland o una regola di KWin).
- KWin disegna anche la sua barra del titolo sopra la finestra, quindi ci sono due file di pulsanti.
- La cartella corrente arriva dalla shell (OSC 7): fish la manda da sé; per bash e zsh SiC-tty imposta `VTE_VERSION` così che `vte.sh` di Fedora/Ubuntu la mandi.
- Le icone dell'app sono ancora quelle di sshgo.
- SSH non legge `~/.ssh/config` né `~/.ssh/known_hosts`: gli host si aggiungono dalla barra.

## Licenza

MIT, vedi `LICENSE`. Le icone dei sistemi sono di Dashboard Icons (Apache-2.0, `assets/os`).
