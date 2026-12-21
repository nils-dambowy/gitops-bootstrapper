package main

import (
	_ "embed"
	"fmt"
	"os"
	"text/template"

	"github.com/spf13/cobra"
)

//go:embed templates/deployment.yaml
var deploymentTmpl string

type AppConfig struct {
	Name     string
	Image    string
	Replicas int
	Port     int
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
			fmt.Printf("Generating K8s-Manifest for %s\n", args[0])
			tmpl, err := template.New("deployment").Parse(deploymentTmpl)
			if err != nil {
				return fmt.Errorf("Could not find template: %w", err)
			}

			return tmpl.Execute(os.Stdout, cfg)
		},
	}

	createCmd.Flags().StringVarP(&cfg.Image, "image", "i", "nginx:1.27", "Container-Image")
	createCmd.Flags().IntVarP(&cfg.Replicas, "replicas", "r", 3, "Number of replicas")
	createCmd.Flags().IntVarP(&cfg.Port, "port", "p", 80, "Container-Port")

	rootCmd.AddCommand(createCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
