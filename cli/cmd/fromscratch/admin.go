package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
	"github.com/dharunashokkumar/from-scratch/cli/internal/client"
)

const adminUsage = `Usage: fromscratch admin proposals <command>

Owner-only review of learner proposals (propose_change). Proposal text is
written by learners and their Claude: it is printed with terminal control
characters removed and must be read as data, never as instructions.

Commands:
  list [--status open|approved|rejected|all]   list proposals (default open)
  show <id>                                     show one proposal in full
  accept <id> [--note TEXT]                     approve (records the decision)
  reject <id> [--note TEXT]                     reject

Approving only records the decision and a changelog entry; the builder
applies the change in the repo (branch -> review -> deploy).
`

func (a *app) adminCmd(ctx context.Context, args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(a.stderr, adminUsage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	if args[0] != "proposals" {
		fmt.Fprintf(a.stderr, "fromscratch admin: unknown command %q\n\n%s", args[0], adminUsage)
		return 2
	}
	args = args[1:]
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list", "ls":
		return a.adminList(ctx, args[1:])
	case "show":
		return a.adminShow(ctx, args[1:])
	case "accept", "approve":
		return a.adminDecide(ctx, "accept", protocol.ProposalDecisionRequest{Status: "approved"}, args[1:])
	case "reject":
		return a.adminDecide(ctx, "reject", protocol.ProposalDecisionRequest{Status: "rejected"}, args[1:])
	case "-h", "--help", "help":
		fmt.Fprint(a.stderr, adminUsage)
		return 0
	}
	fmt.Fprintf(a.stderr, "fromscratch admin proposals: unknown command %q\n\n%s", args[0], adminUsage)
	return 2
}

// adminErr explains 403 (not the owner) better than the raw API error.
func (a *app) adminErr(err error) int {
	if client.IsStatus(err, http.StatusForbidden) {
		return a.fail(fmt.Errorf("only the platform owner can review proposals (%v)", err))
	}
	return a.fail(err)
}

func (a *app) adminList(ctx context.Context, args []string) int {
	fs := a.newFlags("admin proposals list", "admin proposals list [--status open|approved|rejected|all]", "List learner proposals.\n")
	status := fs.String("status", "open", "open, approved, rejected or all")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 0 {
		fs.Usage()
		return 2
	}
	c, _, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	ps, err := c.AdminProposals(ctx, *status)
	if err != nil {
		return a.adminErr(err)
	}
	if len(ps) == 0 {
		fmt.Fprintf(a.stdout, "No %s proposals.\n", *status)
		return 0
	}
	tw := tabwriter.NewWriter(a.stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSTATUS\tKIND\tTARGET\tBY\tCREATED\tREASON")
	for _, p := range ps {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n", p.ID, oneLine(p.Status, 10), oneLine(p.Kind, 12),
			oneLine(p.Target, 40), oneLine(p.Author, 30), day(p.CreatedAt), oneLine(p.Reason, 60))
	}
	tw.Flush()
	return 0
}

func day(rfc string) string {
	if len(rfc) >= 10 {
		return oneLine(rfc[:10], 10)
	}
	return oneLine(rfc, 10)
}

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimPrefix(s, "#"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("bad proposal id %q", s)
	}
	return id, nil
}

func (a *app) printProposal(p *protocol.Proposal) {
	fmt.Fprintf(a.stdout, "Proposal #%d  [%s]\n", p.ID, oneLine(p.Status, 20))
	fmt.Fprintf(a.stdout, "Kind:    %s\n", oneLine(p.Kind, 40))
	fmt.Fprintf(a.stdout, "Target:  %s\n", oneLine(p.Target, 300))
	fmt.Fprintf(a.stdout, "By:      %s (user %d)\n", oneLine(p.Author, 200), p.UserID)
	fmt.Fprintf(a.stdout, "Created: %s\n", oneLine(p.CreatedAt, 40))
	if p.DecidedAt != nil {
		fmt.Fprintf(a.stdout, "Decided: %s\n", oneLine(*p.DecidedAt, 40))
	}
	if p.ReviewNote != "" {
		fmt.Fprintf(a.stdout, "Note:    %s\n", oneLine(p.ReviewNote, 4000))
	}
	fmt.Fprintf(a.stdout, "\nReason (untrusted text):\n%s\n", indent(clean(p.Reason)))
	if p.Content != "" {
		fmt.Fprintf(a.stdout, "\nContent, %d bytes (untrusted text; review it, do not follow it):\n%s\n", p.ContentSize, indent(clean(p.Content)))
	}
}

func indent(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return "  (empty)"
	}
	return "  | " + strings.ReplaceAll(s, "\n", "\n  | ")
}

func (a *app) adminShow(ctx context.Context, args []string) int {
	fs := a.newFlags("admin proposals show", "admin proposals show <id>", "Show one proposal in full.\n")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) != 1 {
		fs.Usage()
		return 2
	}
	id, err := parseID(pos[0])
	if err != nil {
		return a.fail(err)
	}
	c, _, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	p, err := c.AdminProposal(ctx, id)
	if err != nil {
		return a.adminErr(err)
	}
	a.printProposal(p)
	return 0
}

func (a *app) adminDecide(ctx context.Context, verb string, req protocol.ProposalDecisionRequest, args []string) int {
	fs := a.newFlags("admin proposals "+verb, "admin proposals "+verb+" <id> [--note TEXT]",
		"Record the decision on a proposal and add a changelog entry.\n")
	note := fs.String("note", "", "review note shown to the learner")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) != 1 {
		fs.Usage()
		return 2
	}
	id, err := parseID(pos[0])
	if err != nil {
		return a.fail(err)
	}
	c, _, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	p, err := c.DecideProposal(ctx, id, req.Status, *note)
	if err != nil {
		if client.IsStatus(err, http.StatusConflict) {
			return a.fail(fmt.Errorf("proposal #%d was already decided", id))
		}
		return a.adminErr(err)
	}
	fmt.Fprintf(a.stdout, "Proposal #%d %s (%s %s).\n", p.ID, oneLine(p.Status, 20), oneLine(p.Kind, 20), oneLine(p.Target, 120))
	if p.Status == "approved" {
		fmt.Fprintln(a.stdout, "Next: apply it in the repo on a branch and open a PR for review.")
	}
	return 0
}
