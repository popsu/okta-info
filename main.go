package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"

	"github.com/popsu/okta-info/client"
)

var (
	oktaOrgURL                = os.Getenv("OKTA_INFO_ORG_URL")
	apiToken                  = os.Getenv("OKTA_INFO_API_TOKEN")
	showDeprovisionedUsersEnv = "OKTA_INFO_SHOW_DEPROVISIONED_USERS"
)

func printHelp() {
	fmt.Println("Usage: okta-info <subcommand> <subcommand arguments>")
	fmt.Println("Subcommands:")
	fmt.Println("  group <group name> - print users in a group")
	fmt.Println("  user <user name> - print groups for a user")
	fmt.Println("  shared-groups <user1> <user2> ... - print groups that all the given users are in")
	fmt.Println("  userid <user id> - print user email for a user ID")
	fmt.Println("  diff <group1,group2> <group3,group4> - print users in any of groups 1 or 2 but not in groups 3 or 4")
	fmt.Println("  rule [name/group] <rule name/group name> - print rules matching the search string or print group rules for a group")
	fmt.Println("  version - print the version of the tool")
}

// showDeprecatedUsersFromEnv returns false unless environment variable
// has been set to show deprecated users.
func showDeprovisionedUsersFromEnv() bool {
	val := os.Getenv(showDeprovisionedUsersEnv)

	if val == "" || strings.EqualFold(val, "false") {
		return false
	}

	return true
}

func run() error {
	// Check which subcommand was provided
	if len(os.Args) < 2 || os.Args[1] != "version" && len(os.Args) < 3 {
		printHelp()
		os.Exit(1)
	}

	token, err := getAPIToken()
	if err != nil {
		return err
	}

	oic, err := client.NewOIClient(token, oktaOrgURL, showDeprovisionedUsersFromEnv())
	if err != nil {
		return err
	}

	// Handle the subcommands
	switch os.Args[1] {
	case "group":
		// CommaSeparated list of groups
		groups := strings.Split(os.Args[2], ",")

		return oic.PrintUsersInGroups(groups)
	case "user":
		return oic.PrintGroupsForUser(os.Args[2])
	case "shared-groups":
		if len(os.Args) < 4 {
			printHelp()
			os.Exit(1)
		}

		return oic.PrintSharedGroups(os.Args[2:])
	case "userid":
		return oic.PrintUserEmailByID(os.Args[2])
	case "diff":
		// CommaSeparated list of groups
		groupsA := strings.Split(os.Args[2], ",")
		groupsB := strings.Split(os.Args[3], ",")

		return oic.PrintGroupDiff(groupsA, groupsB)
	case "rule":
		switch os.Args[2] {
		case "group", "name":
			return oic.PrintGroupRules(os.Args[3], client.RuleType(os.Args[2]))
		default:
			printHelp()
			os.Exit(1)
		}
	case "version":
		info, ok := debug.ReadBuildInfo()
		if ok {
			fmt.Println(info.Main.Version)
		} else {
			fmt.Println("Version information not available")
		}

	default:
		printHelp()
		os.Exit(1)
	}
	// should not get here ever
	return nil
}

func main() {
	err := run()
	if err != nil {
		log.Fatalf("Error: %s", err)
	}
}

func getAPIToken() (string, error) {
	if apiToken != "" {
		return apiToken, nil
	}

	if os.Getenv("OKTA_INFO_USE_1PASSWORD") == "" {
		return "", nil
	}

	// Use 1password vault to fetch token
	// This probably doesn't work for anyone else than me, sorry
	cmd := exec.Command("op", "item", "get",
		"product-Okta ApiToken",
		"--vault", "Private",
		"--field", "password")

	var outb, errb bytes.Buffer

	cmd.Stdout = &outb
	cmd.Stderr = &errb

	err := cmd.Run()

	if err != nil {
		fmt.Println(outb.String())
		fmt.Println(errb.String())
		return "", err
	}

	// trim extra whitespace
	return strings.TrimSpace(outb.String()), nil
}
