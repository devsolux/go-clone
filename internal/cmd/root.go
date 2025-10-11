package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"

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
		Long:  `go-clone downloads a website to a local folder, grabbing HTML, CSS, JS, images and other assets while preserving the original site’s relative link structure. Open any saved page in your browser and navigate the mirrored site just like the live version.`,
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
	pf.BoolVarP(&Serve, "serve", "s", false, "Serve the generated files using Echo")
	pf.IntVarP(&ServePort, "servePort", "P", 5000, "Port to serve on (default: 5000)")
	pf.StringVarP(&ProxyString, "proxy_string", "p", "", "Proxy connection string (supports http and socks5). See: https://pkg.go.dev/github.com/gocolly/colly#Collector.SetProxy")
	pf.StringVarP(&UserAgent, "user_agent", "u", "", "Custom User-Agent header")
	rootCmd.Flags().StringSliceVarP(&Cookies, "cookie", "C", nil, "Pre-set these cookies")

	// Provide a cancellable root context for all commands (Ctrl+C)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Execute the command
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		log.Fatal(err)
	}
}