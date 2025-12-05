package statusbar

// Icons for Nerd Fonts with fallbacks
const (
	// Session icon
	IconSession         = "\uf120" // nf-fa-terminal
	IconSessionFallback = ">"

	// Shell icons
	IconShell         = "\ue795" // nf-dev-terminal
	IconShellFallback = "$"

	// Process icons
	IconVim         = "\ue62b" // nf-custom-vim
	IconVimFallback = "V"

	IconNvim         = "\ue62b" // nf-custom-vim
	IconNvimFallback = "V"

	IconGit         = "\ue702" // nf-dev-git
	IconGitFallback = "G"

	IconPython         = "\ue73c" // nf-dev-python
	IconPythonFallback = "P"

	IconNode         = "\ue718" // nf-dev-nodejs_small
	IconNodeFallback = "N"

	IconDocker         = "\ue7b0" // nf-dev-docker
	IconDockerFallback = "D"

	IconSSH         = "\uf817" // nf-md-server (alternative)
	IconSSHFallback = "S"

	IconDefault         = "\uea71" // nf-cod-circle_filled
	IconDefaultFallback = "○"

	// Directory icon
	IconFolder         = "\uf07b" // nf-fa-folder
	IconFolderFallback = "/"

	// Tab navigation
	IconTabActive         = "\uf444" // nf-oct-dot_fill
	IconTabActiveFallback = "*"
)

// ProcessIcons maps process names to icons.
var ProcessIcons = map[string]string{
	"vim":     IconVim,
	"nvim":    IconNvim,
	"git":     IconGit,
	"python":  IconPython,
	"python3": IconPython,
	"node":    IconNode,
	"npm":     IconNode,
	"docker":  IconDocker,
	"ssh":     IconSSH,
	"bash":    IconShell,
	"zsh":     IconShell,
	"fish":    IconShell,
	"sh":      IconShell,
}

// ProcessIconsFallback maps process names to fallback icons.
var ProcessIconsFallback = map[string]string{
	"vim":     IconVimFallback,
	"nvim":    IconNvimFallback,
	"git":     IconGitFallback,
	"python":  IconPythonFallback,
	"python3": IconPythonFallback,
	"node":    IconNodeFallback,
	"npm":     IconNodeFallback,
	"docker":  IconDockerFallback,
	"ssh":     IconSSHFallback,
	"bash":    IconShellFallback,
	"zsh":     IconShellFallback,
	"fish":    IconShellFallback,
	"sh":      IconShellFallback,
}

// GetProcessIcon returns the icon for a process name.
func GetProcessIcon(process string, useNerdFonts bool) string {
	if useNerdFonts {
		if icon, ok := ProcessIcons[process]; ok {
			return icon
		}
		return IconDefault
	}

	if icon, ok := ProcessIconsFallback[process]; ok {
		return icon
	}
	return IconDefaultFallback
}

// GetSessionIcon returns the session icon.
func GetSessionIcon(useNerdFonts bool) string {
	if useNerdFonts {
		return IconSession
	}
	return IconSessionFallback
}

// GetFolderIcon returns the folder icon.
func GetFolderIcon(useNerdFonts bool) string {
	if useNerdFonts {
		return IconFolder
	}
	return IconFolderFallback
}

// GetTabActiveIcon returns the active tab indicator.
func GetTabActiveIcon(useNerdFonts bool) string {
	if useNerdFonts {
		return IconTabActive
	}
	return IconTabActiveFallback
}
