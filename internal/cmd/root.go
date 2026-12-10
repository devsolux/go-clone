package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var (
	Open        bool
	Serve       bool
	ServePort   int
	UserAgent   string
	ProxyString string
	Cookies     []string

	rootCmd = &cobra.Command{
		Use:   "go-clone <url>",
		Short: "Clone a website — fast and simple!",
		Long:  `go-clone saves a web page and the stylesheets, scripts, and images referenced directly by its HTML. Open the saved page in your browser or preview it with a local server.`,
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Print the usage if no args are passed
			if len(args) < 1 {
				return cmd.Usage()
			}
			// Use the command context so Ctrl+C cancels in-flight work
			return cloneSite(cmd.Context(), args)
		},
	}
)

// Execute the clone command
func Execute() {
	// Avoid printing usage twice on errors
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true

	// Persistent Flags
	pf := rootCmd.PersistentFlags()
	pf.BoolVarP(&Open, "open", "o", false, "Automatically open the saved site in the default browser")
	pf.BoolVarP(&Serve, "serve", "s", false, "Preview the saved site on a local HTTP server")
	pf.IntVarP(&ServePort, "servePort", "P", 5000, "Local preview port (0 selects an available port)")
	pf.StringVarP(&ProxyString, "proxy_string", "p", "", "HTTP, HTTPS, or SOCKS5 proxy URL")
	pf.StringVarP(&UserAgent, "user_agent", "u", "", "Custom User-Agent header")
	rootCmd.Flags().StringSliceVarP(&Cookies, "cookie", "C", nil, "Pre-set these cookies")

	// Provide a cancellable root context for all commands (Ctrl+C)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Execute the command
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		log.Fatal(err)
	}
}
