package firebase

import "testing"

func TestProjectIDValidation(t *testing.T) {
	if _, err := NewProvider("aipath-project-123"); err != nil {
		t.Fatal(err)
	}
	for _, projectID := range []string{"", "UPPERCASE", "project/id", "project.example"} {
		if _, err := NewProvider(projectID); err == nil {
			t.Fatalf("accepted invalid Firebase project ID %q", projectID)
		}
	}
}
