package login

import (
	"fmt"
	"strings"
	"text/template"
	"time"

	"golang.org/x/crypto/ssh"
)

// ProxyConfig holds proxy SSH info
type ProxyConfig struct {
	IP       string
	User     string
	Password string
	Port     int
}

// EndNodeConfig holds end-node SSH info
type EndNodeConfig struct {
	Port          int
	ProxyIP       string
	LoginTemplate string
}

// LoginConfig holds the full SSH login info
type LoginConfig struct {
	Proxy       ProxyConfig
	EndNode     EndNodeConfig
	EndNodeIP   string
	EndNodeUser string
	EndNodePass string
	CustomCmd   string
}

// NewLoginConfigFromConfigLoader creates a LoginConfig instance
func NewLoginConfigFromConfigLoader(proxy ProxyConfig, endNode EndNodeConfig, endNodeIP, endNodeUser, endNodePass string) *LoginConfig {
	return &LoginConfig{
		Proxy:       proxy,
		EndNode:     endNode,
		EndNodeIP:   endNodeIP,
		EndNodeUser: endNodeUser,
		EndNodePass: endNodePass,
	}
}

// ExecuteCommandOnEndnode connects via proxy and runs a single command on end-node
func ExecuteCommandOnEndnode(cfg *LoginConfig, command string) ([]byte, error) {
	// 1️⃣ Connect to proxy
	proxyCfg := &ssh.ClientConfig{
		User:            cfg.Proxy.User,
		Auth:            []ssh.AuthMethod{ssh.Password(cfg.Proxy.Password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	proxyAddr := fmt.Sprintf("%s:%d", cfg.Proxy.IP, cfg.Proxy.Port)
	proxyClient, err := ssh.Dial("tcp", proxyAddr, proxyCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect proxy: %v", err)
	}
	defer proxyClient.Close()

	// 2️⃣ Build end-node command from template
	tmpl, err := template.New("cmd").Parse(cfg.EndNode.LoginTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse login template: %v", err)
	}

	var cmdBuilder strings.Builder
	data := struct {
		Port      int
		User      string
		ProxyIP   string
		EndNodeIP string
		Cmd       string
	}{
		Port:      cfg.EndNode.Port,
		User:      cfg.EndNodeUser,
		ProxyIP:   cfg.EndNode.ProxyIP,
		EndNodeIP: cfg.EndNodeIP,
		Cmd:       command,
	}

	err = tmpl.Execute(&cmdBuilder, data)
	if err != nil {
		return nil, fmt.Errorf("failed to execute template: %v", err)
	}

	finalCmd := cmdBuilder.String()

	// 3️⃣ Run the command on proxy (which then executes on end-node)
	session, err := proxyClient.NewSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create session on proxy: %v", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(finalCmd)
	if err != nil {
		return output, fmt.Errorf("failed to execute command: %v", err)
	}

	return output, nil
}

