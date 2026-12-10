package serve

import (
	"strings"
	"testing"
)

func TestFilterWithNoMatchShowsTheEmptyStateWithClearFilter(t *testing.T) {
	h, _ := fixtureServer(t)
	body := get(h, "/p/"+fixtureID+"/?q=zzzznomatchzzzz&view=All").Body.String()
	for _, want := range []string{`data-c="empty"`, `No issues match &#34;zzzznomatchzzzz&#34;`, `class="empty-action">Clear filter`} {
		if !strings.Contains(body, want) {
			t.Errorf("project page lacks %q", want)
		}
	}
	if strings.Contains(get(h, "/p/"+fixtureID+"/").Body.String(), `data-c="empty"`) {
		t.Error("a list with rows shows the empty state")
	}
}
