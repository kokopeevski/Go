package executor

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"server-agent/models"
)

// SystemHandler дефинира функция, която изпълнява вградена системна команда.
type SystemHandler func() (string, error)

// Executor отговаря за изпълнението на команди и съхранява системните такива.
type Executor struct {
	systemCommands map[string]SystemHandler
}

// New създава нов Executor и регистрира вградените системни команди вътре в услугата.
func New() *Executor {
	e := &Executor{
		systemCommands: make(map[string]SystemHandler),
	}

	// Регистриране на вградените системни команди в услугата
	e.systemCommands["status"] = func() (string, error) {
		return fmt.Sprintf("Agent Status: OK | OS: %s | Arch: %s | CPUs: %d",
			runtime.GOOS, runtime.GOARCH, runtime.NumCPU()), nil
	}

	e.systemCommands["time"] = func() (string, error) {
		return fmt.Sprintf("Server Time: %s", time.Now().Format(time.RFC3339)), nil
	}

	e.systemCommands["hostname"] = func() (string, error) {
		return os.Hostname()
	}

	e.systemCommands["whoami"] = func() (string, error) {
		out, err := exec.Command("whoami").Output()
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(out)), nil
	}

	e.systemCommands["pwd"] = func() (string, error) {
		out, err := exec.Command("pwd").Output()
		return strings.TrimSpace(string(out)), err
	}

	e.systemCommands["files"] = func() (string, error) {
		out, err := exec.Command("ls", "-la").Output()
		return "\n" + strings.TrimSpace(string(out)), err
	}

	e.systemCommands["disk"] = func() (string, error) {
		out, err := exec.Command("df", "-h").Output()
		return "\n" + strings.TrimSpace(string(out)), err
	}

	e.systemCommands["uptime"] = func() (string, error) {
		out, err := exec.Command("uptime").Output()
		return strings.TrimSpace(string(out)), err
	}

	return e
}

// Execute обработва командата според нейния тип.
func (e *Executor) Execute(cmd models.Command) error {
	switch cmd.Type {
	case models.TypeUser:
		// User commands are printed only on stdout
		fmt.Printf("[USER COMMAND] -> %s\n", cmd.Payload)
		return nil

	case models.TypeSystem:
		// System commands are looked up in the service's internal registry.
		handler, exists := e.systemCommands[cmd.Payload]
		if !exists {
			return fmt.Errorf("unknown system command: '%s'", cmd.Payload)
		}

		fmt.Printf("[SYSTEM COMMAND] executing of '%s'...\n", cmd.Payload)
		result, err := handler()
		if err != nil {
			return fmt.Errorf("failed by executing the system command '%s': %w", cmd.Payload, err)
		}
		fmt.Printf("[SYSTEM OUTPUT] %s\n", result)
		return nil

	default:
		return fmt.Errorf("unsupported command type: %s", cmd.Type)
	}
}
