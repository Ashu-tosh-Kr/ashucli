package cmd

import (
	"github.com/Ashu-tosh-Kr/ashucli/put"
	"github.com/spf13/cobra"
)

var putCmd = &cobra.Command{
	Use:   "put",
	Short: "Put records",
}

func init() {
	rootCmd.AddCommand(putCmd)
}

var userCmdPut = &cobra.Command{
	Use:   "user [user_id]",
	Short: "Fetch user records",
	Args:  cobra.ExactArgs(1),
	Run:   put.Run,
}

func init() {
	putCmd.AddCommand(userCmdPut)
}
