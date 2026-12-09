package main

import (
	"fmt"

	"github.com/fibegg/sdk/fibe"
	"github.com/spf13/cobra"
)

func hostsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "hosts",
		Aliases: []string{"host"},
		Short:   "Manage Hosts (SSH Docker servers)",
		Long: `Manage Fibe Hosts: SSH-connected Docker servers that run your Playgrounds.

SUBCOMMANDS:
  list                            List all Hosts
  get <id-or-name>                Show Host details
  create                          Create a new Host
  update <id-or-name>             Update Host settings
  delete <id-or-name>             Delete a Host
  generate-ssh-key <id-or-name>   Generate an SSH key pair
  test-connection <id-or-name>    Test the SSH connection
  autoconnect-token               Generate a short-lived autoconnect token`,
	}

	cmd.AddCommand(hostListCmd(), hostGetCmd(), hostCreateCmd(), hostUpdateCmd(), hostDeleteCmd(), hostSSHKeyCmd(), hostTestCmd(), hostAutoconnectCmd())
	return cmd
}

func hostListCmd() *cobra.Command {
	var query, status, name, sort, createdAfter, createdBefore string
	cmd := &cobra.Command{
		Use: "list", Short: "List all Hosts",
		Long: `List all Hosts accessible to the authenticated account.

FILTERS:
  -q, --query           Search across name and host address (substring match)
  --status              Filter by exact status: active, disabled, error
  --name                Filter by name (substring match)

DATE RANGE:
  --created-after       Show items created on or after this date (ISO 8601)
  --created-before      Show items created on or before this date (ISO 8601)

SORTING:
  --sort                Sort results. Format: {column}_{direction}
                        Columns: created_at, updated_at, name
                        Direction: asc, desc
                        Default: created_at_desc

OUTPUT:
  Columns: ID, NAME, HOST, STATUS
  Use --output json for full details.

EXAMPLES:
  fibe hosts list
  fibe hosts list -q "prod" --status active
  fibe hosts list --sort name_asc -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.HostListParams{}
			if query != "" {
				params.Q = query
			}
			if status != "" {
				params.Status = status
			}
			if name != "" {
				params.Name = name
			}
			if createdAfter != "" {
				params.CreatedAfter = createdAfter
			}
			if createdBefore != "" {
				params.CreatedBefore = createdBefore
			}
			if sort != "" {
				params.Sort = sort
			}
			if flagPage > 0 {
				params.Page = flagPage
			}
			if flagPerPage > 0 {
				params.PerPage = flagPerPage
			}
			mqs, err := c.Hosts.List(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(mqs)
				return nil
			}
			headers := []string{"ID", "NAME", "HOST", "STATUS"}
			rows := make([][]string, len(mqs.Data))
			for i, m := range mqs.Data {
				rows[i] = []string{fmtInt64(m.ID), m.Name, m.Host, m.Status}
			}
			outputTable(headers, rows)
			return nil
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Search across name and host address")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (active, disabled, error)")
	cmd.Flags().StringVar(&name, "name", "", "Filter by name (substring)")
	cmd.Flags().StringVar(&createdAfter, "created-after", "", "Filter: created on or after date (ISO 8601)")
	cmd.Flags().StringVar(&createdBefore, "created-before", "", "Filter: created on or before date (ISO 8601)")
	cmd.Flags().StringVar(&sort, "sort", "", "Sort order (e.g. created_at_desc, updated_at_desc, name_asc)")
	return cmd
}

func hostGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id-or-name>", Short: "Show Host details", Args: cobra.ExactArgs(1),
		Long: "Get detailed information about a Host.\n\nEXAMPLES:\n  fibe hosts get 2",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			host, err := c.Hosts.GetByIdentifier(ctx(), args[0])
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(host)
				return nil
			}
			fmt.Printf("ID:     %d\nName:   %s\nHost:   %s:%d\nUser:   %s\nStatus: %s\n", host.ID, host.Name, host.Host, host.Port, host.User, host.Status)
			return nil
		},
	}
}

func hostCreateCmd() *cobra.Command {
	var name, host, user, sshKey, status, dnsProvider, tlsCertificateSource, tlsCertificatePEM, tlsPrivateKeyPEM string
	var port int
	var httpsEnabled, acmeHTTPPassthrough bool
	cmd := &cobra.Command{
		Use: "create", Short: "Create a new Host",
		Long: `Register an SSH-accessible Docker Host for running Playgrounds.

REQUIRED FLAGS:
  --name                     Host name
  --host                     SSH hostname or IP address
  --user                     SSH username
  --ssh-key                  SSH private key content

OPTIONAL FLAGS:
  --port                     SSH port (defaults to 22)
  --status                   Initial status: active, disabled, or error
  --https-enabled            Enable or disable HTTPS routing
  --acme-http-passthrough    Pass ACME HTTP challenges through to the Host
  --tls-certificate-source   TLS certificate source: automatic or provided
  --tls-certificate-pem      Provided TLS certificate in PEM format
  --tls-private-key-pem      Provided TLS private key in PEM format
  --dns-provider             DNS provider name for wildcard TLS certificates

EXAMPLES:
  fibe hosts create --name prod --host 10.0.1.5 --port 22 --user deploy --ssh-key "$(cat ~/.ssh/id_ed25519)"` + generateSchemaDoc(&fibe.HostCreateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.HostCreateParams{Port: port}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = name
			}
			if cmd.Flags().Changed("host") {
				params.Host = host
			}
			if cmd.Flags().Changed("port") {
				params.Port = port
			}
			if cmd.Flags().Changed("user") {
				params.User = user
			}
			if cmd.Flags().Changed("ssh-key") {
				params.SSHPrivateKey = sshKey
			}
			if cmd.Flags().Changed("status") {
				params.Status = &status
			}
			if cmd.Flags().Changed("https-enabled") {
				params.HttpsEnabled = &httpsEnabled
			}
			if cmd.Flags().Changed("acme-http-passthrough") {
				params.AcmeHttpPassthrough = &acmeHTTPPassthrough
			}
			if cmd.Flags().Changed("tls-certificate-source") {
				params.TlsCertificateSource = &tlsCertificateSource
			}
			if cmd.Flags().Changed("tls-certificate-pem") {
				params.TlsCertificatePEM = &tlsCertificatePEM
			}
			if cmd.Flags().Changed("tls-private-key-pem") {
				params.TlsPrivateKeyPEM = &tlsPrivateKeyPEM
			}
			if cmd.Flags().Changed("dns-provider") {
				params.DnsProvider = &dnsProvider
			}

			if params.Name == "" {
				return fmt.Errorf("required field 'name' not set")
			}
			if params.Host == "" {
				return fmt.Errorf("required field 'host' not set")
			}
			if params.User == "" {
				return fmt.Errorf("required field 'user' not set")
			}
			if params.SSHPrivateKey == "" {
				return fmt.Errorf("required field 'ssh-key' not set")
			}

			host, err := c.Hosts.Create(ctx(), params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(host)
				return nil
			}
			fmt.Printf("Created host %d (%s)\n", host.ID, host.Name)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Host name (required)")
	cmd.Flags().StringVar(&host, "host", "", "SSH hostname or IP address (required)")
	cmd.Flags().IntVar(&port, "port", 22, "SSH port")
	cmd.Flags().StringVar(&user, "user", "", "SSH username (required)")
	cmd.Flags().StringVar(&sshKey, "ssh-key", "", "SSH private key content (required)")
	cmd.Flags().StringVar(&status, "status", "", "Initial status (active, disabled, error)")
	cmd.Flags().BoolVar(&httpsEnabled, "https-enabled", true, "Enable or disable HTTPS routing (only sent when explicitly passed)")
	cmd.Flags().BoolVar(&acmeHTTPPassthrough, "acme-http-passthrough", false, "Pass ACME HTTP challenges through to the Host")
	cmd.Flags().StringVar(&tlsCertificateSource, "tls-certificate-source", "", "TLS certificate source: automatic or provided")
	cmd.Flags().StringVar(&tlsCertificatePEM, "tls-certificate-pem", "", "Provided TLS certificate PEM")
	cmd.Flags().StringVar(&tlsPrivateKeyPEM, "tls-private-key-pem", "", "Provided TLS private key PEM")
	cmd.Flags().StringVar(&dnsProvider, "dns-provider", "", "DNS provider name")
	return cmd
}

func hostUpdateCmd() *cobra.Command {
	var name, status, dnsProvider, tlsCertificateSource, tlsCertificatePEM, tlsPrivateKeyPEM string
	var httpsEnabled, acmeHTTPPassthrough bool
	cmd := &cobra.Command{
		Use: "update <id-or-name>", Short: "Update Host settings", Args: cobra.ExactArgs(1),
		Long: `Update a Host's configuration parameters.

OPTIONAL FLAGS:
  --name                     New Host name
  --status                   New status: active, disabled, or error
  --https-enabled            Enable or disable HTTPS routing
  --acme-http-passthrough    Pass ACME HTTP challenges through to the Host
  --tls-certificate-source   TLS certificate source: automatic or provided
  --tls-certificate-pem      Provided TLS certificate in PEM format
  --tls-private-key-pem      Provided TLS private key in PEM format
  --dns-provider             DNS provider name

EXAMPLES:
  fibe hosts update prod --status disabled
  fibe hosts update prod --https-enabled=true --tls-certificate-source automatic` + generateSchemaDoc(&fibe.HostUpdateParams{}),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.HostUpdateParams{}
			if err := applyFromFile(params); err != nil {
				return err
			}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("status") {
				params.Status = &status
			}
			if cmd.Flags().Changed("https-enabled") {
				params.HttpsEnabled = &httpsEnabled
			}
			if cmd.Flags().Changed("acme-http-passthrough") {
				params.AcmeHttpPassthrough = &acmeHTTPPassthrough
			}
			if cmd.Flags().Changed("tls-certificate-source") {
				params.TlsCertificateSource = &tlsCertificateSource
			}
			if cmd.Flags().Changed("tls-certificate-pem") {
				params.TlsCertificatePEM = &tlsCertificatePEM
			}
			if cmd.Flags().Changed("tls-private-key-pem") {
				params.TlsPrivateKeyPEM = &tlsPrivateKeyPEM
			}
			if cmd.Flags().Changed("dns-provider") {
				params.DnsProvider = &dnsProvider
			}
			host, err := c.Hosts.UpdateByIdentifier(ctx(), args[0], params)
			if err != nil {
				return err
			}
			if effectiveOutput() != "table" {
				outputJSON(host)
				return nil
			}
			fmt.Printf("Updated host %d\n", host.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New Host name")
	cmd.Flags().StringVar(&status, "status", "", "New status (active, disabled, error)")
	cmd.Flags().BoolVar(&httpsEnabled, "https-enabled", true, "Enable or disable HTTPS routing (only sent when explicitly passed)")
	cmd.Flags().BoolVar(&acmeHTTPPassthrough, "acme-http-passthrough", false, "Pass ACME HTTP challenges through to the Host")
	cmd.Flags().StringVar(&tlsCertificateSource, "tls-certificate-source", "", "TLS certificate source: automatic or provided")
	cmd.Flags().StringVar(&tlsCertificatePEM, "tls-certificate-pem", "", "Provided TLS certificate PEM")
	cmd.Flags().StringVar(&tlsPrivateKeyPEM, "tls-private-key-pem", "", "Provided TLS private key PEM")
	cmd.Flags().StringVar(&dnsProvider, "dns-provider", "", "DNS provider name")
	return cmd
}

func hostDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id-or-name>", Short: "Delete a Host", Args: cobra.ExactArgs(1),
		Long: "Delete a Host. Fails if active Playgrounds still exist on the Host.\n\nEXAMPLES:\n  fibe hosts delete 2",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			if err := c.Hosts.DeleteByIdentifier(ctx(), args[0]); err != nil {
				return err
			}
			fmt.Printf("Host %s deleted\n", args[0])
			return nil
		},
	}
}

func hostSSHKeyCmd() *cobra.Command {
	return &cobra.Command{
		Use: "generate-ssh-key <id-or-name>", Short: "Generate SSH key pair for a Host", Args: cobra.ExactArgs(1),
		Long: "Generate a new SSH key pair for a Host and print the public key to add to its authorized_keys.\n\nEXAMPLES:\n  fibe hosts generate-ssh-key 2",
		RunE: func(cmd *cobra.Command, args []string) error {
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("generating SSH key for host " + args[0] + "...")
			defer progress.Stop()
			c := newClient(fibe.WithProgress(progress.Progress("generating SSH key for host " + args[0])))
			result, err := c.Hosts.GenerateSSHKeyByIdentifier(ctx(), args[0])
			progress.Stop()
			if err != nil {
				return err
			}
			fmt.Println(result.PublicKey)
			return nil
		},
	}
}

func hostTestCmd() *cobra.Command {
	return &cobra.Command{
		Use: "test-connection <id-or-name>", Short: "Test SSH connection to a Host", Args: cobra.ExactArgs(1),
		Long: "Test the SSH connection to a Host.\n\nEXAMPLES:\n  fibe hosts test-connection 2",
		RunE: func(cmd *cobra.Command, args []string) error {
			progress := newStatusLine(cmd.ErrOrStderr(), statusLineOptions{})
			progress.Start("testing connection to host " + args[0] + "...")
			defer progress.Stop()
			c := newClient(fibe.WithProgress(progress.Progress("testing connection to host " + args[0])))
			result, err := c.Hosts.TestConnectionByIdentifier(ctx(), args[0])
			progress.Stop()
			if err != nil {
				return err
			}
			if result.Success {
				fmt.Println("Connection successful")
			} else {
				fmt.Printf("Connection failed: %s\n", result.Error)
			}
			return nil
		},
	}
}

func hostAutoconnectCmd() *cobra.Command {
	var email, hostDomain, ip, sslMode, dnsProvider string
	cmd := &cobra.Command{
		Use: "autoconnect-token", Short: "Generate a Host autoconnect token",
		Long: `Generate a short-lived autoconnect token for Host setup.

The token is valid for 5 minutes and can be used with the Host setup script.
All flags are optional: omitted values are detected or prompted by the script,
and an omitted --host-domain defaults to <address>.sslip.io. Use the global
--domain flag to select the Fibe API server.

OPTIONAL FLAGS:
  --email          Contact email for TLS certificates
  --host-domain    Root domain for the Host (defaults to <address>.sslip.io)
  --ip             Host SSH hostname or IPv4 address
  --ssl-mode       SSL mode: http or https (default: https)
  --dns-provider   DNS provider name for wildcard TLS certificates

EXAMPLES:
  fibe hosts autoconnect-token --email admin@example.com --host-domain app.example.com --ip 10.0.1.5`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			params := &fibe.AutoconnectTokenParams{}
			if email != "" {
				params.Email = email
			}
			if hostDomain != "" {
				params.Domain = hostDomain
			}
			if ip != "" {
				params.IP = ip
			}
			if sslMode != "" {
				params.SSLMode = sslMode
			}
			if dnsProvider != "" {
				params.DnsProvider = dnsProvider
			}
			result, err := c.Hosts.AutoconnectToken(ctx(), params)
			if err != nil {
				return err
			}
			fmt.Println(result.Token)
			return nil
		},
	}
	cmd.Flags().StringVar(&email, "email", "", "Contact email for TLS certificates")
	cmd.Flags().StringVar(&hostDomain, "host-domain", "", "Root domain for the Host (defaults to <address>.sslip.io)")
	cmd.Flags().StringVar(&ip, "ip", "", "Host SSH hostname or IPv4 address")
	cmd.Flags().StringVar(&sslMode, "ssl-mode", "", "SSL mode: http or https (default: https)")
	cmd.Flags().StringVar(&dnsProvider, "dns-provider", "", "DNS provider name for wildcard TLS certificates")
	return cmd
}
