module sictty

go 1.27.3

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/Kasull-454/libchiyuki v0.3.0
	github.com/ebitengine/purego v0.11.1
	github.com/egoist/mygo v0.7.3
	golang.org/x/crypto v0.58.0
)

require (
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

replace github.com/egoist/mygo => ./third_party/mygo

replace github.com/Kasull-454/libchiyuki => ../../libchiyuki
