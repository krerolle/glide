package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/glide-term/glide/internal/config"
	"github.com/glide-term/glide/internal/gui"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

var (
	cfgFile     string
	sessionName string
	restore     bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "glide",
	Short: "A modern terminal multiplexer",
	Long: `Glide is a modern terminal multiplexer inspired by Lazygit UI patterns.

Features:
  - Easy pane splitting and navigation
  - Smooth scrollback with mouse and keyboard
  - Clean copy/paste with system clipboard
  - Session persistence and restoration
  - Customizable keybindings and themes`,
	RunE: runGlide,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file path")
	rootCmd.Flags().StringVarP(&sessionName, "session", "s", "", "session name to create or attach")
	rootCmd.Flags().BoolVarP(&restore, "restore", "r", false, "restore last session")

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(configCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("glide %s\n", version)
		fmt.Printf("  commit: %s\n", commit)
		fmt.Printf("  built:  %s\n", buildDate)
	},
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configuration management",
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print configuration file path",
	Run: func(cmd *cobra.Command, args []string) {
		loader := config.NewLoader()
		fmt.Println(loader.GetConfigPath())
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		loader := getConfigLoader()
		cfg, err := loader.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		fmt.Printf("Configuration file: %s\n\n", loader.GetConfigPath())
		fmt.Printf("General:\n")
		fmt.Printf("  scrollback_lines: %d\n", cfg.General.ScrollbackLines)
		fmt.Printf("  scroll_off_margin: %d\n", cfg.General.ScrollOffMargin)
		fmt.Printf("  scroll_height: %d\n", cfg.General.ScrollHeight)
		fmt.Printf("  confirm_on_exit: %t\n", cfg.General.ConfirmOnExit)
		fmt.Printf("  shell: %s\n", cfg.General.Shell)
		fmt.Printf("  session_dir: %s\n", cfg.General.SessionDir)
		fmt.Printf("  color_mode: %s\n", cfg.General.ColorMode)
		fmt.Printf("\nColors:\n")
		fmt.Printf("  focused_border: %s\n", cfg.Colors.FocusedBorder)
		fmt.Printf("  unfocused_border: %s\n", cfg.Colors.UnfocusedBorder)
		fmt.Printf("  selection: %s\n", cfg.Colors.Selection)
		fmt.Printf("  status_bar_bg: %s\n", cfg.Colors.StatusBarBg)
		fmt.Printf("  status_bar_fg: %s\n", cfg.Colors.StatusBarFg)
		fmt.Printf("\nPresets:\n")
		fmt.Printf("  active: %s\n", cfg.Presets.Active)

		return nil
	},
}

var configValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate configuration file",
	RunE: func(cmd *cobra.Command, args []string) error {
		loader := getConfigLoader()
		cfg, err := loader.Load()
		if err != nil {
			return fmt.Errorf("configuration invalid: %w", err)
		}

		if err := config.Validate(cfg); err != nil {
			return fmt.Errorf("configuration invalid: %w", err)
		}

		fmt.Println("Configuration is valid")
		return nil
	},
}

func init() {
	configCmd.AddCommand(configPathCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configValidateCmd)
}

func getConfigLoader() *config.Loader {
	if cfgFile != "" {
		return config.NewLoaderWithPath(cfgFile)
	}
	return config.NewLoader()
}

func runGlide(cmd *cobra.Command, args []string) error {
	loader := getConfigLoader()
	cfg, err := loader.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create GUI
	g, err := gui.New(gui.Options{
		Config: cfg,
	})
	if err != nil {
		return fmt.Errorf("failed to create GUI: %w", err)
	}
	defer g.Close()

	// TODO: Handle --restore flag for session restoration
	if restore {
		// Session restoration will be implemented in Phase 4 (US4)
		fmt.Fprintln(os.Stderr, "Warning: Session restoration not yet implemented")
	}

	// TODO: Handle --session flag
	if sessionName != "" {
		// Session management will be implemented in Phase 4 (US4)
		fmt.Fprintln(os.Stderr, "Warning: Session management not yet implemented")
	}

	// Run the GUI
	return g.Run()
}
