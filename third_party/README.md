# third_party

## mygo

Copia di [MyGo](https://github.com/egoist/mygo) v0.7.3 (MIT), usata al posto
del modulo originale con il `replace` di `go.mod`. Ne mancano le parti che
SiC-tty non compila: `website`, `docs`, `examples`, `packages`.

La patch di SiC-tty è in `patches/mygo-sictty.patch`:

- `ui.MenuItem.Icon` e `Image`: icone sulle voci dei menu disegnati da MyGo
  (`PopoverMenu`);
- `ui.PopoverMenuLook`: l'aspetto di quei menu (colori, evidenziazione con
  bordo, raggi, larghezza, altezza delle voci), che SiC-tty prende dallo
  schema colori di KDE;
- `Options.ContextMenu` e `Options.DrawnMenu` del terminale: l'app compone
  il menu contestuale (con `MenuItems` per Copia, Incolla, Seleziona tutto
  e Pulisci, nell'ordine che vuole) e lo fa disegnare da MyGo;
- `Terminal.Commands(n)`: gli ultimi comandi con il loro output, dai
  prompt semantici (OSC 133) che libghostty-vt registra su righe e celle;
  nel binding `internal/vt/semantic.go` legge quei dati.

Per aggiornare MyGo: copiare la nuova versione qui (senza le cartelle sopra),
riapplicare la patch (`patch -p1 -d mygo < patches/mygo-sictty.patch`)
e cambiare la versione in `go.mod`. Se MyGo accoglie la patch, la copia e il
`replace` si possono togliere.
