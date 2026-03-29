package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-crud-api/internal/api"
	"github.com/go-crud-api/internal/config"
)

func main() {
	configFile := flag.String("config", "config.yaml", "Path to YAML (or JSON) config file")
	envFile    := flag.String("env", ".env", "Path to .env file (sensitive secrets only)")

	// Optional CLI overrides — take highest priority when set
	driver      := flag.String("driver", "", "Database driver (mysql, pgsql, sqlsrv, sqlite)")
	address     := flag.String("address", "", "Database host")
	port        := flag.Int("port", 0, "Database port")
	username    := flag.String("username", "", "Database username")
	password    := flag.String("password", "", "Database password")
	database    := flag.String("database", "", "Database name")
	listenAddr  := flag.String("listen", "", "HTTP listen address")
	debug       := flag.Bool("debug", false, "Enable debug mode")
	middlewares := flag.String("middlewares", "", "Comma-separated middleware list")
	controllers := flag.String("controllers", "", "Comma-separated controller list")
	corsFile    := flag.String("cors-file", "", "Path to cors.txt (allowed origins)")
	fwFile      := flag.String("firewall-file", "", "Path to firewall.txt (allowed IPs)")
	flag.Parse()

	cfg, err := config.LoadFiles(*configFile, *envFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	// Apply CLI overrides
	if *driver != ""      { cfg.Driver = *driver }
	if *address != ""     { cfg.Address = *address }
	if *port != 0         { cfg.Port = *port }
	if *username != ""    { cfg.Username = *username }
	if *password != ""    { cfg.Password = *password }
	if *database != ""    { cfg.Database = *database }
	if *listenAddr != ""  { cfg.ListenAddr = *listenAddr }
	if *debug             { cfg.Debug = true }
	if *middlewares != "" { cfg.Middlewares = splitComma(*middlewares) }
	if *controllers != "" { cfg.Controllers = splitComma(*controllers) }
	if *corsFile != ""    { cfg.CORSFile = *corsFile }
	if *fwFile != ""      { cfg.FirewallFile = *fwFile }

	if cfg.Database == "" {
		fmt.Fprintln(os.Stderr, "error: database name is required")
		flag.Usage()
		os.Exit(1)
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":8080"
	}

	app, err := api.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}

	log.Printf("Go-CRUD-API  listen=%s  driver=%s  db=%s  debug=%v",
		cfg.ListenAddr, cfg.Driver, cfg.Database, cfg.Debug)
	log.Printf("  middlewares=%v  softDelete=%v", cfg.Middlewares, cfg.SoftDelete)
	log.Printf("  cors origins=%d (from %s)  firewall IPs=%d (from %s)",
		len(cfg.AllowedOrigins), cfg.CORSFile,
		len(cfg.AllowedIPs), cfg.FirewallFile)
	log.Printf("  pool maxOpen=%d  maxIdle=%d  maxLife=%ds",
		cfg.PoolMaxOpen, cfg.PoolMaxIdle, cfg.PoolMaxLife)

	if err := http.ListenAndServe(cfg.ListenAddr, app); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func splitComma(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
