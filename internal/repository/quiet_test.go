package repository

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenPrintsNothing(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	path := filepath.Join(t.TempDir(), "quiet.db")
	for range 2 { // a fresh database, then one with nothing to migrate
		db, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
	}
	if out.Len() > 0 {
		t.Errorf("Open printed:\n%s", out.String())
	}
}
