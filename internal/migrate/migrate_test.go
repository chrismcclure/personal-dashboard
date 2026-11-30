package migrate

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedFiles(t *testing.T) {
	files, err := Load(Files())
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("files = %d", len(files))
	}
	if files[0].Version != 1 || files[0].Name != "widgets" {
		t.Fatalf("file = %+v", files[0])
	}
	if !strings.Contains(files[0].SQL, "CREATE TABLE widgets") {
		t.Fatal("missing widgets table")
	}
	if files[0].Checksum == "" {
		t.Fatal("missing checksum")
	}
	if files[1].Version != 2 || files[1].Name != "demo_initialization" {
		t.Fatalf("file = %+v", files[1])
	}
	if !strings.Contains(files[1].SQL, "CREATE TABLE demo_initialization") {
		t.Fatal("missing demo initialization table")
	}
	if files[2].Version != 3 || files[2].Name != "demo_batches" || !strings.Contains(files[2].SQL, "CREATE TABLE demo_batches") {
		t.Fatalf("file = %+v", files[2])
	}
}

func TestLoadRejectsDuplicateAndEmpty(t *testing.T) {
	_, err := Load(fstest.MapFS{
		"sql/001_one.sql": {Data: []byte("SELECT 1;")},
		"sql/001_two.sql": {Data: []byte("SELECT 2;")},
	})
	if err == nil {
		t.Fatal("expected duplicate version error")
	}

	_, err = Load(fstest.MapFS{
		"sql/bad-name.sql": {Data: []byte("SELECT 1;")},
	})
	if err == nil {
		t.Fatal("expected filename error")
	}
}

func TestChecksumChangesWithContent(t *testing.T) {
	first, err := Load(fstest.MapFS{
		"sql/001_one.sql": {Data: []byte("SELECT 1;")},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := Load(fstest.MapFS{
		"sql/001_one.sql": {Data: []byte("SELECT 2;")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Checksum == second[0].Checksum {
		t.Fatal("checksum did not change")
	}
}
