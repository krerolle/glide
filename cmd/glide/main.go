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
		fmt.Printf("  session_dir: %s\n", cfg.General.SessionDir)
		fmt.Printf("  color_mode: %s\n", cfg.General.ColorMode)
		fmt.Printf("\nStatus Bar:\n")
		fmt.Printf("  position: %s\n", cfg.StatusBar.Position)
		fmt.Printf("  use_nerd_fonts: %t\n", cfg.StatusBar.UseNerdFonts)
		fmt.Printf("  color_scheme: %s\n", cfg.StatusBar.ColorScheme)
		fmt.Printf("\nSession:\n")
		fmt.Printf("  auto_save: %t\n", cfg.Session.AutoSave)
		fmt.Printf("  auto_restore: %t\n", cfg.Session.AutoRestore)
		fmt.Printf("\nColors:\n")
		fmt.Printf("  selection: %s\n", cfg.Colors.Selection)
		fmt.Printf("  status_bar_bg: %s\n", cfg.Colors.StatusBarBg)
		fmt.Printf("  status_bar_fg: %s\n", cfg.Colors.StatusBarFg)
		fmt.Printf("  status_bar_active_bg: %s\n", cfg.Colors.StatusBarActiveBg)
		fmt.Printf("  status_bar_active_fg: %s\n", cfg.Colors.StatusBarActiveFg)
		fmt.Printf("\nPresets:\n")
		fmt.Printf("  active: %s\n", cfg.Presets.Active)
		fmt.Printf("\nKeybindings (Tabs):\n")
		fmt.Printf("  new_tab: %s\n", cfg.Keybindings.Tabs.NewTab)
		fmt.Printf("  close_tab: %s\n", cfg.Keybindings.Tabs.CloseTab)
		fmt.Printf("  next_tab: %s\n", cfg.Keybindings.Tabs.NextTab)
		fmt.Printf("  prev_tab: %s\n", cfg.Keybindings.Tabs.PrevTab)
		fmt.Printf("  move_left: %s\n", cfg.Keybindings.Tabs.MoveLeft)
		fmt.Printf("  move_right: %s\n", cfg.Keybindings.Tabs.MoveRight)
		fmt.Printf("  rename_tab: %s\n", cfg.Keybindings.Tabs.RenameTab)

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

	// Handle --restore flag or auto_restore config for session restoration
	shouldRestore := restore || cfg.Session.AutoRestore
	if shouldRestore {
		if err := g.RestoreSession(); err != nil {
			// Session restore failed, continue with default (new tab)
			// This is not fatal - just means no prior session existed
		}
	}

	// Run the GUI
	return g.Run()
}
