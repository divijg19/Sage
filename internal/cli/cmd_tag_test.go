package cli

import (
	"reflect"
	"testing"

	"github.com/divijg19/sage/internal/event"
)

type stubStoreLike struct {
	events []event.Event
}

func (s stubStoreLike) List(filter event.Filter) ([]event.Event, error) {
	return s.events, nil
}

func TestRunTagList_DoesNotWriteConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := setConfiguredTags([]string{"auth"}); err != nil {
		t.Fatalf("setConfiguredTags: %v", err)
	}

	captureStdout(t, func() {
		if err := runTagList(stubStoreLike{events: []event.Event{
			{Seq: 1, Tags: []string{"discovered"}},
		}}, &tagOptions{}); err != nil {
			t.Fatalf("runTagList: %v", err)
		}
	})

	tags, err := getConfiguredTags()
	if err != nil {
		t.Fatalf("getConfiguredTags: %v", err)
	}
	if !reflect.DeepEqual(tags, []string{"auth"}) {
		t.Fatalf("listing must not rewrite config, got %#v", tags)
	}
}
