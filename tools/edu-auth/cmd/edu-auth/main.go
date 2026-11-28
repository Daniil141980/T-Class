package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/term"
	"local/edu-auth/internal/auth"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return errors.New("cannot locate home directory")
	}
	root := filepath.Join(home, ".config", "tbank-edu-session")
	if len(args) == 0 {
		return errors.New("usage: edu-auth profile|login [flags]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	switch args[0] {
	case "profile":
		har := flags.String("har", "", "HAR containing EDU requests")
		out := flags.String("output", filepath.Join(root, "client-profile.json"), "client profile path")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if *har == "" {
			return errors.New("--har is required")
		}
		p, err := auth.ImportHAR(*har)
		if err != nil {
			return err
		}
		if err := auth.PrivateJSON(*out, p); err != nil {
			return err
		}
		fmt.Println("Client profile saved:", *out)
	case "login":
		username := flags.String("login", os.Getenv("EDU_LOGIN"), "account login")
		profile := flags.String("profile", filepath.Join(root, "client-profile.json"), "client profile path")
		out := flags.String("output", filepath.Join(root, "session-go.json"), "private session output")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		p, err := auth.ReadProfile(*profile)
		if err != nil {
			return err
		}
		if *username == "" {
			fmt.Fprint(os.Stderr, "Login: ")
			line, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if err != nil {
				return errors.New("cannot read login; use --login or EDU_LOGIN")
			}
			*username = strings.TrimSpace(line)
		}
		password := os.Getenv("EDU_PASSWORD")
		_ = os.Unsetenv("EDU_PASSWORD")
		if password == "" {
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return errors.New("password requires a terminal or EDU_PASSWORD")
			}
			fmt.Fprint(os.Stderr, "Password: ")
			raw, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(os.Stderr)
			if err != nil {
				return errors.New("cannot read password")
			}
			password = string(raw)
			for i := range raw {
				raw[i] = 0
			}
		}
		session, err := auth.Login(ctx, p, *username, password)
		password = ""
		if err != nil {
			return err
		}
		if err := auth.PrivateJSON(*out, session); err != nil {
			return err
		}
		fmt.Println("EDU authenticated. Session saved:", *out)
	default:
		return errors.New("unknown command; use profile or login")
	}
	return nil
}
