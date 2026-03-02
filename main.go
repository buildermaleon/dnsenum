package main

import (
	"fmt"
	"net"
	"os"
	"sync"
	

	"github.com/spf13/cobra"
)

var (
	domain     string
	wordlist   string
	threads    int
	timeout    int
	verbose    bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "dnsenum",
		Short: "DNS Enumeration Tool",
		Run:   runEnum,
	}
	rootCmd.Flags().StringVarP(&domain, "domain", "d", "", "Target domain")
	rootCmd.Flags().StringVarP(&wordlist, "wordlist", "w", "", "Subdomain wordlist")
	rootCmd.Flags().IntVarP(&threads, "threads", "t", 10, "Concurrent threads")
	rootCmd.Flags().IntVarP(&timeout, "timeout", "s", 3, "Timeout in seconds")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.MarkFlagRequired("domain")
	rootCmd.Execute()
}

func runEnum(cmd *cobra.Command, args []string) {
	fmt.Printf("🔍 DNSEnum v1.0.0\n")
	fmt.Printf("   Target: %s\n\n", domain)

	// Common subdomains to check
	subdomains := []string{
		"www", "mail", "ftp", "localhost", "webmail", "smtp",
		"pop", "ns1", "webdisk", "ns2", "cpanel", "whm",
		"autodiscover", "autoconfig", "m", "imap", "test",
		"ns", "blog", "pop3", "dev", "www2", "admin",
		"forum", "news", "vpn", "ns3", "mail2", "new",
		"mysql", "old", "lists", "support", "mobile", "mx",
		"static", "docs", "beta", "shop", "sql", "secure",
		"demo", "cdn", "cloud", "gitlab", "ntp", "pc",
	}

	// If wordlist provided, load it
	if wordlist != "" {
		if data, err := os.ReadFile(wordlist); err == nil {
			for _, line := range data {
				subdomains = append(subdomains, string(line))
			}
		}
	}

	var wg sync.WaitGroup
	
	var mu sync.Mutex
	found := []string{}

	for _, sub := range subdomains {
		wg.Add(1)
		go func(sub string) {
			defer wg.Done()
			host := fmt.Sprintf("%s.%s", sub, domain)
			_, err := net.LookupHost(host)
			if err == nil {
				mu.Lock()
				found = append(found, host)
				mu.Unlock()
				fmt.Printf("✅ Found: %s\n", host)
			} else if verbose {
				fmt.Printf("❌ Not found: %s\n", host)
			}
		}(sub)
	}

	wg.Wait()
	fmt.Printf("\n📊 Results: %d subdomains found\n", len(found))
}
