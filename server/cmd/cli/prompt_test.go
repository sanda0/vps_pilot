package cli

import (
	"io"
	"os"
	"testing"
)

func pipe(t *testing.T, text string) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	if _, err := io.WriteString(w, text); err != nil {
		t.Fatal(err)
	}
	w.Close()
	return r
}

// install-hub.sh and other scripts pipe in two lines.
func TestAskSuperuserFromPipe(t *testing.T) {
	for _, in := range []string{
		"ops@example.com\n pass word \n",
		"ops@example.com\r\n pass word \r\n",
		"ops@example.com\n pass word ",
	} {
		email, password, err := askSuperuser(pipe(t, in))
		if err != nil || email != "ops@example.com" || password != " pass word " {
			t.Errorf("%q: got %q, %q, %v", in, email, password, err)
		}
	}
	for _, in := range []string{"", "ops@example.com\n"} {
		if _, _, err := askSuperuser(pipe(t, in)); err == nil {
			t.Errorf("%q: no error for missing input", in)
		}
	}
}

func TestAskTwiceUntilTheyMatch(t *testing.T) {
	typed := []string{"longenough", "longenuogh", "longenough", "longenough"}
	got, err := askTwice(func(string) (string, error) {
		next := typed[0]
		typed = typed[1:]
		return next, nil
	})
	if err != nil || got != "longenough" || len(typed) != 0 {
		t.Errorf("got %q, %v with %d answers left", got, err, len(typed))
	}
}
