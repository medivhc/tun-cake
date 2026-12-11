module github.com/medivhc/tun-cake

go 1.23.1

require (
	golang.zx2c4.com/wireguard v0.0.0-20211209221555-9c9e7e272434
	medivhc/tracekit v0.0.0-00010101000000-000000000000
)

require (
	golang.org/x/net v0.0.0-20211111083644-e5c967477495 // indirect
	golang.org/x/sys v0.0.0-20211110154304-99a53858aa08 // indirect
	golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224 // indirect
)

replace medivhc/tracekit => ./third_party/tracekit
