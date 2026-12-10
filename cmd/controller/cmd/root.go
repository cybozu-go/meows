package cmd

import (
	"flag"
	"os"
	"time"

	constants "github.com/cybozu-go/meows"
	"github.com/spf13/cobra"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

// Please update after confirming that placemat supports the relevant Ubuntu version.
const defaultRunnerOs = "ubuntu24.04"

var defaultRunnerImage = "ghcr.io/cybozu-go/meows-runner:" + defaultRunnerOs + "-meows" + constants.Version

var config struct {
	zapOpts               zap.Options
	metricsAddr           string
	probeAddr             string
	webhookAddr           string
	configFile            string
	runnerImage           string
	runnerManagerInterval time.Duration
	clusterName           string
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "controller",
	Short:   "Kubernetes controller for GitHub Actions self-hosted runner",
	Long:    `Kubernetes controller for GitHub Actions self-hosted runner`,
	Version: constants.Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		return run()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	fs := rootCmd.Flags()
	fs.StringVar(&config.metricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
	fs.StringVar(&config.probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	fs.StringVar(&config.webhookAddr, "webhook-addr", ":9443", "The address the webhook endpoint binds to")
	fs.StringVar(&config.runnerImage, "runner-image", defaultRunnerImage, "The image of runner container")
	fs.StringVar(&config.configFile, "config-file", "", "Path to the controller config file (YAML)")
	fs.DurationVar(&config.runnerManagerInterval, "runner-manager-interval", time.Minute, "Interval to watch and delete Pods.")
	fs.StringVar(&config.clusterName, "cluster-name", "", "Name of the cluster. Set a unique name when controllers in multiple clusters have RunnerPools of the same namespaced name for the same repository or organization; at most one of them can omit it.")

	goflags := flag.NewFlagSet("klog", flag.ExitOnError)
	klog.InitFlags(goflags)
	config.zapOpts.BindFlags(goflags)
	fs.AddGoFlagSet(goflags)
}
