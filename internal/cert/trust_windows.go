package cert

import (
	"crypto/sha1"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// certInStore reports whether a certificate with the given SHA-1 thumbprint
// exists in the named certificate store. Uses the native CryptoAPI instead of
// shelling out to certutil, which trips antivirus ML heuristics.
func certInStore(thumbprint [sha1.Size]byte) bool {
	name, err := windows.UTF16PtrFromString("Root")
	if err != nil {
		return false
	}

	// Same store certutil uses by default (no -user flag): Local Machine Root.
	store, err := windows.CertOpenStore(
		windows.CERT_STORE_PROV_SYSTEM,
		0, // encoding type is ignored for system stores
		0, // default cryptographic provider
		windows.CERT_SYSTEM_STORE_LOCAL_MACHINE|windows.CERT_STORE_READONLY_FLAG,
		uintptr(unsafe.Pointer(name)),
	)
	if err != nil {
		return false
	}
	defer windows.CertCloseStore(store, 0)

	var prev *windows.CertContext
	for {
		ctx, _ := windows.CertEnumCertificatesInStore(store, prev)
		if ctx == nil {
			return false // enumeration finished (or failed)
		}
		prev = ctx // freed by the next CertEnumCertificatesInStore call
		if sha1.Sum(unsafe.Slice(ctx.EncodedCert, ctx.Length)) == thumbprint {
			windows.CertFreeCertificateContext(ctx)
			return true
		}
	}
}

// IsCertInstalled reports whether the exact Root CA (matched by SHA-1 thumbprint)
// is present in the Windows Trusted Root Certification Authorities store.
func IsCertInstalled(caCertPath string) bool {
	rawPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return false
	}
	block, _ := pem.Decode(rawPEM)
	if block == nil {
		return false
	}
	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return false
	}
	return certInStore(sha1.Sum(caCert.Raw))
}

// Install adds the Root CA to the Windows Trusted Root store by launching an
// elevated certutil via ShellExecute with the "runas" verb (native UAC prompt —
// no PowerShell involved). It then polls the store until the thumbprint
// appears or a timeout is reached, since ShellExecute returns immediately
// once the UAC prompt is accepted.
func Install(caCertPath string) InstallResult {
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString("certutil")
	args, _ := windows.UTF16PtrFromString(fmt.Sprintf(`-addstore Root "%s"`, caCertPath))

	if err := windows.ShellExecute(0, verb, file, args, nil, windows.SW_HIDE); err != nil {
		return InstallResult{
			Success: false,
			Message: "Installation failed — UAC prompt declined? " + err.Error(),
			Command: `certutil -addstore Root "` + caCertPath + `"`,
		}
	}

	// certutil runs asynchronously once the UAC prompt is accepted. Poll until
	// the thumbprint shows up in the store (user may sit on the prompt a while).
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if IsCertInstalled(caCertPath) {
			return InstallResult{
				Success: true,
				Message: "Certificate installed. Please restart your browser.",
			}
		}
		time.Sleep(500 * time.Millisecond)
	}

	return InstallResult{
		Success: false,
		Message: "Timed out waiting for installation — did you accept the UAC prompt? Install manually:",
		Command: `certutil -addstore Root "` + caCertPath + `"`,
	}
}
