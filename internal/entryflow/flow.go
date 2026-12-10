package entryflow

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/divijg19/sage/internal/event"
	"github.com/divijg19/sage/internal/frontmatter"
)

type Status string

const (
	StatusCanceled  Status = "canceled"
	StatusUnchanged Status = "unchanged"
	StatusEmpty     Status = "empty"
	StatusDuplicate Status = "duplicate"
	StatusSaved     Status = "saved"
)

type Store interface {
	Append(e event.Event) (int64, error)
	Latest(filter event.Filter) (*event.Event, error)
}

type InitialBuffer struct {
	Body     string
	SeedKind string
}

type FinalizeRequest struct {
	Title         string
	ExplicitKind  string
	SuggestedKind string
	SeedKind      string
	InitialBody   string
	Edited        string
	Project       string
	Tags          []string
}

type Dependencies struct {
	Store       Store
	EnsureTags  func([]string) error
	ResolveKind func(explicit string, suggested string) (event.EntryKind, error)
	ConfirmSave func() bool
	Now         func() time.Time
	NewID       func() string
}

type Result struct {
	Status Status
	Event  *event.Event
}

func PrepareInitialBuffer(title string, explicitKind string, suggestedKind string, templateBody string) InitialBuffer {
	seedKind := ResolveEditorKindSeed(explicitKind, suggestedKind)
	body := templateBody
	if strings.TrimSpace(body) == "" {
		body = DefaultEditorTemplate(seedKind)
	}

	body = EnsureFrontMatter(
		PrepareEditorBody(body, title),
		title,
		seedKind,
	)

	return InitialBuffer{
		Body:     body,
		SeedKind: seedKind,
	}
}

func Finalize(req FinalizeRequest, deps Dependencies) (Result, error) {
	if strings.TrimSpace(req.Edited) == "" {
		return Result{Status: StatusCanceled}, nil
	}

	if normalizeEditorState(req.Edited) == normalizeEditorState(req.InitialBody) {
		return Result{Status: StatusUnchanged}, nil
	}

	title, editedKind, cleaned := ExtractMetaAndBodyFromEditor(req.Edited)
	if strings.TrimSpace(title) == "" {
		title = req.Title
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return Result{}, fmt.Errorf("title is required")
	}

	// The edited front matter is authoritative: if the user kept or changed a
	// kind there, there is nothing left to ask about.
	explicitKind := req.ExplicitKind
	if editedKind != "" {
		explicitKind = editedKind
	}

	content := strings.TrimSpace(cleaned)
	if !IsMeaningfulContent(content) {
		return Result{Status: StatusEmpty}, nil
	}

	if deps.ResolveKind == nil {
		return Result{}, fmt.Errorf("resolve kind callback is required")
	}

	kind, err := deps.ResolveKind(explicitKind, req.SuggestedKind)
	if err != nil {
		return Result{}, err
	}

	if deps.ConfirmSave != nil && !deps.ConfirmSave() {
		return Result{Status: StatusCanceled}, nil
	}

	// Persist tag names only once the user actually decided to save.
	if deps.EnsureTags != nil {
		if err := deps.EnsureTags(req.Tags); err != nil {
			return Result{}, err
		}
	}

	if deps.Store == nil {
		return Result{}, fmt.Errorf("store is required")
	}

	prev, err := latestForProject(deps.Store, req.Project)
	if err != nil {
		return Result{}, err
	}
	if prev != nil &&
		prev.Kind == kind &&
		strings.TrimSpace(prev.Title) == title &&
		NormalizePlainText(prev.Content) == NormalizePlainText(content) &&
		normalizeTagSet(prev.Tags) == normalizeTagSet(req.Tags) {
		return Result{Status: StatusDuplicate}, nil
	}

	now := time.Now
	if deps.Now != nil {
		now = deps.Now
	}

	newID := uuid.NewString
	if deps.NewID != nil {
		newID = deps.NewID
	}

	e := event.Event{
		ID:        newID(),
		Timestamp: now(),
		Project:   req.Project,
		Kind:      kind,
		Title:     title,
		Content:   content,
		Tags:      append([]string(nil), req.Tags...),
	}

	seq, err := deps.Store.Append(e)
	if err != nil {
		return Result{}, err
	}
	e.Seq = seq

	return Result{
		Status: StatusSaved,
		Event:  &e,
	}, nil
}

func latestForProject(s Store, project string) (*event.Event, error) {
	return s.Latest(event.Filter{Project: project})
}

func PrepareEditorBody(tpl string, title string) string {
	if tpl == "" {
		return ""
	}
	return strings.ReplaceAll(tpl, "{{title}}", title)
}

func ResolveEditorKindSeed(explicitKind string, suggested string) string {
	if explicitKind == "decision" || explicitKind == "d" {
		return "decision"
	}
	if explicitKind == "record" || explicitKind == "r" {
		return "record"
	}
	if suggested == "decision" {
		return "decision"
	}
	return "record"
}

func EnsureFrontMatter(body string, title string, kind string) string {
	return frontmatter.Set(body, title, kind)
}

func DefaultEditorTemplate(explicitKind string) string {
	if explicitKind == "decision" || explicitKind == "d" {
		return `---
title: "{{title}}"
kind: decision
---

# Decision

## Context

## Options

## Decision

## Consequences
`
	}

	return `---
title: "{{title}}"
kind: record
---

# Notes

## Context

## What I did

## Next steps
`
}

func ExtractMetaAndBodyFromEditor(raw string) (string, string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", ""
	}

	meta, body, ok := frontmatter.Parse(trimmed)
	if !ok {
		return "", "", StripBoilerplate(raw)
	}
	return strings.TrimSpace(meta.Title), strings.ToLower(strings.TrimSpace(meta.Kind)), StripBoilerplate(body)
}

func StripBoilerplate(s string) string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "<!--") && strings.Contains(trim, "sage:") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// normalizeEditorState compares everything the user can edit, including the
// front-matter title and kind, so a title-only or kind-only edit still counts
// as a change.
func normalizeEditorState(raw string) string {
	title, kind, body := ExtractMetaAndBodyFromEditor(raw)
	return strings.TrimSpace(title) + "\x00" +
		strings.ToLower(strings.TrimSpace(kind)) + "\x00" +
		NormalizePlainText(body)
}

func NormalizePlainText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func IsMeaningfulContent(body string) bool {
	body = strings.TrimSpace(body)
	if body == "" {
		return false
	}

	for _, line := range strings.Split(body, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, "<!--") {
			continue
		}
		for _, r := range trim {
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				return true
			}
		}
	}

	return false
}

func normalizeTagSet(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	copyTags := append([]string(nil), tags...)
	sort.Strings(copyTags)
	return strings.Join(copyTags, ",")
}
