package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"luckhack-ssh/pkg/teams"
)

func main() {
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║           LuckHack Team Registration Tool                ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	// Get team name
	fmt.Print("Team Name: ")
	teamName, _ := reader.ReadString('\n')
	teamName = strings.TrimSpace(teamName)

	if teamName == "" {
		fmt.Println("Error: Team name cannot be empty")
		os.Exit(1)
	}

	// Get email
	fmt.Print("Email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	if email == "" {
		fmt.Println("Error: Email cannot be empty")
		os.Exit(1)
	}

	// Get SSH public key
	fmt.Println("\nSSH Public Key:")
	fmt.Println("(Paste your public key, e.g., from ~/.ssh/id_ed25519.pub)")
	fmt.Print("> ")
	sshKey, _ := reader.ReadString('\n')
	sshKey = strings.TrimSpace(sshKey)

	if sshKey == "" {
		fmt.Println("Error: SSH public key cannot be empty")
		os.Exit(1)
	}

	// Initialize registry
	teamsFile := "teams.json"
	if len(os.Args) > 1 {
		teamsFile = os.Args[1]
	}

	registry, err := teams.NewRegistry(teamsFile)
	if err != nil {
		fmt.Printf("Error initializing registry: %v\n", err)
		os.Exit(1)
	}

	// Register team
	team, err := registry.Register(teamName, email, sshKey)
	if err != nil {
		fmt.Printf("\nError: %v\n", err)
		os.Exit(1)
	}

	// Success
	fmt.Println("\n╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║              Registration Successful!                     ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("Team ID:     %s\n", team.ID)
	fmt.Printf("Team Name:   %s\n", team.Name)
	fmt.Printf("Email:       %s\n", team.Email)
	fmt.Printf("Status:      %s\n", team.Status)
	fmt.Printf("Created:     %s\n", team.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Login OTP:   %s (first-login password; rotate after key bind)\n", team.LoginToken)
	fmt.Println()
	fmt.Println("You can now connect to the SSH server with:")
	fmt.Println("  ssh -p 2222 <team_id>@<server-host>   # use the OTP above as password on first login")
	fmt.Println()
	fmt.Println("To add additional SSH keys, use the 'team add-key' command once connected.")
}
