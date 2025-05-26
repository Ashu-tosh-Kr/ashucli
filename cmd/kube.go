package cmd

import (
	"github.com/Ashu-tosh-Kr/ashucli/kube"
	"github.com/spf13/cobra"
)

var kubeCmd = &cobra.Command{
	Use:   "kube",
	Short: "Run the Kube app",
	Run: func(cmd *cobra.Command, args []string) {
		kube.Run()
	},
}

func init() {
	rootCmd.AddCommand(kubeCmd)
}
