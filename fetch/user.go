package fetch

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

	id, err := strconv.Atoi(args[0])
	if err != nil {
		log.Fatalf("Invalid user ID: %v", err)
	}

	conn := db.Remote()
	localConn := db.Sqlite()
	db.Migrate(localConn)

	user, _ := models.GetUserByID(conn, uint(id))
	models.AddUser(localConn, user)
	userLocal, _ := models.GetUserByID(localConn, uint(id))
	userJson, err := json.MarshalIndent(userLocal, "", "  ")
	if err != nil {
		log.Fatalf("Error marshalling user to JSON: %v", err)
	}
	fmt.Print(string(userJson))

	// projects, _ := models.GetProjectsByGroupId(conn, id)
	// projectsJson, err := json.MarshalIndent(projects, "", "  ")
	// if err != nil {
	// 	log.Fatalf("Error marshalling user to JSON: %v", err)
	// }
	// fmt.Print(string(projectsJson))

	// groupID := user.BrowserstackGroupID
	// group := fetchGroup(groupID, conn)
	// groupJson, err := json.MarshalIndent(group, "", "  ")
	// if err != nil {
	// 	log.Fatalf("Error marshalling group to JSON: %v", err)
	// }
	// fmt.Print(string(groupJson))

}
