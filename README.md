# SysInfo CLI

A simple Go-based CLI tool to display system information and environment variables.

## Commands

```bash
sysinfocli systeminfo   # Display OS, CPU, Go version, etc.
sysinfocli envinfo      # Show environment variables from .env

Run directly:-
go run . systeminfo

or build binary:-
go build -o sysinfocli.exe
.\sysinfocli.exe envinfo
