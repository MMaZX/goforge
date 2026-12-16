package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MMaZX/goforge/internal/cliutil"
	"github.com/MMaZX/goforge/internal/i18n"
)

func newBaselineCmd(flags *globalFlags) *cobra.Command {
	var (
		yes     bool
		version uint64
	)
	cmd := &cobra.Command{
		Use:   "migrate:baseline",
		Short: "Adopt a database from another source: mark migrations up to --version as applied without running them",
		Long: "Marks every migration with version <= --version as applied without executing it, and rewrites " +
			"stored checksums that differ from the current migration files. Migration files are never modified; " +
			"rows whose checksum already matches are left untouched.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("version") || version == 0 {
				return errors.New(i18n.T("baseline.version_required"))
			}
			if !yes && (flags.json || !cliutil.IsTerminal(cmd.InOrStdin())) {
				err := errors.New(i18n.T("confirm.non_tty_error"))
				if flags.json {
					cliutil.PrintJSON(cmd.OutOrStdout(), map[string]any{"status": "error", "error": err.Error()})
				}
				return err
			}

			engine, conn, cfg, err := loadEngine(cmd, flags)
			if err != nil {
				return err
			}
			defer conn.Close()

			if !flags.json {
				fmt.Fprint(cmd.OutOrStdout(), i18n.T("app.header", version, driverLabel(cfg.Database.Driver), cfg.Migrations.Path))
			}

			if !yes {
				fmt.Fprint(cmd.OutOrStdout(), cliutil.Warning(fmt.Sprintf(i18n.T("confirm.baseline.warning"), version)))
				expected := i18n.T("confirm.word")
				step := cliutil.Warning(fmt.Sprintf(i18n.T("confirm.type_to_confirm"), expected))
				ok, err := cliutil.PromptConfirmation(cmd.InOrStdin(), cmd.OutOrStdout(), []string{step}, expected)
				if err != nil || !ok {
					fmt.Fprint(cmd.OutOrStdout(), cliutil.Warning(fmt.Sprintf(i18n.T("confirm.cancelled"), expected)))
					return nil
				}
			}

			result, err := engine.Baseline(cmd.Context(), version)
			if err != nil {
				return err
			}
			adopted := cliutil.FromRecords(result.Adopted)
			repaired := cliutil.FromRecords(result.Repaired)
			if flags.json {
				return cliutil.PrintJSON(cmd.OutOrStdout(), map[string]any{"status": "ok", "adopted": adopted, "repaired": repaired})
			}
			if len(adopted)+len(repaired) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("baseline.nothing"))
				return nil
			}
			cliutil.PrintExecutedHuman(cmd.OutOrStdout(), adopted)
			cliutil.PrintExecutedHuman(cmd.OutOrStdout(), repaired)
			fmt.Fprint(cmd.OutOrStdout(), cliutil.SuccessBadgeLine(fmt.Sprintf(i18n.T("baseline.done"), len(adopted), len(repaired))))
			return nil
		},
	}
	cmd.Flags().Uint64Var(&version, "version", 0, "mark every migration up to this version as applied")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip interactive confirmation")
	return cmd
}
