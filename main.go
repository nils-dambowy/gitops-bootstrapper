package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

//go:embed templates
var templatesFS embed.FS
var dnsLabel = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type AppConfig struct {
	Name       string
	Namespace  string
	Image      string
	Replicas   int
	Port       int
	TargetPort int
	OutputDir  string
}

func validateName(kind, name string, maxLen int) error {
	if len(name) > maxLen {
		return fmt.Errorf("invalid %s %q: longer than %d characters", kind, name, maxLen)
	}

	if !dnsLabel.MatchString(name) {
		return fmt.Errorf("invalid %s %q: lowercase letters, digits and '-' allowed", kind, name)
	}

	return nil
}

func renderTemplateToFile(srcPath string, destPath string, cfg AppConfig) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("could not create directory for %s: %w", destPath, err)
	}

	tmpl, err := template.ParseFS(templatesFS, srcPath)
	if err != nil {
		return fmt.Errorf("could not parse template %s: %w", srcPath, err)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("could not create file %s: %w", destPath, err)
	}

	defer func() { _ = f.Close() }()

	if err := tmpl.Execute(f, cfg); err != nil {
		return fmt.Errorf("could not execute file %s: %w", destPath, err)
	}

	return nil
}

func main() {
	var cfg AppConfig

	rootCmd := &cobra.Command{
		Use:   "Bootstrapper",
		Short: "GitOps Bootstrapper for K8s-Manifests",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(os.Stdout, "The Bootstrapper is starting. Please wait...")
		},
	}

	createCmd := &cobra.Command{
		Use:   "create [app-name]",
		Short: "Generates a K8s-Deployment-Manifest",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg.Name = args[0]

			// Name max len  = 53
			if err := validateName("app name", cfg.Name, 63); err != nil {
				return err
			}

			// Namespace max len = 58
			if err := validateName("namespace", cfg.Namespace, 58); err != nil {
				return err
			}

			fmt.Printf("generating K8s-Manifest for %s\n", args[0])

			return fs.WalkDir(templatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}

				if d.IsDir() {
					return nil
				}

				relPath := strings.TrimPrefix(path, "templates/")
				destPath := filepath.Join(cfg.OutputDir, cfg.Name, relPath)

				return renderTemplateToFile(path, destPath, cfg)
			})
		},
	}

	createCmd.Flags().StringVarP(&cfg.Namespace, "namespace", "n", "default", "Namespace")
	createCmd.Flags().StringVarP(&cfg.Image, "image", "i", "nginx:1.27", "Container-Image")
	createCmd.Flags().IntVarP(&cfg.Replicas, "replicas", "r", 3, "Number of replicas")
	createCmd.Flags().IntVarP(&cfg.Port, "port", "p", 80, "Container-Port")
	createCmd.Flags().IntVarP(&cfg.TargetPort, "targetport", "t", 80, "Target Port")
	createCmd.Flags().StringVarP(&cfg.OutputDir, "outputdir", "o", "./apps", "Output Directory")

	rootCmd.AddCommand(createCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
