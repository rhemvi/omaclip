package theme

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SetupThemedIconOmarchy prompts before installing the Papercraft launcher icon.
func SetupThemedIconOmarchy(appName string, template []byte) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	root := os.Getenv("OMARCHY_PATH")
	if root == "" {
		root = "/usr/share/omarchy"
	}
	builtIn := filepath.Join(root, "icons/papercraft")
	if info, err := os.Stat(builtIn); err != nil || !info.IsDir() {
		return errors.New("this command requires Omarchy with the Papercraft icon set")
	}

	dir := filepath.Join(home, ".config/omarchy/icons/papercraft")
	for _, base := range []string{dir, builtIn} {
		for _, name := range []string{"omaclip.svg.tpl", "omaclip.svg"} {
			path := filepath.Join(base, name)
			if _, err := os.Lstat(path); err == nil {
				fmt.Printf("Papercraft already has an %s icon at %s. Nothing changed.\n", appName, path)
				return nil
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}

	path := filepath.Join(dir, "omaclip.svg.tpl")
	fmt.Printf("The %s launcher icon will automatically match your Omarchy theme.\n", appName)
	fmt.Printf("Template location: %s\n\n", path)
	fmt.Print("Install the themed icon? [y/N] ")
	input := bufio.NewScanner(os.Stdin)
	input.Scan()
	if err := input.Err(); err != nil {
		return err
	}
	answer := strings.TrimSpace(input.Text())
	if !strings.EqualFold(answer, "y") && !strings.EqualFold(answer, "yes") {
		fmt.Println("Cancelled. Nothing changed.")
		return nil
	}

	current, err := exec.Command("omarchy", "icons", "current").Output()
	if err != nil {
		return fmt.Errorf("checking the active Omarchy icon set: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(template)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		os.Remove(path)
		return err
	}

	if strings.TrimSpace(string(current)) != "Papercraft" {
		fmt.Println("Template installed. It will take effect when you select Papercraft.")
		return nil
	}
	if err := exec.Command("omarchy", "icons", "set", "Papercraft").Run(); err != nil {
		return fmt.Errorf("template installed but refresh failed; run 'omarchy icons set Papercraft': %w", err)
	}
	fmt.Printf("%s icon installed and Papercraft refreshed.\n", appName)
	return nil
}
