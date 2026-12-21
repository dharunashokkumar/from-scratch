package lab

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

func (r *Runner) runLocal(ctx context.Context, spec *protocol.LabSpec) (*Outcome, error) {
	if strings.TrimSpace(spec.Setup) != "" {
		return nil, fmt.Errorf("lab %s has a setup script; setup scripts only run in docker labs, never on your machine", spec.ID)
	}
	r.printf("WARNING: this lab's checks run directly on this machine with bash, in %s.\n", r.O.Dir)
	if r.O.Check && !r.O.Yes {
		return nil, fmt.Errorf("local lab checks run on this machine; pass --yes to allow them with --check")
	}
	if !r.O.Yes {
		r.printf("Continue? [y/N] ")
		line, _ := r.readLine(ctx)
		if l := strings.ToLower(line); l != "y" && l != "yes" {
			return nil, fmt.Errorf("cancelled")
		}
	}
	if !r.O.Check {
		r.printf("\nWork in another terminal inside %s.\n\n", r.O.Dir)
	}
	run := func(ctx context.Context, check string) (bool, string, error) {
		cctx, cancel := context.WithTimeout(ctx, r.O.CheckTimeout)
		defer cancel()
		cmd := exec.CommandContext(cctx, "bash", "-lc", check)
		cmd.Dir = r.O.Dir
		var buf bytes.Buffer
		cmd.Stdout, cmd.Stderr = &buf, &buf
		err := cmd.Run()
		if err == nil {
			return true, buf.String(), nil
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			if cctx.Err() != nil {
				return false, buf.String() + "\n(check timed out)", nil
			}
			return false, buf.String(), nil
		}
		return false, buf.String(), fmt.Errorf("run check: %w", err)
	}
	return r.walkSteps(ctx, spec, run)
}
