package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

func main() {
	// ---------- Proxy SSH ----------
	proxyUser := "mitorunner"
	proxyHost := "150.236.16.69"
	proxyPort := "22"
	proxyPass := "ovUtzerUrEdiR"

	proxyConfig := &ssh.ClientConfig{
		User:            proxyUser,
		Auth:            []ssh.AuthMethod{ssh.Password(proxyPass)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	client, err := ssh.Dial("tcp", proxyHost+":"+proxyPort, proxyConfig)
	if err != nil {
		log.Fatalf("❌ Failed to connect to proxy: %v", err)
	}
	defer client.Close()
	fmt.Printf("✅ Connected to proxy %s\n", proxyHost)

	session, err := client.NewSession()
	if err != nil {
		log.Fatalf("❌ Failed to create session: %v", err)
	}
	defer session.Close()

	// ---------- PTY Setup ----------
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		log.Fatalf("❌ Failed to set terminal raw mode: %v", err)
	}
	defer term.Restore(fd, oldState)

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm", 40, 100, modes); err != nil {
		log.Fatalf("❌ Failed to request PTY: %v", err)
	}

	stdinPipe, err := session.StdinPipe()
	if err != nil {
		log.Fatalf("❌ Failed to get stdin pipe: %v", err)
	}

	stdoutPipe, err := session.StdoutPipe()
	if err != nil {
		log.Fatalf("❌ Failed to get stdout pipe: %v", err)
	}

	session.Stderr = os.Stderr

	// ---------- Nested SSH command ----------
	username := "nmcotbh"      // can be dynamic
	endnode := "10.35.140.204" // can be dynamic
	proxyIP := "10.55.170.31"  // constant
	port := "8022"
	endnodePass := "hKRK:dGVbQJj"

	sshCmd := fmt.Sprintf("ssh -p %s %s@%s@%s\n", port, username, endnode, proxyIP)
	fmt.Printf("💻 Running command: %s", strings.TrimSpace(sshCmd))

	if err := session.Shell(); err != nil {
		log.Fatalf("❌ Failed to start shell: %v", err)
	}

	// Write the SSH command to start nested session
	stdinPipe.Write([]byte(sshCmd))

	// ---------- Handle password prompt ----------
	scanner := bufio.NewScanner(stdoutPipe)
	go func() {
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Println(line) // Print proxy/endnode output

			// Detect password prompt
			if strings.Contains(line, "Password:") {
				time.Sleep(200 * time.Millisecond) // small delay
				stdinPipe.Write([]byte(endnodePass + "\n"))
			}
		}
	}()

	// Forward local stdin to session stdin (manual commands)
	go func() {
		buf := make([]byte, 1024)
		for {
			n, _ := os.Stdin.Read(buf)
			if n > 0 {
				stdinPipe.Write(buf[:n])
			}
		}
	}()

	// Wait indefinitely (PTY session is interactive)
	if err := session.Wait(); err != nil {
		log.Printf("⚠️ Session ended: %v", err)
	}

	fmt.Println("✅ Done! Interactive session closed.")
}

