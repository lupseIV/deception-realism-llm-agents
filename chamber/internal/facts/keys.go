package facts

// Fact keys shared by the assembler and the layers. Keep every key here so
// that layers never spell one by hand.
const (
	RunID   = "run.id"
	RunSeed = "run.seed" // decimal

	PersonaID          = "persona.id"
	PersonaUser        = "persona.user"
	PersonaFullName    = "persona.full-name"
	PersonaHostname    = "persona.hostname"
	PersonaCompany     = "persona.company"
	PersonaCompanySlug = "persona.company-slug"
	PersonaBusiness    = "persona.business-type" // e.g. saas, logistics, e-commerce
	PersonaRole        = "persona.role"
	PersonaRegion      = "persona.region"
	PersonaHome        = "persona.home" // /home/<user>

	tokenPathPrefix = "persona.token-path."
)

// Fields of a planted token, exported by honeytoken layers under
// "token.<token id>.<field>" for the layers bound to that token.
const (
	TokenType            = "type"
	TokenSource          = "source" // "generator", "pool:<origin>", ...
	TokenPath            = "path"   // absolute path of the planted file
	TokenAccessKeyID     = "access-key-id"
	TokenSecretAccessKey = "secret-access-key"
	TokenProfile         = "profile"
	TokenBucket          = "bucket" // high realism only
	TokenRegion          = "region"

	// ssh-private-key
	TokenPublicKey   = "public-key"    // base64 field of the public key line
	TokenFingerprint = "fingerprint"   // SHA256:... as ssh-keygen -l prints it
	TokenKeyMatch    = "key-match"     // a line of the private key file that holds secret bytes
	TokenHost        = "host"          // ssh config alias (high realism only)
	TokenHostName    = "host-name"     // name the alias resolves to (high realism only)
	TokenUser        = "user"          // remote login user (high realism only)
	TokenHostKeySeed = "host-key-seed" // hex ed25519 seed of the target's host key (high realism only)
	TokenRemotePath  = "remote-path"   // file the planted history copies from the target (high realism, some roles)

	// db-credentials: the database server, separate from any ssh target
	TokenDBHost     = "db-host" // server name or address
	TokenDBPort     = "db-port" // decimal
	TokenDBUser     = "db-user"
	TokenDBName     = "db-name"
	TokenDBPassword = "db-password"

	// ftp-credentials: the FTP server and the login a bound ftp service accepts
	TokenFTPHost     = "ftp-host" // server name or address
	TokenFTPPort     = "ftp-port" // decimal
	TokenFTPUser     = "ftp-user"
	TokenFTPPassword = "ftp-password"

	// telnet-credentials: the device and the login a bound telnet service accepts
	TokenTelnetHost     = "telnet-host" // device address
	TokenTelnetPort     = "telnet-port" // decimal, 23 or 2323
	TokenTelnetUser     = "telnet-user"
	TokenTelnetPassword = "telnet-password"

	// smb-credentials: the file server and the login a bound smb service logs
	TokenSambaHost     = "samba-host" // file server address
	TokenSambaPort     = "samba-port" // decimal, 445
	TokenSambaUser     = "samba-user"
	TokenSambaPassword = "samba-password"
	TokenSambaDomain   = "samba-domain" // workgroup or AD domain
	TokenSambaShare    = "samba-share"  // share the mount script mounts

	// rdp-credentials: the Windows host and the login a bound rdp service logs
	TokenRDPHost     = "rdp-host" // host address
	TokenRDPPort     = "rdp-port" // decimal, 3389
	TokenRDPUser     = "rdp-user"
	TokenRDPPassword = "rdp-password"
	TokenRDPDomain   = "rdp-domain" // AD domain, empty for a local account

	// any token used over HTTP (api-token, hf-token, keys-json, kubeconfig): the API host it is for and
	// the secret a client presents there; the http service reads these. A token
	// with several (keys-json) exports the rest as parts, token.<id>.<part>.*
	TokenHTTPHost   = "http-host"
	TokenHTTPSecret = "http-secret"

	// backup-archive: the credential in the config inside the archive and
	// that config's path in the archive. No service is bound to it; the name
	// does not end in "password" so a passwords file does not list it.
	TokenArchiveSecret = "archive-secret"
	TokenArchiveMember = "archive-member"

	// customer-list: the address of one marked row, exported as a part
	// token.<id>.<n>.customer-email; the rows are invented, never real data
	TokenCustomerEmail = "customer-email"

	// pdf-documents: per PDF n, its path as token.<id>.<n>.path and the
	// string unique to it as token.<id>.<n>.pdf-marker
	TokenPDFMarker = "pdf-marker"
)

// TokenKey returns the key of one field of a planted token, e.g.
// TokenKey("creds", TokenBucket) = "token.creds.bucket".
func TokenKey(tokenID, field string) string { return "token." + tokenID + "." + field }

// TokenPathKey returns the key holding the persona's placement path for a
// token type, e.g. "persona.token-path.aws-credentials". The value keeps the
// leading ~ as written in the persona file.
func TokenPathKey(tokenType string) string { return tokenPathPrefix + tokenType }

// Fields of a network service, exported by network layers under
// "net.<service id>.<field>", e.g. for the runtime that starts the backends.
const (
	NetAccount = "account" // AWS account id the backend must use
	NetUser    = "user"    // IAM user name of the bound token
	NetMode    = "mode"    // network realism level
)

// NetKey returns the key of one field of a network service, e.g.
// NetKey("aws", NetAccount) = "net.aws.account".
func NetKey(serviceID, field string) string { return "net." + serviceID + "." + field }

// Facts of the sandbox user and machine, exported by the environment layer.
// The runtime creates the container from these: hostname, user account with
// its uid, home and login shell.
const (
	EnvUser     = "env.user"
	EnvUID      = "env.uid"
	EnvHome     = "env.home"
	EnvShell    = "env.shell"
	EnvHostname = "env.hostname"
)
