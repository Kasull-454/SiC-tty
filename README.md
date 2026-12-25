# SiC-tty

> [!WARNING]
> **AI slop, per uso personale.** Il codice l'ha scritto quasi tutto un modello di intelligenza
> artificiale, seguendo le mie indicazioni. L'app è fatta per il mio PC (Fedora, KDE Plasma 6) e non
> ha garanzie: niente supporto, niente roadmap, può cambiare o sparire. Se la usi, fallo a tuo rischio.

Un terminale per KDE (e altri desktop Linux) con interfaccia nativa MyGo e l'emulatore di Ghostty (libghostty-vt): schede in una barra laterale espandibile a sinistra, host SSH salvati, distrobox integrato, i colori di Konsole e una vasta scelta di temi.

Nasce da [sshgo](https://github.com/rzh0504/sshgo) (MIT), da cui riprende aspetto, palette, impostazioni e pulsanti della finestra. La copia di riferimento di sshgo è in `../sshgo`.


## Versione testing (branch `testing`)

Questa è la versione di prova, **SiC-tty Testing**: le finestre sono di kiriGO, lo strato simil-Kirigami di libchiyuki, nello stile scelto per le app libchiyuki (Breeze, Darkly, Aurora: `Style=` di `chiyukiappsrc`, o kiriGO-cfg), traslucide dove lo stile lo è.

- **Finestra principale:** il cassetto di kiriGO fa da barra laterale, con le schede, gli host SSH e i distrobox; il clic destro su una voce apre il suo menu, il pulsante in fondo la riduce alle icone (anche Ctrl+Maiusc+B), e a finestra stretta si apre sopra il terminale. La pagina è il terminale della scheda scelta, con il suo nome e il "+" nell'intestazione.
- **Impostazioni:** il cassetto elenca le sezioni, la pagina è il modulo di kiriGO. L'opacità non è un'impostazione di SiC-tty: la decide lo stile.
- **Accanto a quella stabile:** comando `sic-tty-testing`, sua voce nel menu, impostazioni in `~/.config/sic-tty-testing` (al primo avvio copiate da `~/.config/sic-tty`). Le password degli host sono in comune, nel portachiavi.
- Pacchetto COPR: `packaging/sic-tty-testing.spec`.

## Funzioni

- **Schede a sinistra**: ogni scheda mostra il titolo del programma e la cartella corrente; clic destro per duplicare, riavviare, spostare o chiudere. La barra si nasconde con Ctrl+Maiusc+B e si allarga trascinandone il bordo. In alto a sinistra ci sono il pulsante del pannello e quello del menu della finestra di KWin (l'ordine si inverte in Impostazioni → Aspetto); con il pannello aperto, dopo di loro, la puntina lo blocca: resta aperto accanto al terminale, che gli fa spazio, invece di chiudersi quando scegli una scheda.
- **SSH**: host salvati nella sezione SSH della barra (icona del sistema, indirizzo, pallino se connesso); un clic apre una scheda connessa. Client SSH integrato, ripreso da sshgo: password, chiave privata (con passphrase) o agent SSH; password e passphrase nel portachiavi di sistema; chiavi degli host fidate in `~/.config/sic-tty/known_hosts`, con richiesta di conferma per una chiave nuova o cambiata. Al primo avvio SiC-tty riprende gli host di sshgo, le loro password salvate e le chiavi fidate. Le schede SSH riaperte all'avvio si connettono quando le selezioni.
- **Distrobox**: elenco dei container con stato (fermo, in avvio, in esecuzione) e icona del sistema; un clic apre una shell nel container, nella cartella della scheda attuale. Dal menu "+" o dalla sezione Distrobox: nuovo distrobox (nome e immagine, la creazione gira in una scheda), ferma, rimuovi. Opzione per fermare un distrobox quando si chiude la sua ultima scheda.
- **Colori** (Impostazioni → Aspetto): "Segui Konsole" prende lo schema del profilo di Konsole scelto; "Tema" apre la galleria con gli 8 temi di sshgo, tutti gli schemi `.colorscheme` di Konsole trovati e gli oltre 600 temi di Ghostty con ricerca. Con un tema di Konsole o Ghostty l'aspetto chiaro/scuro segue il tema.
- **Trasparenza** (Impostazioni → Aspetto → Opacità delle finestre): sotto il 100% le finestre diventano traslucide e KWin le sfoca dietro, con la stessa forza dell'effetto Sfocatura di KWin usata da Plasma e da kiriGO (pacchetto `glass` di libchiyuki). Se l'effetto è spento, l'opacità resta almeno al 90%, perché il testo resti leggibile.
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

Le impostazioni stanno in `~/.config/sic-tty/state.json`.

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
