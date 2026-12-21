package cmd

import (
	"fmt"

	"github.com/semaphoreui/semaphore/util"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(jwtCmd)
	jwtCmd.AddCommand(jwtRotateKeyCmd)
}

var jwtCmd = &cobra.Command{
	Use:   "jwt",
	Short: "Manage JWT signing keys",
}

var jwtRotateKeyCmd = &cobra.Command{
	Use:   "rotate-key",
	Short: "Rotate the JWT signing key while retaining previous keys",
	Long: "Generate a new JWT signing key and retain the previous signing key " +
		"for verification of tokens signed before rotation.",
	Run: func(cmd *cobra.Command, args []string) {
		store := createStore("")
		defer store.Close()

		if err := util.RotateJWTSigningKey(store); err != nil {
			panic(err)
		}

		fmt.Println("JWT signing key rotated successfully.")
		fmt.Println("Previous signing keys are retained for token verification.")
	},
}
