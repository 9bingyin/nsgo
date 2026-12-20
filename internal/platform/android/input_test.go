package android

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestInputFieldCompositionEndsBeforeBlur compiles and runs the real Android
// InputField.java on the host JVM to verify that losing focus (or becoming
// disabled or read-only) while composing ends the IME composition before
// View's focus listener reports EVENT_BLUR (#1563).
func TestInputFieldCompositionEndsBeforeBlur(t *testing.T) {
	runJavaAlgorithm(t, "inputfield", "InputFieldCheck", nil, "Protocol", "InputField")
}

// TestEditCommandProtocolMatchesDriver verifies that Protocol.java's
// ITEM_EDIT_COMMAND and EDIT_* constants match the driver's and that
// NsgoView.java dispatches it to InputField.editCommand.
func TestEditCommandProtocolMatchesDriver(t *testing.T) {
	testhost.RequireSource(t)
	protoBytes, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"ITEM_EDIT_COMMAND": int(driver.ItemEditCommand),
		"EDIT_CUT":          int(driver.EditCut), "EDIT_COPY": int(driver.EditCopy), "EDIT_PASTE": int(driver.EditPaste),
		"EDIT_SELECT_ALL": int(driver.EditSelectAll), "EDIT_UNDO": int(driver.EditUndo), "EDIT_REDO": int(driver.EditRedo),
	} {
		m := regexp.MustCompile(`static final int ` + name + ` = (\d+);`).FindSubmatch(protoBytes)
		if m == nil {
			t.Errorf("Protocol.java missing %s", name)
			continue
		}
		if got, _ := strconv.Atoi(string(m[1])); got != want {
			t.Errorf("Protocol.java %s = %d, want %d", name, got, want)
		}
	}
	viewBytes, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(viewBytes), "case Protocol.ITEM_EDIT_COMMAND:") {
		t.Fatal("NsgoView.java does not handle Protocol.ITEM_EDIT_COMMAND")
	}
}
