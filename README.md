# SiC-tty

> [!WARNING]
> **AI slop, per uso personale.** Il codice l'ha scritto quasi tutto un modello di intelligenza
> artificiale, seguendo le mie indicazioni. L'app è fatta per il mio PC (Fedora, KDE Plasma 6) e non
> ha garanzie: niente supporto, niente roadmap, può cambiare o sparire. Se la usi, fallo a tuo rischio.

Un terminale per KDE (e altri desktop Linux) con interfaccia nativa MyGo e l'emulatore di Ghostty (libghostty-vt): schede in una barra laterale espandibile a sinistra, host SSH salvati, distrobox integrato, i colori di Konsole e una vasta scelta di temi.

È basato su [libchiyuki](https://github.com/Kasull-454/libchiyuki) e sul suo kiriGO, l'estensione di MyGo simile a Kirigami, per un'integrazione perfetta in KDE Plasma. Le finestre sono quelle di kiriGO, nello stile scelto per le app libchiyuki (Breeze, Darkly, Aurora: `Style=` di `chiyukiappsrc`, o Chiyuki MakeUp), e sono traslucide dove lo stile lo è. Prendono i colori dallo schema di Plasma, le icone dal tema, i pulsanti della finestra dalla disposizione di KWin e il menu dell'app dal menu globale. Seguono le impostazioni generali di libchiyuki (`[General]` di `chiyukiappsrc`, o il gruppo `[App][sic-tty]`): stile, trasparenza, grandezza dei pulsanti, icone, pulsanti della finestra e menu globale.

Nasce da [sshgo](https://github.com/rzh0504/sshgo) (MIT), da cui riprende aspetto, palette, impostazioni e pulsanti della finestra. La copia di riferimento di sshgo è in `../sshgo`.


## Funzioni

- **Barra laterale**: è il cassetto di kiriGO, nella sua larghezza standard, con le voci alte come quelle normali di kiriGO, su una riga sola e tutte alla stessa distanza: prima le schede, poi gli host SSH, poi i distrobox. Ogni scheda mostra il titolo del programma o la cartella; con il clic destro si duplica, si riavvia, si sposta o si chiude. In alto a sinistra il logo, l'icona del terminale, riduce la barra alle icone e la allarga (anche Ctrl+Maiusc+B), accanto ai pulsanti della finestra di KWin, che restano anche da ridotta. In fondo ci sono Aggiorna (l'elenco dei distrobox) e, sotto, le impostazioni. A finestra stretta il cassetto si apre sopra il terminale.
- **Intestazione**: all'inizio il menu dell'app (il pulsante hamburger, come nelle app di libchiyuki), poi il nome della scheda e, a destra, il "+" per nuove schede, nuovi host e nuovi distrobox, che nella barra laterale non hanno pulsanti propri.
- **Menu globale**: in italiano o in inglese come l'app, con File, Modifica, Visualizza e Finestra. Modifica ha le voci del menu del clic destro sul terminale (Copia, Copia comando + output, Incolla, Apri cartella con, Seleziona tutto, Pulisci), per la scheda scelta. Nessuna scorciatoia è un Ctrl+lettera da solo, perché quei tasti sono del terminale.
- **SSH**: host salvati nella barra laterale, con l'icona del loro sistema; un clic apre una scheda connessa. Client SSH integrato, ripreso da sshgo: password, chiave privata (con passphrase) o agent SSH; password e passphrase nel portachiavi di sistema; chiavi degli host fidate in `~/.config/sic-tty/known_hosts`, con richiesta di conferma per una chiave nuova o cambiata. Al primo avvio SiC-tty riprende gli host di sshgo, le loro password salvate e le chiavi fidate. Le schede SSH riaperte all'avvio si connettono quando le selezioni.
- **Distrobox**: i container nella barra laterale, con l'icona del loro sistema sottolineata: nell'accento di Plasma se il distrobox è in esecuzione, nell'accento attenuato se è fermo. Prima quelli in esecuzione, poi quelli fermi. Un clic apre una shell nel container, nella cartella della scheda attuale. Dal "+" dell'intestazione: nuovo distrobox (nome e immagine, la creazione gira in una scheda); dal clic destro: ferma, rimuovi. In Impostazioni → Distrobox: fermare un distrobox quando si chiude la sua ultima scheda, e "Raggruppa i distrobox fermi", che li mette in una voce sola in fondo, con un container barrato, che un clic apre e chiude.
- **Impostazioni**: la finestra standard di kiriGO. Generale e Terminale sono di SiC-tty; Aspetto è la sezione di kiriGO (stile, lingua, pulsanti della finestra, trasparenza, colori della finestra), che scrive le scelte per SiC-tty in `[App][sic-tty]` di `chiyukiappsrc`, con in fondo i colori del terminale; Informazioni è l'ultima.
- **Colori del terminale** (Impostazioni → Aspetto, in fondo): "Segui Konsole" prende lo schema del profilo di Konsole scelto; "Tema" apre la galleria con gli 8 temi di sshgo, tutti gli schemi `.colorscheme` di Konsole trovati e gli oltre 600 temi di Ghostty con ricerca. Con un tema di Konsole o Ghostty l'aspetto chiaro/scuro segue il tema.
- **Trasparenza**: la decide lo stile di kiriGO, non un'impostazione di SiC-tty. Dove lo stile è traslucido KWin sfoca dietro le finestre, con la stessa forza dell'effetto Sfocatura che usa Plasma (pacchetto `glass` di libchiyuki).
- **Shell e profilo** (Impostazioni → Terminale): la shell delle nuove schede sul computer, scelta fra quelle di `/etc/shells` e avviata come shell di login (predefinita: `$SHELL`); il profilo di Konsole da cui vengono i colori di "Segui Konsole" e il carattere di Konsole (predefinito: quello di `konsolerc`).
- **Carattere di Konsole**: un pulsante copia carattere e dimensione dal profilo di Konsole scelto.
- **Menu del terminale** (clic destro): disegnato come i menu di Plasma, con i colori dello schema di KDE e le icone del tema: Copia, Copia comando + output, Incolla, Apri cartella con (le applicazioni che aprono cartelle, la predefinita per prima, più "Altra applicazione…"), Seleziona tutto, Pulisci (Ctrl+Maiusc+K), ognuna con la sua scorciatoia.
- **Copia comando + output**: nel clic destro del terminale, un sottomenu con gli ultimi comandi, dal più recente; sceglierne uno copia quel comando e i successivi, nell'ordine in cui sono stati eseguiti, ognuno come `$ comando` seguito dal suo output. Si basa sui prompt semantici (OSC 133): fish li manda da sé; bash e zsh hanno bisogno di un'integrazione che li mandi.
- **Dolphin**: "Apri SiC-tty qui" nel menu contestuale di una cartella o dello sfondo della cartella aperta (`packaging/dolphin/sic-tty-here.desktop`, da mettere in `~/.local/share/kio/servicemenus/` con permesso di esecuzione). Apre una scheda in quella cartella, nella finestra già aperta se c'è. Da riga di comando: `sic-tty --workdir CARTELLA` (o `sic-tty CARTELLA`).
- **Comandi** (`-e`): `sic-tty -e COMANDO [ARGOMENTI…]` esegue il comando in una nuova scheda, nella cartella da cui è lanciato (o in quella di `--workdir`), come Konsole e gli altri terminali; la scheda resta aperta quando il comando finisce. Accetta anche `-x`, `--execute` e `--`, e un solo argomento con spazi (`-e "ls -l | head"`) come riga della shell. Così SiC-tty funziona come terminale predefinito di KDE, anche per KRunner e per le app che aprono comandi nel terminale.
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

## Installazione

Fedora 45 o successive, dal mio COPR:

```sh
sudo dnf copr enable kasull/chaotic-moissanite
sudo dnf install sic-tty
```

Lo spec è in [`packaging/sic-tty.spec`](packaging/sic-tty.spec).

## Sviluppo

Go 1.27.3 o successivo.

```sh
go tool mygo dev     # build di sviluppo che si ricompila a ogni modifica
go tool mygo build   # pacchetto in build/
go test ./...
```

Le impostazioni stanno in `~/.config/sic-tty/state.json`; lingua, stile, trasparenza e pulsanti della finestra in `~/.config/chiyukiappsrc`, nel gruppo `[App][sic-tty]`.

## Limiti noti

- "Tieni sopra" su KDE Wayland esegue l'azione di KWin "Window Above Other Windows" (via D-Bus, come la sua scorciatoia): lo stato del pulsante è quello che SiC-tty ricorda, e non segue un cambio fatto dal menu di KWin.
- La cartella corrente arriva dalla shell (OSC 7): fish la manda da sé; per bash e zsh SiC-tty imposta `VTE_VERSION` così che `vte.sh` di Fedora/Ubuntu la mandi.
- SSH non legge `~/.ssh/config` né `~/.ssh/known_hosts`: gli host si aggiungono dalla barra.

## MyGo modificato

`third_party/mygo` è una copia di MyGo v0.7.3 con una piccola patch al plugin del terminale (menu contestuale composto dall'app e disegnato con l'aspetto di Plasma, icone sulle voci, elenco dei comandi), usata con il `replace` di `go.mod`. Dettagli e istruzioni per aggiornarla in `third_party/README.md`.

## Icona

La gemma "radiant" disegnata per SiC-tty in `../../Chiyuki Look & Feel/icons/sic-tty` (sorgente `assets/icons/icon.svg`).

## Licenza

MIT, vedi `LICENSE`. Le icone dei sistemi sono di Dashboard Icons (Apache-2.0, `assets/os`).
