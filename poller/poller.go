package poller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"server-agent/executor"
	"server-agent/models"
)

// CommandReader дефинира интерфейса за четене и обработка на команди от източник.
type CommandReader interface {
	Start(ctx context.Context) error
}

// FilePoller имплементира CommandReader чрез периодично четене на един общ JSON файл.
type FilePoller struct {
	inputFile   string
	archiveFile string
	interval    time.Duration
	executor    *executor.Executor
}

// NewFilePoller инициализира нов FilePoller и създава празните JSON файлове, ако липсват.
func NewFilePoller(inputFile, archiveFile string, interval time.Duration, exec *executor.Executor) (*FilePoller, error) {
	if err := ensureJSONArrayFile(inputFile); err != nil {
		return nil, fmt.Errorf("error by initialization of %s: %w", inputFile, err)
	}
	if err := ensureJSONArrayFile(archiveFile); err != nil {
		return nil, fmt.Errorf("error by initialization of  %s: %w", archiveFile, err)
	}

	return &FilePoller{
		inputFile:   inputFile,
		archiveFile: archiveFile,
		interval:    interval,
		executor:    exec,
	}, nil
}

// ensureJSONArrayFile създава файл със съдържание "[]", ако файлът още не съществува.
func ensureJSONArrayFile(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return os.WriteFile(path, []byte("[]\n"), 0644)
	}
	return nil
}

// Start стартира основния цикъл за polling. Блокира изпълнението до отмяна на контекста.
func (fp *FilePoller) Start(ctx context.Context) error {
	ticker := time.NewTicker(fp.interval)
	defer ticker.Stop()

	log.Printf("Started polling of file'%s' (interval: %v)...", fp.inputFile, fp.interval)

	fp.pollOnce()

	for {
		select {
		case <-ctx.Done():
			log.Println("Ending of polling loop...")
			return nil
		case <-ticker.C:
			fp.pollOnce()
		}
	}
}

// pollOnce чете списъка с команди и ги обработва последователно
func (fp *FilePoller) pollOnce() {
	for {
		commands, err := fp.readCommands()
		if err != nil {
			log.Printf("Error by reading %s: %v", fp.inputFile, err)
			return
		}

		if len(commands) == 0 {
			return
		}

		// Взимаме винаги първата команда от опашката (FIFO)
		current := commands[0]
		status := "SUCCESS"

		if err := current.Validate(); err != nil {
			log.Printf("Invalid command: %v", err)
			status = "INVALID: " + err.Error()
		} else if err := fp.executor.Execute(current); err != nil {
			log.Printf("Error by executing: %v", err)
			status = "FAILED: " + err.Error()
		}

		// 1. Записваме командата в архивния файл
		if err := fp.appendToArchive(current, status); err != nil {
			log.Printf("CRITICAL: Invalid record in the archive %s: %v", fp.archiveFile, err)
			return
		}

		// 2. Премахваме вече изпълнената първа команда и презаписваме началния файл
		remaining := commands[1:]
		if err := fp.writeCommands(remaining); err != nil {
			log.Printf("CRITICAL: Failed to update %s: %v", fp.inputFile, err)
			return
		}

		log.Printf("The command '%s' is deleted from %s and moved in %s", current.Payload, fp.inputFile, fp.archiveFile)
	}
}

// readCommands прочита масива от команди от входния файл
func (fp *FilePoller) readCommands() ([]models.Command, error) {
	data, err := os.ReadFile(fp.inputFile)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []models.Command{}, nil
	}

	var commands []models.Command
	if err := json.Unmarshal(data, &commands); err != nil {
		return nil, err
	}
	return commands, nil
}

// writeCommands записва оставащите команди във входния файл атомарно (чрез временен файл).
func (fp *FilePoller) writeCommands(commands []models.Command) error {
	if commands == nil {
		commands = []models.Command{}
	}

	data, err := json.MarshalIndent(commands, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpFile := fp.inputFile + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpFile, fp.inputFile)
}

// appendToArchive прочита текущия архив, добавя новата изпълнена команда и го записва.
func (fp *FilePoller) appendToArchive(cmd models.Command, status string) error {
	var archive []models.ArchivedCommand

	data, err := os.ReadFile(fp.archiveFile)
	if err == nil && len(data) > 0 {
		if err := json.Unmarshal(data, &archive); err != nil {
			return err
		}
	}

	archive = append(archive, models.ArchivedCommand{
		Type:       cmd.Type,
		Payload:    cmd.Payload,
		Status:     status,
		ExecutedAt: time.Now(),
	})

	out, err := json.MarshalIndent(archive, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')

	tmpFile := fp.archiveFile + ".tmp"
	if err := os.WriteFile(tmpFile, out, 0644); err != nil {
		return err
	}
	return os.Rename(tmpFile, fp.archiveFile)
}
