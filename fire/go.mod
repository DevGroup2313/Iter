module iter/fire

go 1.25.0

toolchain go1.27.5

require (
	golang.org/x/sys v0.43.0
	golang.zx2c4.com/wireguard v0.0.0-20261024220952-b3bc704ef0ee
	iter v0.0.0
)

require (
	golang.org/x/crypto v0.50.0 // indirect
	golang.org/x/net v0.53.0 // indirect
	golang.zx2c4.com/wintun v0.0.0-20230126152724-0fa3db229ce2 // indirect
)

replace iter => ../core
