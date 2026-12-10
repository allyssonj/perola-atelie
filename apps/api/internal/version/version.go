// Package version expõe a versão do binário, definida na compilação.
package version

// Version é preenchida com -ldflags "-X .../internal/version.Version=1.2.3".
var Version = "dev"
