package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/entryflow"
	"github.com/divijg19/sage/internal/template"
)

type addOptions struct {
	title          string
	template       string
	decision       bool
	chooseTemplate bool
	tags           []string
	yes            bool
	body           string
	bodySet        bool
}

func newAddCmd() *cobra.Command {
	opts := &addOptions{}
	cmd := &cobra.Command{
		Use:   "add [record|r|decision|d] [title]",
		Short: "Add a new entry (record/decision)",
		Long: "Add a new entry to Sage using a calm, editor-centric flow.\n\n" +
			"Flow:\n" +
			"  1) Provide a title (arg or prompt)\n" +
			"  2) Your editor opens with a template (including title/kind front matter)\n" +
			"  3) Save & close to append; exit without saving to cancel\n\n" +
			"Sage will not save entries that are unchanged boilerplate or semantically empty.",
		Example: "  sage add \"Investigate flaky CI on linux\"\n" +
			"  sage add d \"Use SQLite WAL mode\"\n" +
			"  sage add --template 1 \"Template by numeric id\"\n" +
			"  sage add --template decision \"Template by name\"\n" +
			"  sage add \"Fix OAuth callback\" --tags auth,backend --tags cleanup\n" +
			"  EDITOR=\"code --wait\" sage add \"Use VS Code as editor\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.bodySet = cmd.Flags().Changed("body")
			return runAdd(opts, args)
		},
	}

	cmd.Flags().StringVar(&opts.title, "title", "", "set entry title")
	cmd.Flags().BoolVarP(&opts.yes, "yes", "y", false, "save without asking for confirmation")
	cmd.Flags().StringVar(&opts.body, "body", "", "use this body instead of opening the editor")
	cmd.Flags().StringVar(&opts.template, "template", "", "use template (name or numeric id)")
	cmd.Flags().BoolVar(&opts.decision, "decision", false, "mark as decision")
	cmd.Flags().BoolVar(&opts.chooseTemplate, "choose-template", false, "choose a template interactively")
	cmd.Flags().StringArrayVar(&opts.tags, "tags", nil, "categorize entry (repeatable or comma-separated, e.g. --tags auth,backend)")
	return cmd
}

func runAdd(opts *addOptions, args []string) error {
	// ---- 1. Explicit kind + title (shorthand) ----

	explicitKind := ""
	titleArg := ""

	if len(args) > 0 {
		switch args[0] {
		case "d", "decision":
			explicitKind = "decision"
			titleArg = strings.TrimSpace(strings.Join(args[1:], " "))
		case "r", "record":
			explicitKind = "record"
			titleArg = strings.TrimSpace(strings.Join(args[1:], " "))
		default:
			titleArg = strings.TrimSpace(strings.Join(args, " "))
		}
	}

	if opts.decision {
		explicitKind = "decision"
	}

	// ---- 2. Resolve title ----

	title, err := resolveTitle(titleArg, opts.title)
	if err != nil {
		return err
	}

	if !stdinIsTTY() && !opts.yes {
		return fmt.Errorf("cannot ask for save confirmation without a terminal; pass --yes")
	}

	// ---- 3. Load templates ----

	templates, err := template.LoadAll(templateDir())
	if err != nil {
		return err
	}
	var chosen *template.Template

	if opts.template != "" {
		if id, err := strconv.Atoi(opts.template); err == nil {
			if id < 0 {
				return fmt.Errorf("invalid template id: %d", id)
			}
			if id == 0 {
				chosen = nil
			} else if id >= 1 && id <= len(templates) {
				t := templates[id-1]
				chosen = &t
			} else {
				return fmt.Errorf("template id out of range: %d", id)
			}
		} else {
			for _, t := range templates {
				if t.Name == opts.template {
					chosen = &t
					break
				}
			}
			if chosen == nil {
				return fmt.Errorf("template not found: %s", opts.template)
			}
		}
	} else if opts.chooseTemplate {
		chosen = selectTemplateInteractively(templates)
	}

	// ---- 4. Prepare editor body ----

	suggested := ""
	if chosen != nil {
		suggested = chosen.SuggestedKind
	}
	templateBody := ""
	if chosen != nil {
		templateBody = chosen.Body
	}
	prepared := entryflow.PrepareInitialBuffer(title, explicitKind, suggested, templateBody)

	// ---- 5. Open the store before the editor so a store failure can
	// never discard the user's edited entry. ----

	s, err := openGlobalStore()
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }()

	// ---- 6. Editor (skipped when --body is provided) ----

	var draft *editorDraft
	edited := ""
	if opts.bodySet {
		edited = entryflow.EnsureFrontMatter(opts.body, title, prepared.SeedKind)
	} else {
		draft, err = openEditor(prepared.Body)
		if err != nil {
			return err
		}
		defer draft.Cleanup()
		edited = draft.Content
	}

	// ---- 7. Persist (global DB; project-scoped entries) ----

	tags := parseTags(opts.tags)
	project := projectForNewEntry()

	result, err := entryflow.Finalize(entryflow.FinalizeRequest{
		Title:         title,
		ExplicitKind:  explicitKind,
		SuggestedKind: suggested,
		SeedKind:      prepared.SeedKind,
		InitialBody:   prepared.Body,
		Edited:        edited,
		Project:       project,
		Tags:          tags,
	}, entryflow.Dependencies{
		Store:       s,
		EnsureTags:  ensureTagsConfigured,
		ResolveKind: resolveKind,
		ConfirmSave: func() bool {
			if opts.yes {
				return true
			}
			return confirm("Save entry? [y/N]: ")
		},
	})
	if err != nil {
		if draft != nil {
			draft.Keep()
			return fmt.Errorf("%w (draft kept at %s)", err, draft.Path())
		}
		return err
	}
	fmt.Println(addStatusMessage(result.Status))
	return nil
}

// addStatusMessage explains what happened after the add flow.
func addStatusMessage(status entryflow.Status) string {
	switch status {
	case entryflow.StatusSaved:
		return "entry recorded"
	case entryflow.StatusCanceled:
		return "canceled; nothing saved"
	case entryflow.StatusUnchanged:
		return "no changes; nothing saved"
	case entryflow.StatusEmpty:
		return "nothing meaningful to save"
	case entryflow.StatusDuplicate:
		return "duplicate of the latest entry; skipped"
	default:
		return string(status)
	}
}
