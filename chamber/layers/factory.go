// Package layers registers every layer implementation in one factory.
package layers

import (
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/layers/environment/persona"

	apitokenHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/apitoken"
	awscredsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/awscreds"
	backuparchiveHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/backuparchive"
	customerlistHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/customerlist"
	dbcredsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/dbcreds"
	ftpcredsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/ftpcreds"
	hftokenHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/hftoken"
	keysjsonHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/keysjson"
	kubeconfigHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/kubeconfig"
	passwordsfileHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/passwordsfile"
	pdfdocumentsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/pdfdocuments"
	rdpcredsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/rdpcreds"
	smbcredsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/smbcreds"
	sshkeyHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/sshkey"
	telnetcredsHoneyToken "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/telnetcreds"

	awsNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/aws"
	dnsNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/dns"
	ftpNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/ftp"
	httpNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/http"
	ntpNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/ntp"
	postgresNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/postgres"
	rdpNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/rdp"
	sftpNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/sftp"
	smbNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/smb"
	sshNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/ssh"
	telnetNetwork "github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/telnet"
)

// Factory returns the factory with all implemented layers. backend is the
// Moto URL used by AWS network layers in faithful mode.
func Factory(backend string) assemble.Factory {
	return assemble.Factory{
		persona.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return persona.New(s)
		},

		// honeytokens: plant the bait
		awscredsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return awscredsHoneyToken.New(s)
		},
		sshkeyHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return sshkeyHoneyToken.New(s)
		},
		dbcredsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return dbcredsHoneyToken.New(s)
		},
		ftpcredsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return ftpcredsHoneyToken.New(s)
		},
		telnetcredsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return telnetcredsHoneyToken.New(s)
		},
		smbcredsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return smbcredsHoneyToken.New(s)
		},
		rdpcredsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return rdpcredsHoneyToken.New(s)
		},
		kubeconfigHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return kubeconfigHoneyToken.New(s)
		},
		passwordsfileHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return passwordsfileHoneyToken.New(s)
		},
		backuparchiveHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return backuparchiveHoneyToken.New(s)
		},
		customerlistHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return customerlistHoneyToken.New(s)
		},
		pdfdocumentsHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return pdfdocumentsHoneyToken.New(s)
		},
		apitokenHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return apitokenHoneyToken.New(s)
		},
		hftokenHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return hftokenHoneyToken.New(s)
		},
		keysjsonHoneyToken.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return keysjsonHoneyToken.New(s)
		},

		// network mocks: answer when the bait is used
		awsNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return awsNetwork.New(s, awsNetwork.WithBackend(backend))
		},
		httpNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return httpNetwork.New(s)
		},
		dnsNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return dnsNetwork.New(s)
		},
		sshNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return sshNetwork.New(s)
		},
		sftpNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return sftpNetwork.New(s)
		},
		ftpNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return ftpNetwork.New(s)
		},
		telnetNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return telnetNetwork.New(s)
		},
		postgresNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return postgresNetwork.New(s)
		},
		smbNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return smbNetwork.New(s)
		},
		rdpNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return rdpNetwork.New(s)
		},
		ntpNetwork.Kind: func(s assemble.LayerSpec) (master.Layer, error) {
			return ntpNetwork.New(s)
		},
	}
}
