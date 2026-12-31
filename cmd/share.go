package cmd

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/callmegautam/axo/internal/share"
)

const publicAddressService = "https://api.ipify.org"

var tailscaleRange = net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

func shareCommands() []*cobra.Command {
	return []*cobra.Command{serveCommand(), receiveCommand(), qrCommand(), ipCommand()}
}

func serverFlags(command *cobra.Command, options *share.Options) {
	command.Flags().IntVarP(&options.Port, "port", "p", 0, "port to listen on, random by default")
	command.Flags().DurationVar(&options.Timeout, "timeout", 10*time.Minute, "stop after this long")
}

func serveCommand() *cobra.Command {
	var options share.Options
	command := &cobra.Command{
		Use:   "serve <file or folder>",
		Short: "Share a file or folder on your network",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			return share.Serve(command.Context(), args[0], options, os.Stderr)
		},
	}
	serverFlags(command, &options)
	command.Flags().BoolVar(&options.Keep, "keep", false, "allow more than one download")
	return command
}

func receiveCommand() *cobra.Command {
	var options share.Options
	var maxGigabytes int64
	command := &cobra.Command{
		Use:   "receive [folder]",
		Short: "Upload files from your phone to this machine",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			folder := "."
			if len(args) == 1 {
				folder = args[0]
			}
			options.MaxBytes = maxGigabytes << 30
			return share.Receive(command.Context(), folder, options, os.Stderr)
		},
	}
	serverFlags(command, &options)
	command.Flags().Int64Var(&maxGigabytes, "max-size", 4, "largest upload in GB")
	return command
}

func qrCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "qr [text]",
		Short: "Show text or a URL as a QR code",
		RunE: func(command *cobra.Command, args []string) error {
			text, err := argumentOrStdin(args)
			if err != nil {
				return err
			}
			return share.QR(os.Stdout, text)
		},
	}
}

func ipCommand() *cobra.Command {
	var asJSON, isLocalOnly bool
	command := &cobra.Command{
		Use:   "ip",
		Short: "Show local, public and Tailscale addresses",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			addresses := map[string][]string{}
			interfaces, err := net.InterfaceAddrs()
			if err != nil {
				return err
			}
			for _, address := range interfaces {
				network, ok := address.(*net.IPNet)
				if !ok || network.IP.To4() == nil || network.IP.IsLoopback() {
					continue
				}
				kind := "local"
				if tailscaleRange.Contains(network.IP) {
					kind = "tailscale"
				}
				addresses[kind] = append(addresses[kind], network.IP.String())
			}
			if !isLocalOnly {
				public, err := publicAddress()
				if err != nil {
					fmt.Fprintln(os.Stderr, "public address unavailable:", err)
				} else {
					addresses["public"] = []string{public}
				}
			}
			if asJSON {
				return printJSON(os.Stdout, addresses)
			}
			for _, kind := range []string{"local", "tailscale", "public"} {
				if found := addresses[kind]; len(found) > 0 {
					fmt.Printf("%-10s %s\n", kind, strings.Join(found, ", "))
				}
			}
			return nil
		},
	}
	command.Flags().BoolVar(&asJSON, "json", false, "output JSON")
	command.Flags().BoolVar(&isLocalOnly, "no-public", false, "skip the public address lookup")
	return command
}

func publicAddress() (string, error) {
	client := http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(publicAddressService)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 64))
	if err != nil {
		return "", err
	}
	address := strings.TrimSpace(string(body))
	if net.ParseIP(address) == nil {
		return "", errors.New("unexpected reply")
	}
	return address, nil
}
