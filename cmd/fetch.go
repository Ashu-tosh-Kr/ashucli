package cmd

import (
	"github.com/Ashu-tosh-Kr/ashucli/fetch"
	"github.com/spf13/cobra"
)

var fetchCmd = &cobra.Command{
	Use:   "fetch",
	Short: "Fetch records",
}

func init() {
	rootCmd.AddCommand(fetchCmd)
}

var userCmd = &cobra.Command{
	Use:   "user [user_id]",
	Short: "Fetch user records",
	Args:  cobra.ExactArgs(1),
	Run:   fetch.Run,
}

func init() {
	fetchCmd.AddCommand(userCmd)
}
