package put

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	"github.com/Ashu-tosh-Kr/ashucli/db"
	"github.com/Ashu-tosh-Kr/ashucli/models"
	"github.com/spf13/cobra"
)

func Run(cmd *cobra.Command, args []string) {
	userID, err := strconv.Atoi(args[0])
	if err != nil {
		log.Fatalf("Invalid user ID: %v", err)
	}

	conn := db.Sqlite()
	localConn := db.Local()

	// Fetch the user from the database
	user, err := models.GetUserByID(conn, uint(userID))
	if err != nil {
		log.Fatalf("Failed to fetch user: %v", err)
	}
	// Check if the user exists
	if user == nil {
		log.Fatalf("User with ID %v not found", userID)
	}
	// Add the user to the local database
	models.AddUser(localConn, user)

	// Fetch the user from the local database
	userLocal, err := models.GetUserByID(localConn, uint(userID))
	if err != nil {
		log.Fatalf("Failed to fetch user from local database: %v", err)
	}
	// Check if the user exists in the local database
	if userLocal == nil {
		log.Fatalf("User with ID %v not found in local database", userID)
	}
	// Marshal the user to JSON
	userJson, err := json.MarshalIndent(userLocal, "", "  ")
	if err != nil {
		log.Fatalf("Error marshalling user to JSON: %v", err)
	}
	// Print the user JSON
	fmt.Print(string(userJson))

}
