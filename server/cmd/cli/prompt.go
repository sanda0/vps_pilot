package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"golang.org/x/term"
)

// askSuperuser reads the email and password. On a terminal the password is
// hidden and asked for twice; otherwise they are the first two lines of in,
// which is how install-hub.sh passes them.
func askSuperuser(in *os.File) (email, password string, err error) {
	lines := bufio.NewReader(in)
	fmt.Print("Enter email: ")
	if email, err = readLine(lines); err != nil {
		return "", "", err
	}
	if !term.IsTerminal(int(in.Fd())) {
		fmt.Print("Enter password: ")
		password, err = readLine(lines)
		return email, password, err
	}
	password, err = askTwice(func(prompt string) (string, error) {
		return readHidden(in, prompt)
	})
	return email, password, err
}

// readLine reads a line without its line break. The last one may lack it.
func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if errors.Is(err, io.EOF) && line != "" {
		err = nil
	}
	return strings.TrimRight(line, "\r\n"), err
}

// askTwice asks for a password until it is typed the same way twice, since a
// typo in a hidden password would lock the admin out.
func askTwice(ask func(prompt string) (string, error)) (string, error) {
	for {
		password, err := ask("Enter password: ")
		if err != nil {
			return "", err
		}
		again, err := ask("Repeat the password: ")
		if err != nil {
			return "", err
		}
		if password == again {
			return password, nil
		}
		fmt.Println("The passwords don't match.")
	}
}

// readHidden reads a line from the terminal without showing it.
func readHidden(tty *os.File, prompt string) (string, error) {
	fd := int(tty.Fd())
	state, err := term.GetState(fd)
	if err != nil {
		return "", err
	}
	// Ctrl-C would otherwise leave the shell not showing what is typed.
	interrupt := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(interrupt, os.Interrupt)
	defer func() { signal.Stop(interrupt); close(done) }()
	go func() {
		select {
		case <-interrupt:
			_ = term.Restore(fd, state)
			fmt.Println()
			os.Exit(130)
		case <-done:
		}
	}()

	fmt.Print(prompt)
	password, err := term.ReadPassword(fd)
	fmt.Println()
	return string(password), err
}
