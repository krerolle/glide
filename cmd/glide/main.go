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
	Long: `Glide is a modern tab-based terminal multiplexer.

Features:
  - Tab-based interface with Ctrl+T/W to create/close tabs
  - Shift+Left/Right to navigate between tabs
  - Smooth scrollback with mouse wheel and keyboard
  - Native X11 selection (auto-copy on mouse select)
  - Stylish status bar with Nerd Font icons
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
		fmt.Printf("  shell: %s\n", cfg.General.Shell)
		fmt.Printf("  term_type: %s\n", cfg.General.TermType)
		fmt.Printf("\nStatus Bar:\n")
		fmt.Printf("  position: %s\n", cfg.StatusBar.Position)
		fmt.Printf("  use_nerd_fonts: %t\n", cfg.StatusBar.UseNerdFonts)
		fmt.Printf("\nKeybindings:\n")
		fmt.Printf("  mode: %s\n", cfg.Keybindings.Mode)
		fmt.Printf("  prefix: Ctrl+%s\n", cfg.Keybindings.Prefix)
		fmt.Printf("  timeout_ms: %d\n", cfg.Keybindings.TimeoutMs)
		fmt.Printf("  chord bindings:\n")
		for key, action := range cfg.Keybindings.Chord {
			fmt.Printf("    %s: %s\n", key, action)
		}
		if len(cfg.Keybindings.Direct) > 0 {
			fmt.Printf("  direct bindings:\n")
			for key, action := range cfg.Keybindings.Direct {
				fmt.Printf("    %s: %s\n", key, action)
			}
		}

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

	// Determine session name
	session := sessionName
	if session == "" {
		session = "main"
	}

	// Create GUI
	g, err := gui.New(gui.Options{
		Config:       cfg,
		ConfigLoader: loader,
		SessionName:  session,
	})
	if err != nil {
		return fmt.Errorf("failed to create GUI: %w", err)
	}
	defer g.Close()

	// Handle --restore flag for session restoration
	// Note: auto_restore config option was removed in config rework
	if restore {
		if err := g.RestoreSession(); err != nil {
			// Session restore failed, continue with default (new tab)
			// This is not fatal - just means no prior session existed
		}
	}

	// Run the GUI
	return g.Run()
}
