package main

import (
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

func main() {
	// Proxy (Jump Host) Configuration
	proxyUser := "mitorunner"
	proxyHost := "150.236.16.69"
	proxyPort := "22"
	proxyPass := "ovUtzerUrEdiR"

	// End Node Configuration
	endnodeUser := "nmcotbh"
	endnodeHost := "10.99.19.108"
	endnodeProxyIP := "10.55.170.31"
	endnodePort := "8022"
	endnodePass := ":t%FnP(q5+1f"

	// Connect to proxy server
	proxyConfig := &ssh.ClientConfig{
		User: proxyUser,
		Auth: []ssh.AuthMethod{
			ssh.Password(proxyPass),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	proxyClient, err := ssh.Dial("tcp", proxyHost+":"+proxyPort, proxyConfig)
	if err != nil {
		log.Fatalf("❌ Failed to connect to proxy: %v", err)
	}
	defer proxyClient.Close()
	fmt.Printf("✅ Connected to proxy %s:%s\n", proxyHost, proxyPort)

	// Create session on proxy for nested SSH
	session, err := proxyClient.NewSession()
	if err != nil {
		log.Fatalf("❌ Failed to create session: %v", err)
	}
	defer session.Close()

	// Request pseudo terminal
	modes := ssh.TerminalModes{
		ssh.ECHO:          0, // Disable echo to avoid duplicate output
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm", 80, 40, modes); err != nil {
		log.Fatalf("❌ Failed to request PTY: %v", err)
	}

	// Set up pipes for communication
	stdin, err := session.StdinPipe()
	if err != nil {
		log.Fatalf("❌ Failed to get stdin pipe: %v", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		log.Fatalf("❌ Failed to get stdout pipe: %v", err)
	}

	// Build the SSH command using sshpass
	sshCommand := fmt.Sprintf(
		"sshpass -p '%s' ssh -o StrictHostKeyChecking=no -p %s %s@%s@%s",
		endnodePass, endnodePort, endnodeUser, endnodeHost, endnodeProxyIP,
	)

	fmt.Printf("🚀 Connecting to %s through proxy...\n", endnodeHost)

	// Start the SSH session
	if err := session.Start(sshCommand); err != nil {
		log.Fatalf("❌ Failed to start session: %v", err)
	}

	// Wait for connection to establish
	time.Sleep(3 * time.Second)

	// Buffer to collect output
	outputChan := make(chan string, 100)
	go func() {
		buf := make([]byte, 1024)
		var output strings.Builder
		for {
			n, err := stdout.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("Read error: %v", err)
				}
				return
			}
			chunk := string(buf[:n])
			output.WriteString(chunk)
			outputChan <- chunk
		}
	}()

	// Send hostname command
	fmt.Println("\n📝 Executing: hostname")
	_, err = stdin.Write([]byte("hostname\n"))
	if err != nil {
		log.Fatalf("❌ Failed to send hostname command: %v", err)
	}

	// Collect output for hostname
	time.Sleep(2 * time.Second)
	var hostnameOutput strings.Builder
	for {
		select {
		case chunk := <-outputChan:
			hostnameOutput.WriteString(chunk)
		case <-time.After(500 * time.Millisecond):
			goto hostnameComplete
		}
	}

hostnameComplete:
	output := hostnameOutput.String()
	fmt.Println("📤 Output:")
	fmt.Println(output)
	
	// Extract hostname - look for pattern after prompt
	lines := strings.Split(output, "\n")
	var hostname string
	
	for i, line := range lines {
		// Find the prompt line
		if strings.Contains(line, "@") && strings.Contains(line, "]$") {
			// Check if hostname is on the same line after ]$
			parts := strings.Split(line, "]$")
			if len(parts) > 1 {
				candidate := strings.TrimSpace(parts[1])
				if candidate != "" && !strings.Contains(candidate, "hostname") {
					hostname = candidate
					break
				}
			}
			// Otherwise check next line
			if i+1 < len(lines) {
				nextLine := strings.TrimSpace(lines[i+1])
				if nextLine != "" && !strings.Contains(nextLine, "$") && 
				   !strings.Contains(nextLine, "*") && !strings.Contains(nextLine, "Nokia") {
					hostname = nextLine
					break
				}
			}
		}
	}
	
	if hostname != "" {
		fmt.Printf("🖥️  Hostname: %s\n", hostname)
	} else {
		fmt.Println("⚠️  Could not extract hostname from output")
	}

	// Send Ctrl+C (ASCII code 3)
	fmt.Println("\n⚠️  Sending Ctrl+C...")
	_, err = stdin.Write([]byte{3})
	if err != nil {
		log.Printf("Failed to send Ctrl+C: %v", err)
	}
	time.Sleep(1 * time.Second)

	// Send exit command to logout
	fmt.Println("🚪 Logging out...")
	_, err = stdin.Write([]byte("exit\n"))
	if err != nil {
		log.Printf("Failed to send exit: %v", err)
	}

	// Wait for session to complete
	time.Sleep(1 * time.Second)
	session.Close()
	
	fmt.Println("✅ Session completed successfully")
}
